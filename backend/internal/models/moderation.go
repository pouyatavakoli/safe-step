package models

import "time"

// Ban is a platform-wide ban on a user.
type Ban struct {
	ID         uint      `gorm:"primaryKey;autoIncrement:false"`
	UserID     uint      `gorm:"not null"`
	IssuedByID uint      `gorm:"index;not null"`
	Reason     string    `gorm:"type:text;size:300"`
	StartsAt   time.Time `gorm:"not null"`
	EndsAt     *time.Time
	LiftedAt   *time.Time

	// Associations
	User     User  `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	IssuedBy *User `gorm:"foreignKey:IssuedByID;constraint:OnDelete:RESTRICT" json:"-"`
}

// Report is a user-reported content issue.
type Report struct {
	ID           uint   `gorm:"primaryKey;autoIncrement:false"`
	ReporterID   uint   `gorm:"not null"`
	ContentID    uint   `gorm:"not null;constraint:OnDelete:CASCADE"`
	Reason       string `gorm:"type:text;size:100"`
	Details      string `gorm:"type:text;size:500"`
	Status       string `gorm:"type:text;not null;default:open;check:status IN ('open','upheld','dismissed')"`
	ResolvedByID uint   `gorm:"index"`
	ResolvedAt   *time.Time
	CreatedAt    time.Time `gorm:"not null"`

	// Associations
	Reporter   User    `gorm:"foreignKey:ReporterID;constraint:OnDelete:RESTRICT" json:"-"`
	Content    Content `gorm:"foreignKey:ContentID;constraint:OnDelete:CASCADE" json:"-"`
	ResolvedBy *User   `gorm:"foreignKey:ResolvedByID;constraint:OnDelete:RESTRICT" json:"-"`
}

// ModerationAction records a moderator's action.
type ModerationAction struct {
	ID           uint      `gorm:"primaryKey;autoIncrement:false"`
	ActorID      uint      `gorm:"not null"`
	Action       string    `gorm:"type:text;size:30;not null"`
	ContentID    *uint     `gorm:"index"`
	TargetUserID *uint     `gorm:"index"`
	Reason       string    `gorm:"type:text;size:300"`
	CreatedAt    time.Time `gorm:"not null"`

	// Associations
	Actor      User     `gorm:"foreignKey:ActorID;constraint:OnDelete:RESTRICT" json:"-"`
	Content    *Content `gorm:"foreignKey:ContentID;constraint:OnDelete:RESTRICT" json:"-"`
	TargetUser *User    `gorm:"foreignKey:TargetUserID;constraint:OnDelete:RESTRICT" json:"-"`
}

// ScoringSetting holds global scoring configuration.
type ScoringSetting struct {
	Key       string    `gorm:"type:text;size:50;not null;primaryKey"`
	Value     float64   `gorm:"type:double precision;not null"`
	Desc      string    `gorm:"type:text;size:200"`
	UpdatedAt time.Time `gorm:"not null"`
}
