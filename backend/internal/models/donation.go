package models

import "time"

// Donation is a payment for a cat stay or a gift. A donation is never really
// deleted: the row stays for the accounts, which is why deleted_at is a plain
// pointer and not gorm.DeletedAt.
type Donation struct {
	ID           uint       `gorm:"primaryKey"`
	UserID       uint       `gorm:"not null;index"`
	Kind         string     `gorm:"type:text;not null;check:kind IN ('gift','cat','extend')"`
	Status       string     `gorm:"type:text;not null;default:pending;check:status IN ('pending','paid','cancelled','failed')"`
	Amount       int64      `gorm:"type:bigint;not null;check:amount > 0"`
	Days         *int       `gorm:"type:integer"`
	Anonymous    bool       `gorm:"not null;default:false"`
	CatID        *uint      `gorm:"index"`
	CreatedAt    time.Time  `gorm:"not null"`
	FinishedAt   *time.Time `gorm:"type:timestamptz"`
	DeletedAt    *time.Time `gorm:"type:timestamptz"`
	DeletedByID  *uint      `gorm:"index"`
	DeleteReason *string    `gorm:"size:300"`

	// Associations
	User      User  `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	Cat       *Cat  `gorm:"foreignKey:CatID;constraint:OnDelete:SET NULL" json:"-"`
	DeletedBy *User `gorm:"foreignKey:DeletedByID;constraint:OnDelete:RESTRICT" json:"-"`
}
