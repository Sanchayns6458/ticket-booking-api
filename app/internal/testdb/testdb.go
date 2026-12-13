// Package testdb gives tests a connection to the test database and helpers to
// create their own rows, so tests never depend on seed data or on each other.
package testdb

import (
	"database/sql"
	"os"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// Open connects to TEST_DATABASE_URL, or skips the test when it is not set.
func Open(t *testing.T) *sql.DB {
	t.Helper()

	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}

	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	if err := db.Ping(); err != nil {
		t.Fatalf("ping test database: %v", err)
	}
	return db
}

// NewEvent inserts an event starting tomorrow and returns its id.
func NewEvent(t *testing.T, db *sql.DB) string {
	t.Helper()

	var id string
	err := db.QueryRow(
		`INSERT INTO events (name, venue, starts_at) VALUES ($1, $2, $3) RETURNING id`,
		"Test Concert", "Test Venue", time.Now().Add(24*time.Hour),
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert event: %v", err)
	}
	return id
}

// NewTier inserts a tier with qty tickets available and returns its id.
func NewTier(t *testing.T, db *sql.DB, eventID, name string, priceCents int64, qty int) string {
	t.Helper()

	var id string
	err := db.QueryRow(
		`INSERT INTO ticket_tiers (event_id, name, price_cents, total_quantity, available_quantity)
		 VALUES ($1, $2, $3, $4, $4) RETURNING id`,
		eventID, name, priceCents, qty,
	).Scan(&id)
	if err != nil {
		t.Fatalf("insert tier: %v", err)
	}
	return id
}

// Available returns how many tickets a tier has left.
func Available(t *testing.T, db *sql.DB, tierID string) int {
	t.Helper()

	var n int
	if err := db.QueryRow(`SELECT available_quantity FROM ticket_tiers WHERE id = $1`, tierID).Scan(&n); err != nil {
		t.Fatalf("read available quantity: %v", err)
	}
	return n
}
