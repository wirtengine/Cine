package repository

import (
	"cine-backend/internal/models"
	"database/sql"
)

type ShowtimeRepository struct {
	db *sql.DB
}

func NewShowtimeRepository(db *sql.DB) *ShowtimeRepository {
	return &ShowtimeRepository{db: db}
}

// Create inserta una nueva función en la base de datos
func (r *ShowtimeRepository) Create(showtime *models.Showtime) error {
	query := `
        INSERT INTO showtimes (movie_id, start_time, room, price)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `
	return r.db.QueryRow(query, showtime.MovieID, showtime.StartTime, showtime.Room, showtime.Price).Scan(&showtime.ID)
}

// GetAll retorna todas las funciones (opcional: podrías filtrar por película)
func (r *ShowtimeRepository) GetAll() ([]models.Showtime, error) {
	rows, err := r.db.Query("SELECT id, movie_id, start_time, room, price FROM showtimes ORDER BY start_time")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var showtimes []models.Showtime
	for rows.Next() {
		var s models.Showtime
		err := rows.Scan(&s.ID, &s.MovieID, &s.StartTime, &s.Room, &s.Price)
		if err != nil {
			return nil, err
		}
		showtimes = append(showtimes, s)
	}
	return showtimes, nil
}

// GetByID obtiene una función por su ID
func (r *ShowtimeRepository) GetByID(id int) (*models.Showtime, error) {
	var s models.Showtime
	query := "SELECT id, movie_id, start_time, room, price FROM showtimes WHERE id = $1"
	err := r.db.QueryRow(query, id).Scan(&s.ID, &s.MovieID, &s.StartTime, &s.Room, &s.Price)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}
