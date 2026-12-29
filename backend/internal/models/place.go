package models

import (
	"encoding/json"
	"time"
)

// City is a city where SafeStep operates.
type City struct {
	ID        uint      `gorm:"primaryKey"`
	Name      string    `gorm:"size:100;not null;unique"`
	Slug      string    `gorm:"size:100;not null;unique"`
	Status    string    `gorm:"type:text;not null;default:locked;check:status IN ('open','locked')"`
	CenterLat *float64  `gorm:"type:double precision"`
	CenterLng *float64  `gorm:"type:double precision"`
	CreatedAt time.Time `gorm:"not null"`
}

// Neighborhood is a named area inside a city.
type Neighborhood struct {
	ID          uint            `gorm:"primaryKey"`
	CityID      uint            `gorm:"not null;uniqueIndex:idx_neighborhoods_city_name,priority:1;uniqueIndex:idx_neighborhoods_city_slug,priority:1"`
	Name        string          `gorm:"size:100;not null;uniqueIndex:idx_neighborhoods_city_name,priority:2"`
	Slug        string          `gorm:"size:100;not null;uniqueIndex:idx_neighborhoods_city_slug,priority:2"`
	Status      string          `gorm:"type:text;not null;default:open;check:status IN ('open','locked')"`
	Description string          `gorm:"type:text;not null"`
	Boundary    json.RawMessage `gorm:"type:jsonb"`
	CreatedAt   time.Time       `gorm:"not null"`
	UpdatedAt   time.Time       `gorm:"not null"`
	City        City            `gorm:"foreignKey:CityID;constraint:OnDelete:RESTRICT" json:"-"`
}

// NeighborhoodScore holds the cached scores for one neighborhood.
type NeighborhoodScore struct {
	NeighborhoodID uint         `gorm:"primaryKey;autoIncrement:false"`
	Overall        *float64     `gorm:"type:double precision"`
	Day            *float64     `gorm:"type:double precision"`
	Night          *float64     `gorm:"type:double precision"`
	TheftSafety    *float64     `gorm:"type:double precision"`
	SoloComfort    *float64     `gorm:"type:double precision"`
	Confidence     float64      `gorm:"type:double precision;not null"`
	RatingCount    int          `gorm:"type:integer;not null"`
	ComputedAt     time.Time    `gorm:"not null"`
	Neighborhood   Neighborhood `gorm:"foreignKey:NeighborhoodID;constraint:OnDelete:CASCADE" json:"-"`
}
