// Package payments charges customers through a payment provider. The provider
// is picked by name at startup, so it can be swapped without touching the
// code that books tickets.
package payments

import (
	"errors"
	"strings"
	"time"
)

// Card is the card the customer typed in. It is only used while the charge
// runs and is never stored or logged.
type Card struct {
	Number   string `json:"card_number"`
	ExpMonth int    `json:"exp_month"`
	ExpYear  int    `json:"exp_year"`
	CVC      string `json:"cvc"`
}

// ValidateCard checks the card and removes spaces and dashes from its number.
func ValidateCard(c *Card, now time.Time) error {
	c.Number = strings.NewReplacer(" ", "", "-", "").Replace(c.Number)
	if len(c.Number) < 12 || len(c.Number) > 19 || !isDigits(c.Number) || !passesLuhn(c.Number) {
		return errors.New(MsgInvalidCardNumber)
	}

	if c.ExpMonth < 1 || c.ExpMonth > 12 {
		return errors.New(MsgInvalidCardExpiry)
	}
	if c.ExpYear < now.Year() || (c.ExpYear == now.Year() && c.ExpMonth < int(now.Month())) {
		return errors.New(MsgInvalidCardExpiry)
	}

	c.CVC = strings.TrimSpace(c.CVC)
	if len(c.CVC) < 3 || len(c.CVC) > 4 || !isDigits(c.CVC) {
		return errors.New(MsgInvalidCardCVC)
	}

	return nil
}

func isDigits(s string) bool {
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return s != ""
}

// passesLuhn runs the checksum every card number carries, which catches typos.
func passesLuhn(number string) bool {
	sum := 0
	double := false

	for i := len(number) - 1; i >= 0; i-- {
		digit := int(number[i] - '0')
		if double {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
		double = !double
	}

	return sum%10 == 0
}
