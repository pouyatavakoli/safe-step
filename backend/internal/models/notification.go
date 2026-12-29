package models

import "time"

type Notification struct {
	ID             uint `gorm:"primaryKey;index:idx_notifications_user_created,priority:3,sort:desc"`
	UserID         uint `gorm:"not null;index:idx_notifications_user_created,priority:1;index:idx_notifications_user_unread,where:is_read = false"`
	ActorID        *uint
	Kind           string `gorm:"type:text;not null;check:kind IN ('reply','post_removed','report_upheld','report_dismissed','donation_deleted','cat_changed','cat_hidden','cat_leaving','application_approved','application_rejected')"`
	IsRead         bool   `gorm:"column:is_read;not null;default:false"`
	ContentID      *uint
	NeighborhoodID *uint
	Text           string    `gorm:"size:300;not null"`
	CreatedAt      time.Time `gorm:"not null;index:idx_notifications_user_created,priority:2,sort:desc"`

	User         User          `gorm:"foreignKey:UserID;constraint:OnDelete:CASCADE" json:"-"`
	Actor        *User         `gorm:"foreignKey:ActorID;constraint:OnDelete:SET NULL" json:"-"`
	Content      *Content      `gorm:"foreignKey:ContentID;constraint:OnDelete:SET NULL" json:"-"`
	Neighborhood *Neighborhood `gorm:"foreignKey:NeighborhoodID;constraint:OnDelete:SET NULL" json:"-"`
}
