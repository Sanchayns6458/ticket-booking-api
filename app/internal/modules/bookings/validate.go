package bookings

import (
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
	"github.com/google/uuid"
)

const (
	maxTiersPerBooking = 3
	maxTicketsPerTier  = 10
)

// validateCreateRequest checks a booking request and cleans it up in place:
// strings are trimmed, the country is uppercased, an empty phone or country
// becomes nil, and spaces and dashes are removed from the card number.
func validateCreateRequest(req *CreateBookingRequest) error {
	c := &req.Customer

	c.FullName = strings.TrimSpace(c.FullName)
	if c.FullName == "" || len(c.FullName) > 255 {
		return errors.New(MsgInvalidFullName)
	}

	c.Email = strings.TrimSpace(c.Email)
	addr, err := mail.ParseAddress(c.Email)
	if err != nil || addr.Address != c.Email || len(c.Email) > 255 {
		return errors.New(MsgInvalidEmail)
	}

	c.Phone = trimToNil(c.Phone)
	if c.Phone != nil && len(*c.Phone) > 30 {
		return errors.New(MsgInvalidPhone)
	}

	c.Country = trimToNil(c.Country)
	if c.Country != nil {
		country := strings.ToUpper(*c.Country)
		if !isCountryCode(country) {
			return errors.New(MsgInvalidCountry)
		}
		c.Country = &country
	}

	if len(req.Items) == 0 || len(req.Items) > maxTiersPerBooking {
		return errors.New(MsgInvalidItems)
	}

	seen := map[string]bool{}
	for i := range req.Items {
		item := &req.Items[i]

		// Store the standard lowercase form, so the duplicate check, the lock
		// order and Postgres all see one spelling of each id.
		id, err := uuid.Parse(strings.TrimSpace(item.TierID))
		if err != nil {
			return errors.New(MsgInvalidTierID)
		}
		item.TierID = id.String()
		if item.Quantity < 1 || item.Quantity > maxTicketsPerTier {
			return errors.New(MsgInvalidQuantity)
		}
		if seen[item.TierID] {
			return errors.New(MsgDuplicateTier)
		}
		seen[item.TierID] = true
	}

	return payments.ValidateCard(&req.Payment, time.Now())
}

func trimToNil(s *string) *string {
	if s == nil {
		return nil
	}

	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func isCountryCode(s string) bool {
	if len(s) != 2 {
		return false
	}

	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}
