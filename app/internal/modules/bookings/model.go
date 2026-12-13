// Package bookings lets customers book tickets for an event and pay for them.
package bookings

import (
	"time"

	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
)

// Booking statuses.
const (
	StatusPending   = "PENDING"
	StatusConfirmed = "CONFIRMED"
	StatusFailed    = "FAILED"
	StatusExpired   = "EXPIRED"
)

// Customer is the person filling in the booking form.
type Customer struct {
	FullName string  `json:"full_name"`
	Email    string  `json:"email"`
	Phone    *string `json:"phone"`
	Country  *string `json:"country"`
}

// ItemRequest asks for a number of tickets from one tier.
type ItemRequest struct {
	TierID   string `json:"tier_id"`
	Quantity int    `json:"quantity"`
}

// CreateBookingRequest is the body of POST /bookings.
type CreateBookingRequest struct {
	Customer Customer      `json:"customer"`
	Items    []ItemRequest `json:"items"`
	Payment  payments.Card `json:"payment"`
}

// BookingItem is one row of the booking_items table.
type BookingItem struct {
	TicketTierID   string `json:"ticket_tier_id"`
	TierName       string `json:"tier_name"`
	Quantity       int    `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
}

// Booking is one row of the bookings table with its items.
type Booking struct {
	ID              string        `json:"id"`
	EventID         string        `json:"event_id"`
	CustomerID      string        `json:"customer_id"`
	Status          string        `json:"status"`
	TotalCents      int64         `json:"total_cents"`
	PaymentProvider *string       `json:"payment_provider"`
	PaymentID       *string       `json:"payment_id"`
	ExpiresAt       time.Time     `json:"expires_at"`
	CreatedAt       time.Time     `json:"created_at"`
	UpdatedAt       time.Time     `json:"updated_at"`
	Items           []BookingItem `json:"items"`
}
