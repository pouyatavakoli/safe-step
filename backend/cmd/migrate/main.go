package main

import (
	"log"
	"os"

	"github.com/pouyatavakoli/safe-step/backend/internal/config"
	"github.com/pouyatavakoli/safe-step/backend/internal/database"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Printf("config: %v", err)
		os.Exit(1)
	}

	db, err := database.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Printf("connect: %v", err)
		os.Exit(1)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Printf("db: %v", err)
		os.Exit(1)
	}
	defer sqlDB.Close()

	if err := database.Migrate(db); err != nil {
		log.Printf("migrate: %v", err)
		os.Exit(1)
	}
}
