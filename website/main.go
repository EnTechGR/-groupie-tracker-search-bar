package main

import (
	"groupie-tracker/handlers"
	"log"
	"net/http"
	"os"
)

func main() {
	os.Setenv("myData", "https://groupietrackers.herokuapp.com/api/artists")

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/artist/", handlers.HandleArtist)
	http.HandleFunc("/search", handlers.SearchHandler)
	http.HandleFunc("/suggest", handlers.SuggestHandler)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
