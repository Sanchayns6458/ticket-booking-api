// Package events serves the concert catalog: list all events and find one by ID.
package events

import "time"

// Event is one row of the events table.
type Event struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	Thumbnail   *string    `json:"thumbnail"`
	Venue       string     `json:"venue"`
	StartsAt    time.Time  `json:"starts_at"`
	EndsAt      *time.Time `json:"ends_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// Tier is one ticket tier of an event with its stock. Sold-out tiers are
// included with AvailableQuantity 0.
type Tier struct {
	ID                string `json:"id"`
	Name              string `json:"name"`
	PriceCents        int64  `json:"price_cents"`
	TotalQuantity     int    `json:"total_quantity"`
	AvailableQuantity int    `json:"available_quantity"`
}

// EventDetail is an event with all of its tiers, returned by GET /events/{id}.
type EventDetail struct {
	Event
	Tiers []Tier `json:"tiers"`
}
