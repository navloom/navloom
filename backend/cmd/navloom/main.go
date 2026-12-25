package main

import (
	"log"
	"net/http"
	"time"

	"github.com/navloom/navloom/backend/internal/api"
	"github.com/navloom/navloom/backend/internal/model"
)

func main() {
	provider, info, err := model.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{
		Addr:              "127.0.0.1:8080",
		Handler:           api.LocalOnly(api.NewHandler(provider, info)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      100 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	log.Printf("Navloom API listening on http://%s (%s mode)", server.Addr, info.Mode)
	log.Fatal(server.ListenAndServe())
}
