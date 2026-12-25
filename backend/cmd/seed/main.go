package main

import (
	"log"
	"os"
	"strings"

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

	if strings.TrimSpace(cfg.AdminEmail) == "" {
		log.Printf("config: ADMIN_EMAIL is required")
		os.Exit(1)
	}
	if cfg.AdminPassword == "" {
		log.Printf("config: ADMIN_PASSWORD is required")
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

	owner, err := service.New(db).Seed(cfg.AdminEmail, cfg.AdminPassword)
	if err != nil {
		log.Printf("seed: %v", err)
		os.Exit(1)
	}

	log.Printf("seed: owner %s and initial data ready", owner.Email)
}
