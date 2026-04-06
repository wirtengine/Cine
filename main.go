package main

import (
	"database/sql"
	"log"
	"net/http"

	"cine-backend/internal/config"
	"cine-backend/internal/handlers"
	"cine-backend/internal/repository"
	"cine-backend/internal/service"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

func main() {
	// 1. Cargar configuración
	cfg := config.LoadConfig()

	// 2. Conectar a PostgreSQL
	db, err := sql.Open("postgres", cfg.GetDBConnString())
	if err != nil {
		log.Fatal("Error conectando a DB:", err)
	}
	defer db.Close()

	if err = db.Ping(); err != nil {
		log.Fatal("No se pudo hacer ping a la DB:", err)
	}
	log.Println("Conectado a PostgreSQL")

	// 3. Inicializar capas
	movieRepo := repository.NewMovieRepository(db)
	movieService := service.NewMovieService(movieRepo)
	movieHandler := handlers.NewMovieHandler(movieService)

	// 4. Router y endpoints
	r := mux.NewRouter()
	r.HandleFunc("/api/movies", movieHandler.GetMovies).Methods("GET")
	// Agrega más endpoints: POST /api/tickets, GET /api/showtimes, etc.

	// 5. Habilitar CORS para el frontend (opcional pero útil)
	r.Use(corsMiddleware)

	// 6. Iniciar servidor
	log.Printf("Servidor escuchando en :%s", cfg.APIPort)
	log.Fatal(http.ListenAndServe(":"+cfg.APIPort, r))
}

// Middleware simple CORS
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}
		next.ServeHTTP(w, r)
	})
}
