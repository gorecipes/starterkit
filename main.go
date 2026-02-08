package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	// Hello world handler using Go 1.22 method-based routing
	mux.HandleFunc("GET /hello", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})

	// Root handler
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Welcome! Try visiting /hello"))
	})

	log.Println("Server starting on :8880")
	log.Fatal(http.ListenAndServe(":8880", mux))
}
