package handlers

import (
	"cine-backend/internal/models"
	"cine-backend/internal/service"
	"encoding/json"
	"net/http"
	"time"
)

type ShowtimeHandler struct {
	service *service.ShowtimeService
}

func NewShowtimeHandler(s *service.ShowtimeService) *ShowtimeHandler {
	return &ShowtimeHandler{service: s}
}

// CreateShowtime maneja POST /api/showtimes
func (h *ShowtimeHandler) CreateShowtime(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MovieID   int       `json:"movie_id"`
		StartTime time.Time `json:"start_time"`
		Room      string    `json:"room"`
		Price     float64   `json:"price"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	showtime := &models.Showtime{
		MovieID:   req.MovieID,
		StartTime: req.StartTime,
		Room:      req.Room,
		Price:     req.Price,
	}

	err := h.service.CreateShowtime(showtime)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(showtime)
}

// GetAllShowtimes maneja GET /api/showtimes
func (h *ShowtimeHandler) GetAllShowtimes(w http.ResponseWriter, r *http.Request) {
	showtimes, err := h.service.GetAllShowtimes()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(showtimes)
}
