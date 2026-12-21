package service

import (
	"time"

	"gorm.io/gorm"
)

type Service struct {
	DB  *gorm.DB
	Now func() time.Time
}

func New(db *gorm.DB) *Service {
	return &Service{
		DB:  db,
		Now: time.Now,
	}
}
