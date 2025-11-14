package main

import (
	"fmt"
	"log"
	"net/http"

	"movie-api/movies"

	"github.com/gorilla/mux"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func main() {
	// Initialize DB
	db, err := gorm.Open(sqlite.Open("movies.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database")
	}

	// Auto migrate schema
	db.AutoMigrate(&movies.Movie{})

	// Setup router
	r := mux.NewRouter()
	movies.RegisterRoutes(r, db)

	fmt.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
