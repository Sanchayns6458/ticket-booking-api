package main

import (
	"net/http"

	"github.com/Sanchayns6458/ticket-booking-api/internal/config"
	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/healthz"
	"github.com/Sanchayns6458/ticket-booking-api/internal/server"
)

func main() {
	cfg := config.MustConfig()

	mux := http.NewServeMux()

	// Register health check routes
	healthz.RegisterHealthzRoutes(mux)

	server.MustServerConfig(cfg, mux)
}
