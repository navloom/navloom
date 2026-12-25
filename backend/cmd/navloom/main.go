package main

import (
	"log"
	"net/http"
	"time"

	"github.com/navloom/navloom/backend/internal/api"
)

func main() {
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           api.NewHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("Navloom API listening on http://%s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
