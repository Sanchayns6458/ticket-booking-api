package payments

import (
	"context"
	"errors"
	"regexp"
	"testing"
)

var paymentIDPattern = regexp.MustCompile(`^pi_[A-Za-z0-9]{24}$`)

func charge(t *testing.T, number string) (ChargeResult, error) {
	t.Helper()
	card := Card{Number: number, ExpMonth: 12, ExpYear: 2030, CVC: "123"}
	return Simulator{}.Charge(context.Background(), ChargeRequest{AmountCents: 1000, Card: card})
}

func TestSimulator_TestCards(t *testing.T) {
	successes := []string{"4242424242424242", "5555555555554444"}
	for _, number := range successes {
		res, err := charge(t, number)
		if err != nil {
			t.Errorf("%s: err = %v, want success", number, err)
		}
		if !paymentIDPattern.MatchString(res.PaymentID) {
			t.Errorf("%s: payment id %q does not look like pi_ + 24 characters", number, res.PaymentID)
		}
	}

	declines := map[string]string{
		"4000000000000002": "card_declined",
		"4000000000009995": "insufficient_funds",
	}
	for number, code := range declines {
		res, err := charge(t, number)
		var declined *DeclinedError
		if !errors.Is(err, ErrDeclined) || !errors.As(err, &declined) || declined.Code != code {
			t.Errorf("%s: err = %v, want decline %s", number, err, code)
		}
		if !paymentIDPattern.MatchString(res.PaymentID) {
			t.Errorf("%s: declined payment id %q, want pi_ id", number, res.PaymentID)
		}
	}

	res, err := charge(t, "4000000000000119")
	if !errors.Is(err, ErrProviderUnavailable) || res.PaymentID != "" {
		t.Errorf("provider error card: got %q, %v; want no id and ErrProviderUnavailable", res.PaymentID, err)
	}
}

func TestDeclinedError_Message(t *testing.T) {
	err := &DeclinedError{Code: "insufficient_funds"}
	if err.Error() != "payment was declined: insufficient funds" {
		t.Errorf("message = %q", err.Error())
	}
}

func TestSimulator_PaymentIDsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 200; i++ {
		seen[newPaymentID()] = true
	}
	if len(seen) != 200 {
		t.Errorf("got %d distinct ids from 200, want 200", len(seen))
	}
}

func TestNewProvider(t *testing.T) {
	p, err := NewProvider("simulator")
	if err != nil || p.Name() != "simulator" {
		t.Fatalf("NewProvider(simulator) = %v, %v", p, err)
	}

	for _, name := range []string{"stripe", ""} {
		if _, err := NewProvider(name); err == nil {
			t.Errorf("NewProvider(%q) err = nil, want error", name)
		}
	}
}
