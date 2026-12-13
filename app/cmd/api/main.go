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
	"context"
	"net/http"
	"time"

	"github.com/Sanchayns6458/ticket-booking-api/internal/config"
	"github.com/Sanchayns6458/ticket-booking-api/internal/database"
	"github.com/Sanchayns6458/ticket-booking-api/internal/logger"
	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/bookings"
	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/events"
	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/healthz"
	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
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

	// Payment provider from PAYMENT_PROVIDER. An unknown name stops the server here.
	paymentProvider := payments.MustProvider(cfg.PaymentProvider)

	// Router for version 1 of the API. Modules register their routes here
	// without the prefix, e.g. "GET /events".
	v1 := http.NewServeMux()

	// Register each module's routes here.
	healthz.RegisterHealthzRoutes(v1)                                                                        // /api/v1/healthz (any method)
	events.NewEventHandler(v1, db, appLogger).RegisterEventRoutes()                                          // GET /api/v1/events, GET /api/v1/events/{id}
	bookingService := bookings.NewBookingHandler(v1, db, appLogger, paymentProvider).RegisterBookingRoutes() // POST /api/v1/bookings, GET /api/v1/bookings/{id}

	// Every minute, give back the tickets of bookings stuck in PENDING past their hold.
	bookings.StartExpiryWorker(context.Background(), bookingService, appLogger, time.Minute)

	// Main router. Requests under /api/v1/ have the prefix removed and go to v1,
	// so "/api/v1/events" reaches the "GET /events" route. It must be a separate
	// router: stripping the prefix and sending the request back into the same
	// router makes it redirect instead of answering.
	mux := http.NewServeMux()
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", v1))

	// Start the HTTP server. This blocks until the server stops, so any
	// setup must happen above this line.
	server.MustServerConfig(cfg, mux)
}
