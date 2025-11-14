package movies

import (
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
	"gorm.io/gorm"
)

type Handler struct {
	DB *gorm.DB
}

// Get all movies
func (h *Handler) GetMovies(w http.ResponseWriter, r *http.Request) {
	var movies []Movie
	h.DB.Find(&movies)
	json.NewEncoder(w).Encode(movies)
}

// Get single movie by ID
func (h *Handler) GetMovie(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	var movie Movie

	if err := h.DB.First(&movie, params["id"]).Error; err != nil {
		http.Error(w, "Movie not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(movie)
}

// Create a new movie
func (h *Handler) CreateMovie(w http.ResponseWriter, r *http.Request) {
	var movie Movie
	if err := json.NewDecoder(r.Body).Decode(&movie); err != nil {
		http.Error(w, "Invalid input", http.StatusBadRequest)
		return
	}
	h.DB.Create(&movie)
	json.NewEncoder(w).Encode(movie)
}

// Update existing movie
func (h *Handler) UpdateMovie(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	var movie Movie

	if err := h.DB.First(&movie, params["id"]).Error; err != nil {
		http.Error(w, "Movie not found", http.StatusNotFound)
		return
	}

	var updated Movie
	json.NewDecoder(r.Body).Decode(&updated)

	movie.Title = updated.Title
	movie.Director = updated.Director
	movie.ReleaseYear = updated.ReleaseYear
	h.DB.Save(&movie)

	json.NewEncoder(w).Encode(movie)
}

// Delete movie
func (h *Handler) DeleteMovie(w http.ResponseWriter, r *http.Request) {
	params := mux.Vars(r)
	var movie Movie

	if err := h.DB.First(&movie, params["id"]).Error; err != nil {
		http.Error(w, "Movie not found", http.StatusNotFound)
		return
	}

	h.DB.Delete(&movie)
	w.WriteHeader(http.StatusNoContent)
}
