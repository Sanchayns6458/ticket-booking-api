package main

import (
	"log"
	"os"

	"github.com/Sanchayns6458/ticket-booking-api/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a migration command (up or down)")
	}

	config := config.MustConfig()

	switch os.Args[1] {
	case "up":
		log.Println("Running migrations up...")
		runMigrationsUp(config.DbURL)
		// Call your migration function here
		log.Println("Migrations up completed")
	case "down":
		log.Println("Running migrations down...")
		runMigrationsDown(config.DbURL)
		// Call your migration function here
		log.Println("Migrations down completed")
	default:
		log.Fatalf("Unknown command: %s. Use 'up' or 'down'", os.Args[1])
	}
}

func runMigrationsUp(dbURL string) {
	m, err := migrate.New(
		"file://db/migrations",
		dbURL)
	if err != nil {
		log.Fatal(err)
	}
	if err := m.Up(); err != nil {
		log.Fatal(err)
	}

}

func runMigrationsDown(dbURL string) {
	m, err := migrate.New(
		"file://db/migrations",
		dbURL)

	if err != nil {
		log.Fatal(err)
	}
	if err := m.Steps(-1); err != nil {
		log.Fatal(err)
	}
}
