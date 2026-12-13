package events

import (
	"database/sql"
	"log/slog"
	"net/http"
)

// Handler for the events module.
type EventHandler struct {
	mux    *http.ServeMux
	db     *sql.DB
	logger *slog.Logger
}

func NewEventHandler(mux *http.ServeMux, db *sql.DB, logger *slog.Logger) *EventHandler {
	return &EventHandler{
		mux:    mux,
		db:     db,
		logger: logger,
	}
}

// RegisterEventRoutes adds the events routes to mux.
func (eh *EventHandler) RegisterEventRoutes() {
	handler := NewHandler(NewRepository(eh.db, eh.logger))

	eh.mux.HandleFunc("GET /events", handler.ListEvents)
	eh.mux.HandleFunc("GET /events/{id}", handler.FindEvent)
}
