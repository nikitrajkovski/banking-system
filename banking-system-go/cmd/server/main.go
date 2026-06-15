package main

import (
	"log"

	"banking-system-go/internal/config"
	"banking-system-go/internal/database"
	api "banking-system-go/internal/http"
)

func main() {
	cfg := config.Load()

	db, err := database.Connect(cfg.DatabaseDSN, cfg.AutoMigrate)
	if err != nil {
		log.Fatalf("connect database: %v", err)
	}

	server := api.NewServer(cfg, db)
	if err := server.Run(); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
