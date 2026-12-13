package bookings

import (
	"database/sql"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
	"github.com/Sanchayns6458/ticket-booking-api/internal/testdb"
	"github.com/google/uuid"
)

type apiResponse struct {
	Status  bool    `json:"status"`
	Message string  `json:"message"`
	Data    Booking `json:"data"`
}

// newTestMux serves the bookings routes with a fake provider that returns payErr.
func newTestMux(t *testing.T, payErr error) (*http.ServeMux, *sql.DB) {
	t.Helper()
	svc, db := newTestService(t, payErr)
	return serveBookings(svc), db
}

func serveBookings(svc *Service) *http.ServeMux {
	h := newHandler(svc, slog.New(slog.NewTextHandler(io.Discard, nil)))

	mux := http.NewServeMux()
	mux.HandleFunc("POST /bookings", h.CreateBooking)
	mux.HandleFunc("GET /bookings/{id}", h.FindBooking)
	return mux
}

func do(t *testing.T, mux *http.ServeMux, method, path, key, body string) (int, apiResponse) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	var resp apiResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("response is not JSON: %q", rec.Body.String())
	}
	return rec.Code, resp
}

func bookingBody(tierID string, qty int) string {
	return bookingBodyWithCard(tierID, qty, "4242 4242 4242 4242")
}

func bookingBodyWithCard(tierID string, qty int, card string) string {
	return `{"customer":{"full_name":"Test User","email":"test@example.com","country":"np"},` +
		`"items":[{"tier_id":"` + tierID + `","quantity":` + strconv.Itoa(qty) + `}],` +
		`"payment":{"card_number":"` + card + `","exp_month":12,"exp_year":2030,"cvc":"123"}}`
}

func TestCreateBooking_201(t *testing.T) {
	mux, db := newTestMux(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)

	code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBody(tier, 2))

	if code != http.StatusCreated || !resp.Status || resp.Message != MsgBookingConfirmed {
		t.Fatalf("got %d %+v, want 201 %q", code, resp, MsgBookingConfirmed)
	}
	if resp.Data.Status != StatusConfirmed || resp.Data.TotalCents != 2000 {
		t.Errorf("data = %+v, want CONFIRMED 2000", resp.Data)
	}
}

func TestCreateBooking_SameKey200(t *testing.T) {
	mux, db := newTestMux(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	key := uuid.NewString()

	_, first := do(t, mux, "POST", "/bookings", key, bookingBody(tier, 2))
	code, second := do(t, mux, "POST", "/bookings", key, bookingBody(tier, 2))

	if code != http.StatusOK || second.Message != MsgBookingAlreadyExists || second.Data.ID != first.Data.ID {
		t.Fatalf("got %d %+v, want 200 with id %s", code, second, first.Data.ID)
	}
}

func TestCreateBooking_MissingKey400(t *testing.T) {
	mux, _ := newTestMux(t, nil)

	for _, key := range []string{"", "not-a-uuid"} {
		code, resp := do(t, mux, "POST", "/bookings", key, bookingBody(uuid.NewString(), 1))
		if code != http.StatusBadRequest || resp.Message != MsgInvalidIdempotencyKey {
			t.Errorf("key %q: got %d %q, want 400 %q", key, code, resp.Message, MsgInvalidIdempotencyKey)
		}
	}
}

func TestCreateBooking_BadJSON400(t *testing.T) {
	mux, _ := newTestMux(t, nil)

	for _, body := range []string{`{"customer":`, `{"customer":{},"items":[],"extra":1}`} {
		code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), body)
		if code != http.StatusBadRequest || resp.Message != MsgInvalidBody {
			t.Errorf("body %s: got %d %q, want 400 %q", body, code, resp.Message, MsgInvalidBody)
		}
	}
}

func TestCreateBooking_Validation422(t *testing.T) {
	mux, _ := newTestMux(t, nil)
	body := `{"customer":{"full_name":"  ","email":"test@example.com"},"items":[{"tier_id":"` + uuid.NewString() + `","quantity":1}]}`

	code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), body)

	if code != http.StatusUnprocessableEntity || resp.Status || resp.Message != MsgInvalidFullName {
		t.Fatalf("got %d %+v, want 422 %q", code, resp, MsgInvalidFullName)
	}
}

func TestCreateBooking_UnknownTier422(t *testing.T) {
	mux, _ := newTestMux(t, nil)

	code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBody(uuid.NewString(), 1))

	if code != http.StatusUnprocessableEntity || resp.Message != MsgTierNotFound {
		t.Fatalf("got %d %q, want 422 %q", code, resp.Message, MsgTierNotFound)
	}
}

func TestCreateBooking_SoldOut409(t *testing.T) {
	mux, db := newTestMux(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "VIP", 10000, 1)

	code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBody(tier, 2))

	if code != http.StatusConflict || resp.Message != MsgNotEnoughTickets {
		t.Fatalf("got %d %q, want 409 %q", code, resp.Message, MsgNotEnoughTickets)
	}
}

func TestCreateBooking_PaymentDeclined402(t *testing.T) {
	mux, db := newTestMux(t, &payments.DeclinedError{Code: payments.CodeInsufficientFunds})
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)

	code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBody(tier, 1))

	want := "payment was declined: insufficient funds"
	if code != http.StatusPaymentRequired || resp.Message != want {
		t.Fatalf("got %d %q, want 402 %q", code, resp.Message, want)
	}
}

func TestCreateBooking_SameKeyAfterFailure409(t *testing.T) {
	for _, payErr := range []error{
		&payments.DeclinedError{Code: payments.CodeCardDeclined},
		payments.ErrProviderUnavailable,
	} {
		mux, db := newTestMux(t, payErr)
		tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
		key := uuid.NewString()

		do(t, mux, "POST", "/bookings", key, bookingBody(tier, 1))
		code, resp := do(t, mux, "POST", "/bookings", key, bookingBody(tier, 1))

		if code != http.StatusConflict || resp.Status || resp.Message != MsgBookingNotCompleted {
			t.Errorf("%v: retry got %d %q, want 409 %q", payErr, code, resp.Message, MsgBookingNotCompleted)
		}
	}
}

func TestCreateBooking_ProviderError502(t *testing.T) {
	mux, db := newTestMux(t, payments.ErrProviderUnavailable)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)

	code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBody(tier, 1))

	if code != http.StatusBadGateway || resp.Message != payments.MsgProviderUnavailable {
		t.Fatalf("got %d %q, want 502 %q", code, resp.Message, payments.MsgProviderUnavailable)
	}
}

func TestCreateBooking_InvalidCard422(t *testing.T) {
	mux, db := newTestMux(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)

	code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBodyWithCard(tier, 1, "4242 4242 4242 4241"))

	if code != http.StatusUnprocessableEntity || resp.Message != payments.MsgInvalidCardNumber {
		t.Fatalf("got %d %q, want 422 %q", code, resp.Message, payments.MsgInvalidCardNumber)
	}
	if n := testdb.Available(t, db, tier); n != 10 {
		t.Errorf("available = %d, want 10", n)
	}
}

func TestCreateBooking_SimulatorTestCards(t *testing.T) {
	repo, db := newTestRepo(t)
	mux := serveBookings(NewService(repo, payments.Simulator{}))
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)

	code, resp := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBodyWithCard(tier, 1, "4242 4242 4242 4242"))
	if code != http.StatusCreated || resp.Data.PaymentProvider == nil || *resp.Data.PaymentProvider != "simulator" {
		t.Fatalf("success card: got %d %+v, want 201 from simulator", code, resp)
	}
	if resp.Data.PaymentID == nil || !strings.HasPrefix(*resp.Data.PaymentID, "pi_") || len(*resp.Data.PaymentID) != 27 {
		t.Errorf("payment id = %v, want pi_ + 24 characters", resp.Data.PaymentID)
	}

	code, resp = do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBodyWithCard(tier, 1, "4000 0000 0000 0002"))
	if code != http.StatusPaymentRequired || resp.Message != "payment was declined: card declined" {
		t.Fatalf("declined card: got %d %q, want 402", code, resp.Message)
	}
	if n := testdb.Available(t, db, tier); n != 9 {
		t.Errorf("available = %d, want 9 (one paid, one declined)", n)
	}
}

func TestFindBooking_200(t *testing.T) {
	mux, db := newTestMux(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	_, created := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBody(tier, 1))

	code, resp := do(t, mux, "GET", "/bookings/"+created.Data.ID, "", "")

	if code != http.StatusOK || resp.Message != MsgBookingFetched || resp.Data.ID != created.Data.ID {
		t.Fatalf("got %d %+v, want 200 with id %s", code, resp, created.Data.ID)
	}
	if len(resp.Data.Items) != 1 || resp.Data.Items[0].TierName != "GA" {
		t.Errorf("items = %+v, want one GA item", resp.Data.Items)
	}
}

func TestFindBooking_UppercaseID200(t *testing.T) {
	mux, db := newTestMux(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	_, created := do(t, mux, "POST", "/bookings", uuid.NewString(), bookingBody(tier, 1))

	code, resp := do(t, mux, "GET", "/bookings/urn:uuid:"+strings.ToUpper(created.Data.ID), "", "")

	if code != http.StatusOK || resp.Data.ID != created.Data.ID {
		t.Fatalf("got %d %q, want 200 with id %s", code, resp.Message, created.Data.ID)
	}
}

func TestCreateBooking_KeySpellingsAreOneKey(t *testing.T) {
	mux, db := newTestMux(t, nil)
	tier := testdb.NewTier(t, db, testdb.NewEvent(t, db), "GA", 1000, 10)
	key := uuid.NewString()

	_, first := do(t, mux, "POST", "/bookings", key, bookingBody(tier, 1))
	code, second := do(t, mux, "POST", "/bookings", "{"+strings.ToUpper(key)+"}", bookingBody(tier, 1))

	if code != http.StatusOK || second.Data.ID != first.Data.ID {
		t.Fatalf("got %d id %s, want 200 with id %s", code, second.Data.ID, first.Data.ID)
	}
	if n := testdb.Available(t, db, tier); n != 9 {
		t.Errorf("available = %d, want 9", n)
	}
}

func TestFindBooking_404(t *testing.T) {
	mux, _ := newTestMux(t, nil)

	for _, id := range []string{"abc", uuid.NewString()} {
		code, resp := do(t, mux, "GET", "/bookings/"+id, "", "")
		if code != http.StatusNotFound || resp.Message != MsgBookingNotFound {
			t.Errorf("id %s: got %d %q, want 404 %q", id, code, resp.Message, MsgBookingNotFound)
		}
	}
}
