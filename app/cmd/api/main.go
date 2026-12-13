// Command api starts the ticket booking HTTP API server.
//
// Configuration is read from environment variables, or from a .env file
// in the working directory (see the config package). Main settings:
//   - PORT: port the server listens on (default "8080")
//   - ENV:  runtime environment, e.g. "development" or "production"
//
// Run it locally from the app folder with:
//
//	go run ./cmd/api
package main

import (
	"net/http"

	"github.com/Sanchayns6458/ticket-booking-api/internal/config"
	"github.com/Sanchayns6458/ticket-booking-api/internal/database"
	"github.com/Sanchayns6458/ticket-booking-api/internal/logger"
	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/events"
	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/healthz"
	"github.com/Sanchayns6458/ticket-booking-api/internal/server"
)

// main wires the application together: it loads the configuration,
// registers every module's routes on one router, and starts the server.
func main() {
	// Load settings (PORT, ENV, ...) from the environment and .env file.
	cfg := config.MustConfig()

	// JSON logger: debug level in development, info level in production.
	appLogger := logger.LoadLogger(cfg)

	// Load database configuration and connect to the database. This will panic if the
	db, err := database.MustPostgresConfig(cfg)

	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Router for version 1 of the API. Modules register their routes here
	// without the prefix, e.g. "GET /events".
	mux := http.NewServeMux()
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1/", mux)) // catch-all for unregistered routes

	// Register each module's routes here.
	healthz.RegisterHealthzRoutes(mux)                               // /api/mux/healthz (any method)
	events.NewEventHandler(mux, db, appLogger).RegisterEventRoutes() // GET /api/mux/events, GET /api/v1/events/{id}

	// Start the HTTP server. This blocks until the server stops, so any
	// setup must happen above this line.
	server.MustServerConfig(cfg, mux)
}
