package bookings

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Sanchayns6458/ticket-booking-api/internal/modules/payments"
	"github.com/Sanchayns6458/ticket-booking-api/internal/response"
	"github.com/google/uuid"
)

// maxBodyBytes caps the size of a booking request body.
const maxBodyBytes = 1 << 20

type Handler struct {
	service *Service
	logger  *slog.Logger
}

func newHandler(service *Service, logger *slog.Logger) *Handler {
	return &Handler{service: service, logger: logger}
}

// CreateBooking handles POST /bookings.
func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	key := r.Header.Get("Idempotency-Key")
	h.logger.DebugContext(ctx, LogCreateBookingRequest, "method", r.Method, "path", r.URL.Path, "idempotency_key", key)

	parsedKey, err := uuid.Parse(key)
	if err != nil {
		response.Error(w, http.StatusBadRequest, MsgInvalidIdempotencyKey)
		return
	}
	key = parsedKey.String()

	var req CreateBookingRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, MsgInvalidBody)
		return
	}

	if err := validateCreateRequest(&req); err != nil {
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
		return
	}

	booking, created, err := h.service.Create(ctx, key, req)
	if err != nil {
		h.writeCreateError(w, r, key, err)
		return
	}

	if !created {
		// A retry of a booking that failed or expired must not look like a
		// success: those tickets were never paid for and are back on sale.
		if booking.Status == StatusFailed || booking.Status == StatusExpired {
			response.Error(w, http.StatusConflict, MsgBookingNotCompleted)
			return
		}
		response.Success(w, http.StatusOK, MsgBookingAlreadyExists, booking)
		return
	}
	response.Success(w, http.StatusCreated, MsgBookingConfirmed, booking)
}

// writeCreateError turns a booking error into the matching HTTP response.
func (h *Handler) writeCreateError(w http.ResponseWriter, r *http.Request, key string, err error) {
	switch {
	case errors.Is(err, ErrTierNotFound), errors.Is(err, ErrMixedEvents):
		response.Error(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrNotEnoughTickets), errors.Is(err, ErrHoldExpired):
		response.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, payments.ErrDeclined):
		response.Error(w, http.StatusPaymentRequired, err.Error())
	case errors.Is(err, payments.ErrProviderUnavailable):
		response.Error(w, http.StatusBadGateway, err.Error())
	default:
		h.logger.ErrorContext(r.Context(), LogCreateBookingFailed,
			"method", r.Method,
			"path", r.URL.Path,
			"idempotency_key", key,
			"error", err,
		)
		response.Error(w, http.StatusInternalServerError, response.MsgInternalServerError)
	}
}

// FindBooking handles GET /bookings/{id}.
func (h *Handler) FindBooking(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	h.logger.DebugContext(ctx, LogFindBookingRequest, "method", r.Method, "path", r.URL.Path, "booking_id", id)

	// The id column is a UUID, so anything else can't match a booking.
	parsedID, err := uuid.Parse(id)
	if err != nil {
		response.Error(w, http.StatusNotFound, MsgBookingNotFound)
		return
	}
	id = parsedID.String()

	booking, err := h.service.repo.GetByID(ctx, id)
	if errors.Is(err, ErrBookingNotFound) {
		response.Error(w, http.StatusNotFound, MsgBookingNotFound)
		return
	}
	if err != nil {
		h.logger.ErrorContext(ctx, LogFindBookingFailed,
			"method", r.Method,
			"path", r.URL.Path,
			"booking_id", id,
			"error", err,
		)
		response.Error(w, http.StatusInternalServerError, response.MsgInternalServerError)
		return
	}

	response.Success(w, http.StatusOK, MsgBookingFetched, booking)
}
