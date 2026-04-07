package repository

import (
	"cine-backend/internal/models"
	"database/sql"
)

type MovieRepository struct {
	db *sql.DB
}

func NewMovieRepository(db *sql.DB) *MovieRepository {
	return &MovieRepository{db: db}
}

// GetAll retorna todas las películas
func (r *MovieRepository) GetAll() ([]models.Movie, error) {
	rows, err := r.db.Query("SELECT id, title, duration, genre, poster_url FROM movies")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var movies []models.Movie
	for rows.Next() {
		var m models.Movie
		err := rows.Scan(&m.ID, &m.Title, &m.Duration, &m.Genre, &m.PosterURL)
		if err != nil {
			return nil, err
		}
		movies = append(movies, m)
	}
	return movies, nil
}

// ExistsByID retorna true si la película con el id dado existe
func (r *MovieRepository) ExistsByID(id int) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM movies WHERE id = $1)"
	err := r.db.QueryRow(query, id).Scan(&exists)
	return exists, err
}

// GetByID obtiene una película por su ID (opcional, lo puedes agregar si lo necesitas)
func (r *MovieRepository) GetByID(id int) (*models.Movie, error) {
	var m models.Movie
	query := "SELECT id, title, duration, genre, poster_url FROM movies WHERE id = $1"
	err := r.db.QueryRow(query, id).Scan(&m.ID, &m.Title, &m.Duration, &m.Genre, &m.PosterURL)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// Create inserta una nueva película (opcional, para pruebas)
func (r *MovieRepository) Create(m *models.Movie) error {
	query := `INSERT INTO movies (title, duration, genre, poster_url) VALUES ($1, $2, $3, $4) RETURNING id`
	return r.db.QueryRow(query, m.Title, m.Duration, m.Genre, m.PosterURL).Scan(&m.ID)
}
