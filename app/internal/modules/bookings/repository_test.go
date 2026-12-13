package bookings

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/Sanchayns6458/ticket-booking-api/internal/testdb"
	"github.com/google/uuid"
)

func newTestRepo(t *testing.T) (*Repository, *sql.DB) {
	t.Helper()
	db := testdb.Open(t)
	return NewRepository(db, slog.New(slog.NewTextHandler(io.Discard, nil))), db
}

// holdBooking creates a PENDING booking holding the given items, the same way
// the service does, and returns it.
func holdBooking(t *testing.T, db *sql.DB, items []ItemRequest) Booking {
	t.Helper()
	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()

	customerID, err := insertCustomer(ctx, tx, Customer{FullName: "Test User", Email: "test@example.com"})
	if err != nil {
		t.Fatal(err)
	}

	var eventID string
	var total int64
	var bookingItems []BookingItem
	for _, item := range items {
		evID, price, err := takeStock(ctx, tx, item.TierID, item.Quantity)
		if err != nil {
			t.Fatal(err)
		}
		eventID = evID
		total += price * int64(item.Quantity)
		bookingItems = append(bookingItems, BookingItem{TicketTierID: item.TierID, Quantity: item.Quantity, UnitPriceCents: price})
	}

	b, err := insertBooking(ctx, tx, Booking{EventID: eventID, CustomerID: customerID, TotalCents: total}, uuid.NewString())
	if err != nil {
		t.Fatal(err)
	}
	if err := insertItems(ctx, tx, b.ID, bookingItems); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return b
}

func TestTakeStock_TakesWhenEnough(t *testing.T) {
	_, db := newTestRepo(t)
	eventID := testdb.NewEvent(t, db)
	tierID := testdb.NewTier(t, db, eventID, "VIP", 10000, 5)

	tx, _ := db.Begin()
	defer tx.Rollback()

	gotEvent, price, err := takeStock(context.Background(), tx, tierID, 2)
	if err != nil {
		t.Fatalf("takeStock: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	if gotEvent != eventID || price != 10000 {
		t.Errorf("got event %s price %d, want %s 10000", gotEvent, price, eventID)
	}
	if n := testdb.Available(t, db, tierID); n != 3 {
		t.Errorf("available = %d, want 3", n)
	}
}

func TestTakeStock_NotEnough(t *testing.T) {
	_, db := newTestRepo(t)
	tierID := testdb.NewTier(t, db, testdb.NewEvent(t, db), "VIP", 10000, 1)

	tx, _ := db.Begin()
	_, _, err := takeStock(context.Background(), tx, tierID, 2)
	tx.Rollback()

	if !errors.Is(err, ErrNotEnoughTickets) {
		t.Fatalf("err = %v, want ErrNotEnoughTickets", err)
	}
	if n := testdb.Available(t, db, tierID); n != 1 {
		t.Errorf("available = %d, want 1", n)
	}
}

func TestTakeStock_UnknownTier(t *testing.T) {
	_, db := newTestRepo(t)

	tx, _ := db.Begin()
	defer tx.Rollback()

	_, _, err := takeStock(context.Background(), tx, uuid.NewString(), 1)
	if !errors.Is(err, ErrTierNotFound) {
		t.Fatalf("err = %v, want ErrTierNotFound", err)
	}
}

func TestGetByID_ReturnsItems(t *testing.T) {
	repo, db := newTestRepo(t)
	eventID := testdb.NewEvent(t, db)
	vip := testdb.NewTier(t, db, eventID, "VIP", 10000, 10)
	ga := testdb.NewTier(t, db, eventID, "GA", 1000, 10)

	held := holdBooking(t, db, []ItemRequest{{TierID: vip, Quantity: 1}, {TierID: ga, Quantity: 3}})

	b, err := repo.GetByID(context.Background(), held.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if b.Status != StatusPending || b.TotalCents != 13000 {
		t.Errorf("status %s total %d, want PENDING 13000", b.Status, b.TotalCents)
	}
	if len(b.Items) != 2 || b.Items[0].TierName != "GA" || b.Items[1].TierName != "VIP" {
		t.Fatalf("items = %+v, want GA then VIP", b.Items)
	}
	if b.Items[0].Quantity != 3 || b.Items[0].UnitPriceCents != 1000 {
		t.Errorf("GA item = %+v, want quantity 3 price 1000", b.Items[0])
	}
}

func TestGetByID_NotFound(t *testing.T) {
	repo, _ := newTestRepo(t)

	_, err := repo.GetByID(context.Background(), uuid.NewString())
	if !errors.Is(err, ErrBookingNotFound) {
		t.Fatalf("err = %v, want ErrBookingNotFound", err)
	}
}

func TestReleaseHold_OnlyOnce(t *testing.T) {
	repo, db := newTestRepo(t)
	tierID := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 5)
	held := holdBooking(t, db, []ItemRequest{{TierID: tierID, Quantity: 2}})
	ctx := context.Background()

	released, err := repo.ReleaseHold(ctx, held.ID, StatusFailed, "", "")
	if err != nil || !released {
		t.Fatalf("first release = %v, %v; want true, nil", released, err)
	}
	if n := testdb.Available(t, db, tierID); n != 5 {
		t.Errorf("available after release = %d, want 5", n)
	}

	released, err = repo.ReleaseHold(ctx, held.ID, StatusExpired, "", "")
	if err != nil || released {
		t.Fatalf("second release = %v, %v; want false, nil", released, err)
	}
	if n := testdb.Available(t, db, tierID); n != 5 {
		t.Errorf("available after second release = %d, want 5", n)
	}

	b, _ := repo.GetByID(ctx, held.ID)
	if b.Status != StatusFailed {
		t.Errorf("status = %s, want FAILED", b.Status)
	}
}

func TestExpiredBookingIDs(t *testing.T) {
	repo, db := newTestRepo(t)
	tierID := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 5)
	old := holdBooking(t, db, []ItemRequest{{TierID: tierID, Quantity: 1}})
	fresh := holdBooking(t, db, []ItemRequest{{TierID: tierID, Quantity: 1}})

	if _, err := db.Exec(`UPDATE bookings SET expires_at = NOW() - INTERVAL '1 minute' WHERE id = $1`, old.ID); err != nil {
		t.Fatal(err)
	}

	ids, err := repo.ExpiredBookingIDs(context.Background(), 1000)
	if err != nil {
		t.Fatal(err)
	}

	var foundOld, foundFresh bool
	for _, id := range ids {
		foundOld = foundOld || id == old.ID
		foundFresh = foundFresh || id == fresh.ID
	}
	if !foundOld || foundFresh {
		t.Errorf("found old %v fresh %v, want true false", foundOld, foundFresh)
	}
}
