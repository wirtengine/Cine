package repository

import (
	"cine-backend/internal/models"
	"database/sql"
)

type TicketRepository struct {
	db *sql.DB
}

func NewTicketRepository(db *sql.DB) *TicketRepository {
	return &TicketRepository{db: db}
}

// IsSeatTaken verifica si un asiento ya está ocupado para una función específica
// Recibe un *sql.Tx opcional para usar dentro de una transacción
func (r *TicketRepository) IsSeatTaken(tx *sql.Tx, showtimeID int, seatNumber string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM tickets WHERE showtime_id = $1 AND seat_number = $2)"
	var err error
	if tx != nil {
		err = tx.QueryRow(query, showtimeID, seatNumber).Scan(&exists)
	} else {
		err = r.db.QueryRow(query, showtimeID, seatNumber).Scan(&exists)
	}
	return exists, err
}

// CreateTicket inserta un nuevo boleto dentro de una transacción
func (r *TicketRepository) CreateTicket(tx *sql.Tx, ticket *models.Ticket) error {
	query := `
        INSERT INTO tickets (showtime_id, seat_number, customer_name, purchased_at)
        VALUES ($1, $2, $3, NOW())
        RETURNING id
    `
	return tx.QueryRow(query, ticket.ShowtimeID, ticket.SeatNumber, ticket.CustomerName).Scan(&ticket.ID)
}
