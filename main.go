package main

import (
	"log"
	"net/http"
)

func main() {
	store := NewStore()
	store.SeedData() // Preload with test cards

	handler := NewAPIHandler(store)

	log.Println("Starting server on :8080...")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
