package bookings

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrHoldExpired = errors.New(MsgHoldExpired)

// expiredBatchSize is how many stale holds one ReleaseExpired call handles.
const expiredBatchSize = 100

type Service struct {
	repo     *Repository
	provider payments.Provider
}

func NewService(repo *Repository, provider payments.Provider) *Service {
	return &Service{repo: repo, provider: provider}
}

// Create books the tickets in req and charges for them. created is false when
// key was already used: the earlier booking is returned as it is.
func (s *Service) Create(ctx context.Context, key string, req CreateBookingRequest) (Booking, bool, error) {
	existing, err := s.repo.GetByIdempotencyKey(ctx, key)
	if err == nil {
		return existing, false, nil
	}
	if !errors.Is(err, ErrBookingNotFound) {
		return Booking{}, false, err
	}

	b, err := s.hold(ctx, key, req)
	if err != nil {
		// Another copy of this request may have committed first. It shows up
		// as a duplicate key, or as "not enough tickets" when it took the last
		// ones. Either way, give back its booking.
		existing, findErr := s.repo.GetByIdempotencyKey(ctx, key)
		if findErr == nil {
			return existing, false, nil
		}
		if isDuplicateKey(err) {
			return Booking{}, false, findErr
		}
		return Booking{}, false, err
	}

	// The tickets are held now. Finish even if the client disconnects, so the
	// booking doesn't sit in PENDING until the expiry worker gets to it.
	ctx = context.WithoutCancel(ctx)

	result, err := s.provider.Charge(ctx, payments.ChargeRequest{AmountCents: b.TotalCents, Card: req.Payment})
	if err != nil {
		// Declined or provider error: the booking fails and its tickets go back on sale.
		if _, releaseErr := s.repo.ReleaseHold(ctx, b.ID, StatusFailed, s.provider.Name(), result.PaymentID); releaseErr != nil {
			return Booking{}, false, releaseErr
		}
		return Booking{}, false, err
	}

	confirmed, err := setStatus(ctx, s.repo.db, b.ID, StatusConfirmed, s.provider.Name(), result.PaymentID)
	if err != nil {
		return Booking{}, false, err
	}
	if !confirmed {
		return Booking{}, false, ErrHoldExpired
	}

	b, err = s.repo.GetByID(ctx, b.ID)
	return b, true, err
}

// hold saves the customer, takes the stock and records a PENDING booking in
// one transaction. If any tier runs out, nothing is saved.
func (s *Service) hold(ctx context.Context, key string, req CreateBookingRequest) (Booking, error) {
	tx, err := s.repo.db.BeginTx(ctx, nil)
	if err != nil {
		return Booking{}, err
	}
	defer tx.Rollback()

	customerID, err := insertCustomer(ctx, tx, req.Customer)
	if err != nil {
		return Booking{}, err
	}

	// Lock tiers in the same order in every booking, so two bookings that want
	// the same tiers wait for each other instead of deadlocking.
	items := slices.Clone(req.Items)
	slices.SortFunc(items, func(a, b ItemRequest) int { return strings.Compare(a.TierID, b.TierID) })

	var eventID string
	var total int64
	bookingItems := make([]BookingItem, 0, len(items))

	for _, item := range items {
		tierEventID, priceCents, err := takeStock(ctx, tx, item.TierID, item.Quantity)
		if err != nil {
			return Booking{}, err
		}
		if eventID != "" && tierEventID != eventID {
			return Booking{}, ErrMixedEvents
		}
		eventID = tierEventID

		total += priceCents * int64(item.Quantity)
		bookingItems = append(bookingItems, BookingItem{
			TicketTierID:   item.TierID,
			Quantity:       item.Quantity,
			UnitPriceCents: priceCents,
		})
	}

	b, err := insertBooking(ctx, tx, Booking{EventID: eventID, CustomerID: customerID, TotalCents: total}, key)
	if err != nil {
		return Booking{}, err
	}
	if err := insertItems(ctx, tx, b.ID, bookingItems); err != nil {
		return Booking{}, err
	}

	return b, tx.Commit()
}

// ReleaseExpired gives back the tickets of PENDING bookings whose hold has run
// out and returns how many it released.
func (s *Service) ReleaseExpired(ctx context.Context) (int, error) {
	ids, err := s.repo.ExpiredBookingIDs(ctx, expiredBatchSize)
	if err != nil {
		return 0, err
	}

	released := 0
	for _, id := range ids {
		ok, err := s.repo.ReleaseHold(ctx, id, StatusExpired, "", "")
		if err != nil {
			return released, err
		}
		if ok {
			released++
		}
	}

	return released, nil
}

func isDuplicateKey(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) &&
		pgErr.Code == "23505" &&
		pgErr.ConstraintName == "bookings_idempotency_key_unique"
}
