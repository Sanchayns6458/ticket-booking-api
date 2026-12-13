// Command seed fills the database with sample data for local development.
//
// Run the migrations first, then run this from the app folder:
//
//	go run ./cmd/migrate up
//	go run ./cmd/seed
//
// It is safe to run more than once: rows that already exist are skipped.
package main

import (
	"context"
	"log"
	"time"

	"github.com/Sanchayns6458/ticket-booking-api/db/seeders"
	"github.com/Sanchayns6458/ticket-booking-api/internal/config"
	"github.com/Sanchayns6458/ticket-booking-api/internal/database"
)

func main() {
	cfg := config.MustConfig()

	db, err := database.MustPostgresConfig(cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	log.Println("Seeding events...")
	inserted, err := seeders.SeedEvents(ctx, db)
	if err != nil {
		log.Fatalf("seed events: %v", err)
	}
	log.Printf("Events seeded: %d new rows", inserted)

	log.Println("Seeding ticket tiers...")
	inserted, err = seeders.SeedTicketTiers(ctx, db)
	if err != nil {
		log.Fatalf("seed ticket tiers: %v", err)
	}
	log.Printf("Ticket tiers seeded: %d new rows", inserted)
}
