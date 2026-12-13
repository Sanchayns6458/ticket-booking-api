package bookings

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"time"
)

var (
	ErrBookingNotFound  = errors.New(MsgBookingNotFound)
	ErrNotEnoughTickets = errors.New(MsgNotEnoughTickets)
	ErrTierNotFound     = errors.New(MsgTierNotFound)
	ErrMixedEvents      = errors.New(MsgMixedEvents)
)

type Repository struct {
	logger *slog.Logger
	db     *sql.DB
}

func NewRepository(db *sql.DB, logger *slog.Logger) *Repository {
	return &Repository{db: db, logger: logger}
}

// GetByID returns one booking with its items, or ErrBookingNotFound.
func (r *Repository) GetByID(ctx context.Context, id string) (Booking, error) {
	start := time.Now()

	b, err := r.getBooking(ctx, "id", id)
	if err != nil {
		return Booking{}, err
	}

	r.logger.DebugContext(ctx, LogFetchedBookingByID,
		"booking_id", id,
		"duration_ms", time.Since(start).Milliseconds(),
	)

	return b, nil
}

// GetByIdempotencyKey returns the booking made with key, or ErrBookingNotFound.
func (r *Repository) GetByIdempotencyKey(ctx context.Context, key string) (Booking, error) {
	return r.getBooking(ctx, "idempotency_key", key)
}

// getBooking loads a booking by id or idempotency_key. column is never user input.
func (r *Repository) getBooking(ctx context.Context, column, value string) (Booking, error) {
	query := `
		SELECT id, event_id, customer_id, status, total_cents, payment_provider, payment_id,
			expires_at, created_at, updated_at
		FROM bookings
		WHERE ` + column + ` = $1`

	var b Booking
	err := r.db.QueryRowContext(ctx, query, value).Scan(&b.ID, &b.EventID, &b.CustomerID, &b.Status,
		&b.TotalCents, &b.PaymentProvider, &b.PaymentID, &b.ExpiresAt, &b.CreatedAt, &b.UpdatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return Booking{}, ErrBookingNotFound
	}
	if err != nil {
		return Booking{}, err
	}

	items, err := r.getItems(ctx, b.ID)
	if err != nil {
		return Booking{}, err
	}
	b.Items = items

	return b, nil
}

func (r *Repository) getItems(ctx context.Context, bookingID string) ([]BookingItem, error) {
	query := `
		SELECT bi.ticket_tier_id, tt.name, bi.quantity, bi.unit_price_cents
		FROM booking_items bi
		JOIN ticket_tiers tt ON tt.id = bi.ticket_tier_id
		WHERE bi.booking_id = $1
		ORDER BY tt.name`

	rows, err := r.db.QueryContext(ctx, query, bookingID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []BookingItem{}
	for rows.Next() {
		var item BookingItem
		if err := rows.Scan(&item.TicketTierID, &item.TierName, &item.Quantity, &item.UnitPriceCents); err != nil {
			return nil, err
		}
		items = append(items, item)
	}

	return items, rows.Err()
}

// ReleaseHold moves a PENDING booking to status (FAILED or EXPIRED), records the
// payment provider and payment id when they are not empty, and puts its tickets
// back on sale. It returns false if the booking was no longer PENDING.
//
// The status update only matches PENDING rows and locks the booking row, so a
// late payment result and the expiry worker can never both give the same
// tickets back. Tiers are updated in tier id order, like takeStock, so this
// can't deadlock with a booking that is taking stock.
func (r *Repository) ReleaseHold(ctx context.Context, bookingID, status, provider, paymentID string) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()

	res, err := tx.ExecContext(ctx, updateStatusQuery, bookingID, status, provider, paymentID)
	if err != nil {
		return false, err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return false, err
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT ticket_tier_id, quantity
		FROM booking_items
		WHERE booking_id = $1
		ORDER BY ticket_tier_id`, bookingID)
	if err != nil {
		return false, err
	}

	var items []BookingItem
	for rows.Next() {
		var item BookingItem
		if err := rows.Scan(&item.TicketTierID, &item.Quantity); err != nil {
			rows.Close()
			return false, err
		}
		items = append(items, item)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return false, err
	}

	for _, item := range items {
		_, err := tx.ExecContext(ctx, `
			UPDATE ticket_tiers
			SET available_quantity = available_quantity + $1, updated_at = NOW()
			WHERE id = $2`, item.Quantity, item.TicketTierID)
		if err != nil {
			return false, err
		}
	}

	if err := tx.Commit(); err != nil {
		return false, err
	}

	r.logger.InfoContext(ctx, LogReleasedHold, "booking_id", bookingID, "status", status)
	return true, nil
}

// ExpiredBookingIDs returns up to limit PENDING bookings whose hold has run out, oldest first.
func (r *Repository) ExpiredBookingIDs(ctx context.Context, limit int) ([]string, error) {
	query := `
		SELECT id
		FROM bookings
		WHERE status = 'PENDING' AND expires_at < NOW()
		ORDER BY expires_at
		LIMIT $1`

	rows, err := r.db.QueryContext(ctx, query, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	ids := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}

	return ids, rows.Err()
}

// updateStatusQuery moves a PENDING booking to a new status. An empty provider
// or payment id leaves that column as it is.
const updateStatusQuery = `
	UPDATE bookings
	SET status = $2,
		payment_provider = COALESCE(NULLIF($3, ''), payment_provider),
		payment_id = COALESCE(NULLIF($4, ''), payment_id),
		updated_at = NOW()
	WHERE id = $1 AND status = 'PENDING'`

// setStatus moves a PENDING booking to status and records the payment. It
// returns false if the booking was no longer PENDING (for example, the expiry
// worker released it first).
func setStatus(ctx context.Context, db *sql.DB, bookingID, status, provider, paymentID string) (bool, error) {
	res, err := db.ExecContext(ctx, updateStatusQuery, bookingID, status, provider, paymentID)
	if err != nil {
		return false, err
	}

	n, err := res.RowsAffected()
	return n > 0, err
}

// insertCustomer saves the booking form's customer details and returns the new customer id.
func insertCustomer(ctx context.Context, tx *sql.Tx, c Customer) (string, error) {
	var id string
	err := tx.QueryRowContext(ctx, `
		INSERT INTO customers (full_name, email, phone, country)
		VALUES ($1, $2, $3, $4)
		RETURNING id`, c.FullName, c.Email, c.Phone, c.Country).Scan(&id)

	return id, err
}

// takeStock removes qty tickets from a tier and returns the tier's event and price.
//
// This is what stops double-booking. The stock check and the decrement are one
// UPDATE, and Postgres locks the tier row while it runs. If two buyers want the
// last ticket, the second one waits for the first to commit, then re-checks
// available_quantity >= qty against the new value and updates 0 rows.
func takeStock(ctx context.Context, tx *sql.Tx, tierID string, qty int) (string, int64, error) {
	var eventID string
	var priceCents int64

	err := tx.QueryRowContext(ctx, `
		UPDATE ticket_tiers
		SET available_quantity = available_quantity - $1, updated_at = NOW()
		WHERE id = $2 AND available_quantity >= $1
		RETURNING event_id, price_cents`, qty, tierID).Scan(&eventID, &priceCents)

	if errors.Is(err, sql.ErrNoRows) {
		var exists bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM ticket_tiers WHERE id = $1)`, tierID).Scan(&exists); err != nil {
			return "", 0, err
		}
		if exists {
			return "", 0, ErrNotEnoughTickets
		}
		return "", 0, ErrTierNotFound
	}
	if err != nil {
		return "", 0, err
	}

	return eventID, priceCents, nil
}

// insertBooking saves a PENDING booking that holds its tickets for 10 minutes.
func insertBooking(ctx context.Context, tx *sql.Tx, b Booking, key string) (Booking, error) {
	b.Status = StatusPending

	err := tx.QueryRowContext(ctx, `
		INSERT INTO bookings (event_id, customer_id, status, total_cents, idempotency_key, expires_at)
		VALUES ($1, $2, $3, $4, $5, NOW() + INTERVAL '10 minutes')
		RETURNING id, expires_at, created_at, updated_at`,
		b.EventID, b.CustomerID, b.Status, b.TotalCents, key).Scan(&b.ID, &b.ExpiresAt, &b.CreatedAt, &b.UpdatedAt)

	return b, err
}

// insertItems saves the booking's items with the price each ticket was sold at.
func insertItems(ctx context.Context, tx *sql.Tx, bookingID string, items []BookingItem) error {
	for _, item := range items {
		_, err := tx.ExecContext(ctx, `
			INSERT INTO booking_items (booking_id, ticket_tier_id, quantity, unit_price_cents)
			VALUES ($1, $2, $3, $4)`, bookingID, item.TicketTierID, item.Quantity, item.UnitPriceCents)
		if err != nil {
			return err
		}
	}

	return nil
}
