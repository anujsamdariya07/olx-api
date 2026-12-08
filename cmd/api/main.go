package main

import (
	"log"
	"net/http"
	"time"

	"github.com/anujsamdariya07/olx-api/internal/config"
	"github.com/anujsamdariya07/olx-api/internal/handlers"
)

func main() {
	cfg := config.MustLoad()

	mux := http.NewServeMux()

	mux.HandleFunc("GET /healthz", handlers.Health)

	server := http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      mux,
		ReadTimeout:  time.Second * 10,
		WriteTimeout: time.Second * 10,
		IdleTimeout:  time.Second * 60,
	}

	log.Println("Server listening port " + cfg.Port)

	if err := server.ListenAndServe(); err != nil {
		log.Fatalf("Server failed %v", err)
	}
}
