package payments

import (
	"context"
	"errors"
	"fmt"
)

// Decline codes a provider can return.
const (
	CodeCardDeclined      = "card_declined"
	CodeInsufficientFunds = "insufficient_funds"
)

var (
	// ErrDeclined matches any DeclinedError with errors.Is.
	ErrDeclined            = errors.New(MsgPaymentDeclined)
	ErrProviderUnavailable = errors.New(MsgProviderUnavailable)
)

// DeclinedError means the provider refused the card, for the reason in Code.
type DeclinedError struct {
	Code string
}

func (e *DeclinedError) Error() string {
	if reason, ok := declineReasons[e.Code]; ok {
		return MsgPaymentDeclined + ": " + reason
	}
	return MsgPaymentDeclined
}

func (e *DeclinedError) Is(target error) bool {
	return target == ErrDeclined
}

type ChargeRequest struct {
	AmountCents int64
	Card        Card
}

// ChargeResult holds the provider's payment id. It is set when the charge
// succeeds and when it is declined, and empty when the provider failed.
type ChargeResult struct {
	PaymentID string
}

// Provider charges a card. To add a provider, implement this interface in a
// new file and add a case to NewProvider.
type Provider interface {
	Name() string
	Charge(ctx context.Context, req ChargeRequest) (ChargeResult, error)
}

// NewProvider returns the provider with the given name.
func NewProvider(name string) (Provider, error) {
	switch name {
	case "simulator":
		return Simulator{}, nil
	default:
		return nil, fmt.Errorf("%s: %q", MsgUnknownProvider, name)
	}
}

// MustProvider is NewProvider that panics, so a wrong PAYMENT_PROVIDER stops
// the server at startup instead of failing the first booking.
func MustProvider(name string) Provider {
	provider, err := NewProvider(name)
	if err != nil {
		panic(err)
	}
	return provider
}
