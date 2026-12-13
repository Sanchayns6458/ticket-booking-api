package events

import (
	"errors"
	"net/http"

	"github.com/Sanchayns6458/ticket-booking-api/internal/response"
	"github.com/google/uuid"
)

type Handler struct {
	repo *Repository
}

func NewHandler(repo *Repository) *Handler {
	return &Handler{repo: repo}
}

// ListEvents handles GET /events.
func (h *Handler) ListEvents(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	h.repo.logger.DebugContext(ctx, LogListEventsRequest, "method", r.Method, "path", r.URL.Path)

	events, err := h.repo.GetAll(ctx)
	if err != nil {
		h.repo.logger.ErrorContext(ctx, LogListEventsFailed,
			"method", r.Method,
			"path", r.URL.Path,
			"error", err,
		)
		response.Error(w, http.StatusInternalServerError, response.MsgInternalServerError)
		return
	}

	response.Success(w, http.StatusOK, MsgEventsFetched, events)
}

// FindEvent handles GET /events/{id}.
func (h *Handler) FindEvent(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	h.repo.logger.DebugContext(ctx, LogFindEventRequest, "method", r.Method, "path", r.URL.Path, "event_id", id)

	// The id column is a UUID, so anything else can't match an event.
	if _, err := uuid.Parse(id); err != nil {
		h.repo.logger.DebugContext(ctx, LogInvalidEventID, "event_id", id)
		response.Error(w, http.StatusNotFound, MsgEventNotFound)
		return
	}

	event, err := h.repo.GetByID(ctx, id)
	if errors.Is(err, ErrEventNotFound) {
		h.repo.logger.DebugContext(ctx, LogEventNotFound, "event_id", id)
		response.Error(w, http.StatusNotFound, MsgEventNotFound)
		return
	}
	if err != nil {
		h.repo.logger.ErrorContext(ctx, LogFindEventFailed,
			"method", r.Method,
			"path", r.URL.Path,
			"event_id", id,
			"error", err,
		)
		response.Error(w, http.StatusInternalServerError, response.MsgInternalServerError)
		return
	}

	tiers, err := h.repo.GetTiers(ctx, id)
	if err != nil {
		h.repo.logger.ErrorContext(ctx, LogFindEventFailed,
			"method", r.Method,
			"path", r.URL.Path,
			"event_id", id,
			"error", err,
		)
		response.Error(w, http.StatusInternalServerError, response.MsgInternalServerError)
		return
	}

	response.Success(w, http.StatusOK, MsgEventFetched, EventDetail{Event: event, Tiers: tiers})
}
