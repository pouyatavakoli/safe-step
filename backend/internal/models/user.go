package models

import (
	"time"

	"gorm.io/gorm"
)

// User is an account registered on SafeStep.
type User struct {
	ID            uint   `gorm:"primaryKey"`
	Email         string `gorm:"size:254;not null;unique"`
	PasswordHash  string `gorm:"type:text;not null" json:"-"`
	DisplayName   string `gorm:"size:60;not null"`
	Bio           string `gorm:"size:500;not null"`
	AvatarURL     string `gorm:"size:500;not null"`
	IsVerified    bool   `gorm:"not null"`
	IsAdmin       bool   `gorm:"not null;default:false"`
	IsOwner       *bool
	AppointedByID *uint `gorm:"index"`
	AppointedAt   *time.Time
	RemovedAt     *time.Time
	PostKarma     int       `gorm:"type:integer;not null"`
	CommentKarma  int       `gorm:"type:integer;not null"`
	TrustScore    float64   `gorm:"type:double precision;not null;default:1"`
	CreatedAt     time.Time `gorm:"not null"`
	UpdatedAt     time.Time `gorm:"not null"`
	// DeletedAt is set when the person deleted their account. GORM then leaves
	// the row out of every query on this model. The row stays without personal
	// data, because posts, votes and the moderation log still point at it.
	DeletedAt gorm.DeletedAt `gorm:"index"`

	// Associations
	AppointedBy *User `gorm:"foreignKey:AppointedByID;constraint:OnDelete:RESTRICT" json:"-"`
}

// UserCity links a user to a city with a relationship classification.
type UserCity struct {
	UserID       uint   `gorm:"primaryKey;autoIncrement:false"`
	CityID       uint   `gorm:"primaryKey;autoIncrement:false"`
	Relationship string `gorm:"type:text;not null;check:relationship IN ('resident','frequent_visitor','tourist')"`
	User         User   `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	City         City   `gorm:"foreignKey:CityID;constraint:OnDelete:CASCADE" json:"-"`
}

// UserToken is a single-use token for password reset or email verification.
type UserToken struct {
	ID        uint      `gorm:"primaryKey"`
	UserID    uint      `gorm:"not null"`
	TokenHash string    `gorm:"size:64;not null;unique" json:"-"`
	Purpose   string    `gorm:"type:text;not null;check:purpose IN ('password_reset','email_verify')"`
	ExpiresAt time.Time `gorm:"not null"`
	UsedAt    *time.Time
	CreatedAt time.Time `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
}
