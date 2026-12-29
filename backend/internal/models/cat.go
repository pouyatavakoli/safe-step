package models

import "time"

// Cat is a small drawing that lives on a neighbourhood map for the days
// somebody paid for. It is not a real animal with a photo.
type Cat struct {
	ID             uint       `gorm:"primaryKey"`
	OwnerID        uint       `gorm:"not null;index"`
	Breed          string     `gorm:"type:text;not null;check:breed IN ('lotus','lion','griffin','immortal','scribe','ibex','courier','gardener')"`
	Name           string     `gorm:"size:20;not null"`
	NeighborhoodID uint       `gorm:"not null;index"`
	Activity       string     `gorm:"type:text;not null;check:activity IN ('sleep','walk','groom','play','guard')"`
	Anonymous      bool       `gorm:"not null;default:false"`
	EndsAt         *time.Time `gorm:"type:timestamptz"`
	HiddenReason   *string    `gorm:"size:300"`
	Warned         bool       `gorm:"not null;default:false"`
	CreatedAt      time.Time  `gorm:"not null"`
	UpdatedAt      time.Time  `gorm:"not null"`

	// Associations
	Owner        User         `gorm:"foreignKey:OwnerID;constraint:OnDelete:RESTRICT" json:"-"`
	Neighborhood Neighborhood `gorm:"foreignKey:NeighborhoodID;constraint:OnDelete:RESTRICT" json:"-"`
}

// CatPrice is the weekly price for one cat breed, in toman.
type CatPrice struct {
	Breed       string `gorm:"type:text;not null;primaryKey;check:breed IN ('lotus','lion','griffin','immortal','scribe','ibex','courier','gardener')"`
	WeeklyPrice int64  `gorm:"type:bigint;not null;check:weekly_price BETWEEN 1000 AND 50000000"`
}

// CatEvent records an admin's change to a cat.
type CatEvent struct {
	ID        uint      `gorm:"primaryKey"`
	CatID     uint      `gorm:"not null;index"`
	What      string    `gorm:"type:text;not null;check:what IN ('changed','hidden','shown')"`
	ByID      uint      `gorm:"not null;index"`
	Text      string    `gorm:"size:300;not null"`
	CreatedAt time.Time `gorm:"not null"`

	// Associations
	Cat Cat  `gorm:"foreignKey:CatID;constraint:OnDelete:CASCADE" json:"-"`
	By  User `gorm:"foreignKey:ByID;constraint:OnDelete:RESTRICT" json:"-"`
}
