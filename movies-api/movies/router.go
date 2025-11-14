package movies

import (
	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

func RegisterRoutes(r *mux.Router, db *gorm.DB) {
	h := &Handler{DB: db}

	r.HandleFunc("/movies", h.GetMovies).Methods("GET")
	r.HandleFunc("/movies/{id}", h.GetMovie).Methods("GET")
	r.HandleFunc("/movies", h.CreateMovie).Methods("POST")
	r.HandleFunc("/movies/{id}", h.UpdateMovie).Methods("PUT")
	r.HandleFunc("/movies/{id}", h.DeleteMovie).Methods("DELETE")
}
