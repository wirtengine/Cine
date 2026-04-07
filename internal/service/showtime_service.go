package service

import (
	"cine-backend/internal/models"
	"cine-backend/internal/repository"
	"errors"
	"time"
)

type ShowtimeService struct {
	showtimeRepo *repository.ShowtimeRepository
	movieRepo    *repository.MovieRepository
}

func NewShowtimeService(showtimeRepo *repository.ShowtimeRepository, movieRepo *repository.MovieRepository) *ShowtimeService {
	return &ShowtimeService{
		showtimeRepo: showtimeRepo,
		movieRepo:    movieRepo,
	}
}

// CreateShowtime valida que la película exista y que la hora sea futura, luego crea la función
func (s *ShowtimeService) CreateShowtime(showtime *models.Showtime) error {
	// Validar que la película exista
	exists, err := s.movieRepo.ExistsByID(showtime.MovieID)
	if err != nil {
		return err
	}
	if !exists {
		return errors.New("la película especificada no existe")
	}

	// Validar que la función sea en el futuro (opcional pero recomendado)
	if showtime.StartTime.Before(time.Now()) {
		return errors.New("la función no puede ser en el pasado")
	}

	// Validar precio positivo
	if showtime.Price <= 0 {
		return errors.New("el precio debe ser mayor a cero")
	}

	// Validar sala no vacía
	if showtime.Room == "" {
		return errors.New("la sala es requerida")
	}

	return s.showtimeRepo.Create(showtime)
}

// GetAllShowtimes obtiene todas las funciones
func (s *ShowtimeService) GetAllShowtimes() ([]models.Showtime, error) {
	return s.showtimeRepo.GetAll()
}
