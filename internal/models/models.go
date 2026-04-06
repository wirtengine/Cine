package models

import "time"

type Movie struct {
	ID        int    `json:"id"`
	Title     string `json:"title"`
	Duration  int    `json:"duration"` // minutos
	Genre     string `json:"genre"`
	PosterURL string `json:"poster_url"`
}

type Showtime struct {
	ID        int       `json:"id"`
	MovieID   int       `json:"movie_id"`
	StartTime time.Time `json:"start_time"`
	Room      string    `json:"room"`
	Price     float64   `json:"price"`
}

type Ticket struct {
	ID           int       `json:"id"`
	ShowtimeID   int       `json:"showtime_id"`
	SeatNumber   string    `json:"seat_number"`
	CustomerName string    `json:"customer_name"`
	PurchasedAt  time.Time `json:"purchased_at"`
}
