package models

import "time"

// Admin is a system administrator. PK is user_id; exactly one row may have is_owner=true.
type Admin struct {
	UserID        uint      `gorm:"primaryKey;autoIncrement:false"`
	IsOwner       bool      `gorm:"not null"`
	AppointedByID *uint     `gorm:"index"`
	AppointedAt   time.Time `gorm:"not null"`
	RemovedAt     *time.Time

	// Associations
	User        User  `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	AppointedBy *User `gorm:"foreignKey:AppointedByID;constraint:OnDelete:RESTRICT" json:"-"`
}

// Permission is a named permission granted to admins.
type Permission struct {
	ID        uint      `gorm:"primaryKey"`
	Key       string    `gorm:"size:40;not null;unique"`
	Desc      string    `gorm:"size:200"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// AdminGrant links an admin to a permission within a city scope.
type AdminGrant struct {
	ID           uint      `gorm:"primaryKey;autoIncrement:false"`
	AdminID      uint      `gorm:"not null"`
	PermissionID uint      `gorm:"not null"`
	CityID       *uint     `gorm:"index"`
	GrantedByID  uint      `gorm:"index"`
	GrantedAt    time.Time `gorm:"not null"`
	RevokedAt    *time.Time

	// Associations
	Admin      Admin      `gorm:"foreignKey:AdminID;constraint:OnDelete:RESTRICT" json:"-"`
	Permission Permission `gorm:"foreignKey:PermissionID;constraint:OnDelete:RESTRICT" json:"-"`
	City       *City      `gorm:"foreignKey:CityID;constraint:OnDelete:RESTRICT" json:"-"`
	GrantedBy  *User      `gorm:"foreignKey:GrantedByID;constraint:OnDelete:RESTRICT" json:"-"`
}

// AdminApplication is a user's application to become an admin.
type AdminApplication struct {
	ID           uint   `gorm:"primaryKey;autoIncrement:false"`
	UserID       uint   `gorm:"not null"`
	Message      string `gorm:"type:text;size:1000"`
	KarmaAtApply int    `gorm:"type:integer;not null"`
	Status       string `gorm:"type:text;not null;default:pending;check:status IN ('pending','approved','rejected')"`
	DecidedByID  uint   `gorm:"index"`
	DecidedAt    *time.Time
	CreatedAt    time.Time `gorm:"not null"`

	// Associations
	User      User  `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	DecidedBy *User `gorm:"foreignKey:DecidedByID;constraint:OnDelete:RESTRICT" json:"-"`
}
