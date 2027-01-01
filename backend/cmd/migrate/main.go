package main

import (
	"log"
	"os"

	"github.com/pouyatavakoli/safe-step/backend/internal/config"
	"github.com/pouyatavakoli/safe-step/backend/internal/database"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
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

	if err := service.New(db).RecalculateMissing(); err != nil {
		log.Printf("recalculate scores: %v", err)
		os.Exit(1)
	}
}
