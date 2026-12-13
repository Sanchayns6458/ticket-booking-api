package bookings

import (
	"database/sql"
	"log/slog"
	"net/http"

	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
)

// Handler for the bookings module.
type BookingHandler struct {
	mux      *http.ServeMux
	db       *sql.DB
	logger   *slog.Logger
	provider payments.Provider
}

func NewBookingHandler(mux *http.ServeMux, db *sql.DB, logger *slog.Logger, provider payments.Provider) *BookingHandler {
	return &BookingHandler{
		mux:      mux,
		db:       db,
		logger:   logger,
		provider: provider,
	}
}

// RegisterBookingRoutes adds the bookings routes to mux and returns the
// service, so main can start the expiry worker with it.
func (bh *BookingHandler) RegisterBookingRoutes() *Service {
	service := NewService(NewRepository(bh.db, bh.logger), bh.provider)
	handler := newHandler(service, bh.logger)

	bh.mux.HandleFunc("POST /bookings", handler.CreateBooking)
	bh.mux.HandleFunc("GET /bookings/{id}", handler.FindBooking)

	return service
}
