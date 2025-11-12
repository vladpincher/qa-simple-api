package main

import (
	"log"
	"net/http"

	"qa_simple_api/internal/config"
	"qa_simple_api/internal/db"
	"qa_simple_api/internal/server"
)

func main() {
	// Config
	cfg := config.LoadConfig()

	// Database
	database, err := db.Init(cfg.Database.DSN)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	// Server
	srv := server.NewServer(database)

	log.Printf("Server started on :%s\n", cfg.Server.Port)
	if err := http.ListenAndServe(":"+cfg.Server.Port, srv.Router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
