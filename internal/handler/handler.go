package handler
import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/AushIyaz/booking-lapangan/internal/domain"
	"github.com/AushIyaz/booking-lapangan/internal/service"
)

type Handler struct {
	service *service.Service
}

func New(service *service.Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) ListCourts(w http.ResponseWriter, r *http.Request) {
	courts, err := h.service.ListCourts(r.Context())
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	if courts == nil {
		courts = make([]domain.Court, 0) // pastikan JSON [] bukan null
	}
	writeJSON(w, http.StatusOK, courts)
}

func (h *Handler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateBookingRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields() // field JSON yang tidak dikenal ditolak
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body: "+err.Error())
		return
	}

	booking, err := h.service.CreateBooking(r.Context(), req)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, booking)
}

func (h *Handler) GetBookingByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid booking id")
		return
	}

	booking, err := h.service.GetBookingByID(r.Context(), id)
	if err != nil {
		h.writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, booking)
}

func (h *Handler) writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidInput):
		writeError(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, domain.ErrCourtNotFound):
		writeError(w, http.StatusNotFound, domain.ErrCourtNotFound.Error())
	case errors.Is(err, domain.ErrBookingNotFound):
		writeError(w, http.StatusNotFound, domain.ErrBookingNotFound.Error())
	case errors.Is(err, domain.ErrSlotAlreadyBooked):
		writeError(w, http.StatusConflict, domain.ErrSlotAlreadyBooked.Error())
	default:
		log.Printf("internal error: %v", err)
		writeError(w, http.StatusInternalServerError, "internal server error")
	}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to write JSON response: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}