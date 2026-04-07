package service

import (
	"cine-backend/internal/models"
	"cine-backend/internal/repository"
	"database/sql"
	"errors"
)

type TicketService struct {
	ticketRepo   *repository.TicketRepository
	showtimeRepo *repository.ShowtimeRepository
	db           *sql.DB
}

func NewTicketService(ticketRepo *repository.TicketRepository, showtimeRepo *repository.ShowtimeRepository, db *sql.DB) *TicketService {
	return &TicketService{
		ticketRepo:   ticketRepo,
		showtimeRepo: showtimeRepo,
		db:           db,
	}
}

// PurchaseTicket realiza la compra de un boleto con validación de disponibilidad y transacción ACID
func (s *TicketService) PurchaseTicket(showtimeID int, seatNumber, customerName string) (*models.Ticket, error) {
	// 1. Validar que la función existe
	showtime, err := s.showtimeRepo.GetByID(showtimeID)
	if err != nil {
		return nil, err
	}
	if showtime == nil {
		return nil, errors.New("función no encontrada")
	}

	// 2. Iniciar transacción
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	// Al final, si todo bien commit, si no rollback
	defer func() {
		if err != nil {
			tx.Rollback()
		}
	}()

	// 3. Verificar que el asiento no esté ocupado (dentro de la transacción)
	taken, err := s.ticketRepo.IsSeatTaken(tx, showtimeID, seatNumber)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, errors.New("el asiento ya está ocupado para esta función")
	}

	// 4. Crear el boleto
	ticket := &models.Ticket{
		ShowtimeID:   showtimeID,
		SeatNumber:   seatNumber,
		CustomerName: customerName,
	}
	err = s.ticketRepo.CreateTicket(tx, ticket)
	if err != nil {
		return nil, err
	}

	// 5. Commit de la transacción
	if err = tx.Commit(); err != nil {
		return nil, err
	}

	return ticket, nil
}
