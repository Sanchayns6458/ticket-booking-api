package bookings

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
	"github.com/Sanchayns6458/ticket-booking-api/internal/testdb"
	"github.com/google/uuid"
)

// fakeProvider always returns err, so tests decide the payment outcome. Like a
// real provider, it returns a payment id unless the provider itself failed.
type fakeProvider struct {
	err   error
	calls *atomic.Int32
}

func (p fakeProvider) Name() string { return "fake" }

func (p fakeProvider) Charge(ctx context.Context, req payments.ChargeRequest) (payments.ChargeResult, error) {
	p.calls.Add(1)
	if errors.Is(p.err, payments.ErrProviderUnavailable) {
		return payments.ChargeResult{}, p.err
	}
	return payments.ChargeResult{PaymentID: "pi_fake_" + uuid.NewString()}, p.err
}

func newTestService(t *testing.T, payErr error) (*Service, *sql.DB) {
	t.Helper()
	repo, db := newTestRepo(t)
	return NewService(repo, fakeProvider{err: payErr, calls: &atomic.Int32{}}), db
}

func chargeCalls(svc *Service) int32 {
	return svc.provider.(fakeProvider).calls.Load()
}

func bookingRequest(email string, items ...ItemRequest) CreateBookingRequest {
	return CreateBookingRequest{
		Customer: Customer{FullName: "Test User", Email: email},
		Items:    items,
	}
}

func TestCreate_Confirmed(t *testing.T) {
	svc, db := newTestService(t, nil)
	eventID := testdb.NewEvent(t, db)
	vip := testdb.NewTier(t, db, eventID, "VIP", 10000, 10)
	ga := testdb.NewTier(t, db, eventID, "GA", 1000, 10)

	b, created, err := svc.Create(context.Background(), uuid.NewString(),
		bookingRequest("a@example.com", ItemRequest{vip, 2}, ItemRequest{ga, 1}))
	if err != nil || !created {
		t.Fatalf("Create = %v, %v; want created, nil", created, err)
	}

	if b.Status != StatusConfirmed || b.TotalCents != 21000 || len(b.Items) != 2 || b.EventID != eventID {
		t.Errorf("booking = %+v, want CONFIRMED, 21000, 2 items", b)
	}
	if testdb.Available(t, db, vip) != 8 || testdb.Available(t, db, ga) != 9 {
		t.Errorf("stock not taken: vip %d ga %d", testdb.Available(t, db, vip), testdb.Available(t, db, ga))
	}
	if b.PaymentProvider == nil || *b.PaymentProvider != "fake" {
		t.Errorf("payment provider = %v, want fake", b.PaymentProvider)
	}
	if b.PaymentID == nil || !strings.HasPrefix(*b.PaymentID, "pi_fake_") {
		t.Errorf("payment id = %v, want pi_fake_…", b.PaymentID)
	}
}

func TestCreate_SameKeyReturnsFirst(t *testing.T) {
	svc, db := newTestService(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	key := uuid.NewString()
	req := bookingRequest("a@example.com", ItemRequest{tier, 2})

	first, _, err := svc.Create(context.Background(), key, req)
	if err != nil {
		t.Fatal(err)
	}
	second, created, err := svc.Create(context.Background(), key, req)
	if err != nil {
		t.Fatal(err)
	}

	if created || second.ID != first.ID {
		t.Errorf("second call created=%v id=%s, want false %s", created, second.ID, first.ID)
	}
	if n := testdb.Available(t, db, tier); n != 8 {
		t.Errorf("available = %d, want 8", n)
	}
}

func TestCreate_SameKeyConcurrentlyBooksOnce(t *testing.T) {
	svc, db := newTestService(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 50)
	key := uuid.NewString()
	req := bookingRequest("a@example.com", ItemRequest{tier, 1})

	var wg sync.WaitGroup
	var mu sync.Mutex
	ids := map[string]bool{}
	createdCount := 0

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, created, err := svc.Create(context.Background(), key, req)
			if err != nil {
				t.Errorf("Create: %v", err)
				return
			}
			mu.Lock()
			ids[b.ID] = true
			if created {
				createdCount++
			}
			mu.Unlock()
		}()
	}
	wg.Wait()

	if len(ids) != 1 || createdCount != 1 {
		t.Errorf("got %d booking ids and %d created, want 1 and 1", len(ids), createdCount)
	}
	if n := testdb.Available(t, db, tier); n != 49 {
		t.Errorf("available = %d, want 49", n)
	}
}

// A retry of the request that took the last ticket must get that booking back,
// not "not enough tickets".
func TestCreate_SameKeyLastTicketReturnsBooking(t *testing.T) {
	svc, db := newTestService(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "VIP", 10000, 1)
	key := uuid.NewString()
	req := bookingRequest("a@example.com", ItemRequest{tier, 1})

	var wg sync.WaitGroup
	var mu sync.Mutex
	ids := map[string]bool{}

	for i := 0; i < 5; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			b, _, err := svc.Create(context.Background(), key, req)
			if err != nil {
				t.Errorf("Create: %v", err)
				return
			}
			mu.Lock()
			ids[b.ID] = true
			mu.Unlock()
		}()
	}
	wg.Wait()

	if len(ids) != 1 {
		t.Errorf("got %d booking ids, want 1", len(ids))
	}
	if n := testdb.Available(t, db, tier); n != 0 {
		t.Errorf("available = %d, want 0", n)
	}
}

func TestCreate_ConcurrentBuyersNeverOversell(t *testing.T) {
	svc, db := newTestService(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "VIP", 10000, 5)

	var wg sync.WaitGroup
	var mu sync.Mutex
	booked, soldOut := 0, 0

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := svc.Create(context.Background(), uuid.NewString(), bookingRequest("a@example.com", ItemRequest{tier, 1}))
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				booked++
			case errors.Is(err, ErrNotEnoughTickets):
				soldOut++
			default:
				t.Errorf("unexpected error: %v", err)
			}
		}()
	}
	wg.Wait()

	if booked != 5 || soldOut != 45 {
		t.Errorf("booked %d, sold out %d; want 5 and 45", booked, soldOut)
	}
	if n := testdb.Available(t, db, tier); n != 0 {
		t.Errorf("available = %d, want 0", n)
	}
}

func TestCreate_NotEnoughRollsBackEverything(t *testing.T) {
	svc, db := newTestService(t, nil)
	eventID := testdb.NewEvent(t, db)
	vip := testdb.NewTier(t, db, eventID, "VIP", 10000, 10)
	ga := testdb.NewTier(t, db, eventID, "GA", 1000, 1)
	email := uuid.NewString() + "@example.com"

	_, _, err := svc.Create(context.Background(), uuid.NewString(),
		bookingRequest(email, ItemRequest{vip, 2}, ItemRequest{ga, 2}))
	if !errors.Is(err, ErrNotEnoughTickets) {
		t.Fatalf("err = %v, want ErrNotEnoughTickets", err)
	}

	if n := testdb.Available(t, db, vip); n != 10 {
		t.Errorf("vip available = %d, want 10", n)
	}
	var customers int
	db.QueryRow(`SELECT COUNT(*) FROM customers WHERE email = $1`, email).Scan(&customers)
	if customers != 0 {
		t.Errorf("customers saved = %d, want 0", customers)
	}
}

func TestCreate_TiersFromTwoEventsRejected(t *testing.T) {
	svc, db := newTestService(t, nil)
	a := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	b := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)

	_, _, err := svc.Create(context.Background(), uuid.NewString(),
		bookingRequest("a@example.com", ItemRequest{a, 1}, ItemRequest{b, 1}))
	if !errors.Is(err, ErrMixedEvents) {
		t.Fatalf("err = %v, want ErrMixedEvents", err)
	}

	if testdb.Available(t, db, a) != 10 || testdb.Available(t, db, b) != 10 {
		t.Error("stock changed, want both tiers untouched")
	}
}

func TestCreate_PaymentDeclinedGivesStockBack(t *testing.T) {
	svc, db := newTestService(t, &payments.DeclinedError{Code: payments.CodeInsufficientFunds})
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "FRONT_ROW", 5000, 10)
	key := uuid.NewString()

	_, _, err := svc.Create(context.Background(), key, bookingRequest("a@example.com", ItemRequest{tier, 3}))
	if !errors.Is(err, payments.ErrDeclined) {
		t.Fatalf("err = %v, want a decline", err)
	}

	b, err := svc.repo.GetByIdempotencyKey(context.Background(), key)
	if err != nil {
		t.Fatal(err)
	}
	if b.Status != StatusFailed {
		t.Errorf("status = %s, want FAILED", b.Status)
	}
	if b.PaymentID == nil || !strings.HasPrefix(*b.PaymentID, "pi_fake_") {
		t.Errorf("payment id = %v, want the declined payment's id", b.PaymentID)
	}
	if n := testdb.Available(t, db, tier); n != 10 {
		t.Errorf("available = %d, want 10", n)
	}
}

func TestCreate_ProviderErrorReleasesHold(t *testing.T) {
	svc, db := newTestService(t, payments.ErrProviderUnavailable)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	key := uuid.NewString()

	_, _, err := svc.Create(context.Background(), key, bookingRequest("a@example.com", ItemRequest{tier, 2}))
	if !errors.Is(err, payments.ErrProviderUnavailable) {
		t.Fatalf("err = %v, want ErrProviderUnavailable", err)
	}

	b, _ := svc.repo.GetByIdempotencyKey(context.Background(), key)
	if b.Status != StatusFailed || b.PaymentProvider == nil || *b.PaymentProvider != "fake" || b.PaymentID != nil {
		t.Errorf("booking = %+v, want FAILED, provider fake, no payment id", b)
	}
	if n := testdb.Available(t, db, tier); n != 10 {
		t.Errorf("available = %d, want 10", n)
	}
}

func TestCreate_SameKeyAfterDeclineDoesNotChargeAgain(t *testing.T) {
	svc, db := newTestService(t, &payments.DeclinedError{Code: payments.CodeCardDeclined})
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	key := uuid.NewString()
	req := bookingRequest("a@example.com", ItemRequest{tier, 1})

	svc.Create(context.Background(), key, req)
	b, created, err := svc.Create(context.Background(), key, req)

	if err != nil || created || b.Status != StatusFailed {
		t.Fatalf("retry = %s, created %v, %v; want the FAILED booking", b.Status, created, err)
	}
	if n := chargeCalls(svc); n != 1 {
		t.Errorf("charged %d times, want 1", n)
	}
}

func TestReleaseExpired(t *testing.T) {
	svc, db := newTestService(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	held := holdBooking(t, db, []ItemRequest{{TierID: tier, Quantity: 4}})

	if _, err := db.Exec(`UPDATE bookings SET expires_at = NOW() - INTERVAL '1 minute' WHERE id = $1`, held.ID); err != nil {
		t.Fatal(err)
	}

	// Other tests may leave expired holds behind, so expect at least this one.
	n, err := svc.ReleaseExpired(context.Background())
	if err != nil || n < 1 {
		t.Fatalf("ReleaseExpired = %d, %v; want at least 1", n, err)
	}

	b, _ := svc.repo.GetByID(context.Background(), held.ID)
	if b.Status != StatusExpired {
		t.Errorf("status = %s, want EXPIRED", b.Status)
	}
	if avail := testdb.Available(t, db, tier); avail != 10 {
		t.Errorf("available = %d, want 10", avail)
	}

	n, err = svc.ReleaseExpired(context.Background())
	if err != nil || n != 0 {
		t.Errorf("second ReleaseExpired = %d, %v; want 0", n, err)
	}
}
