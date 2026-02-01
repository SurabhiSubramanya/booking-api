package main

import (
	"log"
	"net/http"

	"github.com/SurabhiSubramanya/booking-api/internal/httpapi"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/health", httpapi.HealthHandler)

	log.Println("starting booking API server on :8080, modularized handler")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}
