package handlers

import (
	"cine-backend/internal/service"
	"encoding/json"
	"net/http"
)

type TicketHandler struct {
	service *service.TicketService
}

func NewTicketHandler(s *service.TicketService) *TicketHandler {
	return &TicketHandler{service: s}
}

// PurchaseTicket maneja POST /api/tickets
func (h *TicketHandler) PurchaseTicket(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ShowtimeID   int    `json:"showtime_id"`
		SeatNumber   string `json:"seat_number"`
		CustomerName string `json:"customer_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}

	// Validaciones básicas
	if req.ShowtimeID <= 0 || req.SeatNumber == "" || req.CustomerName == "" {
		http.Error(w, "Faltan campos requeridos", http.StatusBadRequest)
		return
	}

	ticket, err := h.service.PurchaseTicket(req.ShowtimeID, req.SeatNumber, req.CustomerName)
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict) // 409 Conflict para asiento ocupado
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(ticket)
}
