package models

import "time"

// Ban is a platform-wide ban on a user.
type Ban struct {
	ID         uint      `gorm:"primaryKey"`
	UserID     uint      `gorm:"not null"`
	IssuedByID uint      `gorm:"index;not null"`
	Reason     string    `gorm:"size:300;not null"`
	StartsAt   time.Time `gorm:"not null"`
	EndsAt     *time.Time
	LiftedAt   *time.Time
	// ScoresRefreshedAt is when the ratings of the person started to count
	// again after the ban ended by itself. It stays null for a lifted ban.
	ScoresRefreshedAt *time.Time

	// Associations
	User     User  `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	IssuedBy *User `gorm:"foreignKey:IssuedByID;constraint:OnDelete:RESTRICT" json:"-"`
}

// Report is what a user says is wrong with a content item, a person or a cat.
// constraints.sql makes sure that exactly one of ContentID, TargetUserID and CatID is set.
type Report struct {
	ID           uint `gorm:"primaryKey"`
	ReporterID   uint `gorm:"not null"`
	ContentID    *uint
	TargetUserID *uint  `gorm:"index"`
	CatID        *uint  `gorm:"index"`
	Reason       string `gorm:"size:100;not null"`
	Details      string `gorm:"size:500;not null"`
	Status       string `gorm:"type:text;not null;default:open;check:status IN ('open','upheld','dismissed')"`
	ResolvedByID *uint  `gorm:"index"`
	ResolvedAt   *time.Time
	CreatedAt    time.Time `gorm:"not null"`

	// Associations
	Reporter   User     `gorm:"foreignKey:ReporterID;constraint:OnDelete:RESTRICT" json:"-"`
	Content    *Content `gorm:"foreignKey:ContentID;constraint:OnDelete:CASCADE" json:"-"`
	TargetUser *User    `gorm:"foreignKey:TargetUserID;constraint:OnDelete:RESTRICT" json:"-"`
	Cat        *Cat     `gorm:"foreignKey:CatID;constraint:OnDelete:CASCADE" json:"-"`
	ResolvedBy *User    `gorm:"foreignKey:ResolvedByID;constraint:OnDelete:RESTRICT" json:"-"`
}

// ModerationAction records a moderator's action.
type ModerationAction struct {
	ID           uint   `gorm:"primaryKey"`
	ActorID      uint   `gorm:"not null"`
	Action       string `gorm:"size:30;not null"`
	ContentID    *uint  `gorm:"index"`
	TargetUserID *uint  `gorm:"index"`
	CityID       *uint  `gorm:"index"`
	// NeighborhoodID is set for a single neighborhood's log entry, so the
	// activity feed can name its place; it is nil for batch and city logs.
	NeighborhoodID *uint     `gorm:"index"`
	Reason         string    `gorm:"size:300;not null"`
	CreatedAt      time.Time `gorm:"not null"`

	// Associations
	Actor      User     `gorm:"foreignKey:ActorID;constraint:OnDelete:RESTRICT" json:"-"`
	Content    *Content `gorm:"foreignKey:ContentID;constraint:OnDelete:RESTRICT" json:"-"`
	TargetUser *User    `gorm:"foreignKey:TargetUserID;constraint:OnDelete:RESTRICT" json:"-"`
}

// ScoringSetting holds global scoring configuration.
type ScoringSetting struct {
	Key         string    `gorm:"size:50;not null;primaryKey"`
	Value       float64   `gorm:"type:double precision;not null"`
	Description string    `gorm:"size:200;not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}
