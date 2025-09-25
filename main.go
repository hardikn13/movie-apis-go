package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand/v2"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Movie struct {
	ID       string    `json:"id"`
	Isbn     string    `json:"isbn"`
	Title    string    `json:"title"`
	Director *Director `json:"director"`
}

type Director struct {
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
}

func getMovies(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(movie)
}

func getMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	for _, items := range movie {
		if items.ID == params["id"] {
			json.NewEncoder(w).Encode(items)
			break
		}
	}
}

func createMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var body Movie
	_ = json.NewDecoder(r.Body).Decode(&body)
	body.ID = strconv.Itoa(rand.IntN(10))
	movie = append(movie, body)
	json.NewEncoder(w).Encode(body)
}

func updateMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	for index, items := range movie {
		if items.ID == params["id"] {
			movie = append(movie[:index], movie[index+1:]...)
			var body Movie
			_ = json.NewDecoder(r.Body).Decode(&body)
			body.ID = params["id"]
			movie = append(movie, body)
			json.NewEncoder(w).Encode(body)
			break
		}
	}
}

func deleteMovie(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	for index, items := range movie {
		if items.ID == params["id"] {
			movie = append(movie[:index], movie[index+1:]...)
			break
		}
	}
}

var movie []Movie

func main() {
	r := mux.NewRouter()

	movie = append(movie, Movie{ID: "1", Isbn: "CT1", Title: "Avengers", Director: &Director{FirstName: "Donald", LastName: "Matthew"}})
	movie = append(movie, Movie{ID: "2", Isbn: "CT2", Title: "Pacific Rim", Director: &Director{FirstName: "Shaun", LastName: "Paul"}})
	r.HandleFunc("/movies", getMovies).Methods("GET")
	r.HandleFunc("/movie/{id}", getMovie).Methods("GET")
	r.HandleFunc("/movies", createMovie).Methods("POST")
	r.HandleFunc("/movie/{id}", updateMovie).Methods("PUT")
	r.HandleFunc("/movie/{id}", deleteMovie).Methods("DELETE")

	fmt.Printf("Starting server at port 8080...")
	log.Fatal(http.ListenAndServe(":8080", r))
}
