package payments

import (
	"context"
	"crypto/rand"
	"math/big"
	mathrand "math/rand/v2"
	"time"
)

// Test card numbers, the same ones Stripe uses in test mode. Any other valid
// card number succeeds.
const (
	cardSucceeds          = "4242424242424242"
	cardDeclined          = "4000000000000002"
	cardInsufficientFunds = "4000000000009995"
	cardProviderError     = "4000000000000119"
)

const paymentIDChars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// Simulator pretends to be a payment provider. The card number decides the
// outcome, so every result can be shown on demand.
type Simulator struct{}

func (Simulator) Name() string {
	return "simulator"
}

func (Simulator) Charge(ctx context.Context, req ChargeRequest) (ChargeResult, error) {
	// Wait like a real provider would.
	delay := time.Duration(50+mathrand.IntN(151)) * time.Millisecond
	select {
	case <-time.After(delay):
	case <-ctx.Done():
		return ChargeResult{}, ctx.Err()
	}

	switch req.Card.Number {
	case cardProviderError:
		return ChargeResult{}, ErrProviderUnavailable
	case cardDeclined:
		return ChargeResult{PaymentID: newPaymentID()}, &DeclinedError{Code: CodeCardDeclined}
	case cardInsufficientFunds:
		return ChargeResult{PaymentID: newPaymentID()}, &DeclinedError{Code: CodeInsufficientFunds}
	default:
		return ChargeResult{PaymentID: newPaymentID()}, nil
	}
}

// newPaymentID makes an id in Stripe's PaymentIntent format: "pi_" and 24
// random letters and digits.
func newPaymentID() string {
	id := make([]byte, 24)
	charCount := big.NewInt(int64(len(paymentIDChars)))

	for i := range id {
		n, err := rand.Int(rand.Reader, charCount)
		if err != nil {
			panic(err) // crypto/rand never fails on supported platforms
		}
		id[i] = paymentIDChars[n.Int64()]
	}

	return "pi_" + string(id)
}
