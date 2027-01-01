package models

import "time"

// Aspect is one thing a review can rate, such as night safety or phone safety.
type Aspect struct {
	ID        uint   `gorm:"primaryKey"`
	Key       string `gorm:"size:40;not null;unique"`
	Label     string `gorm:"size:60;not null"`
	IsActive  bool   `gorm:"not null"`
	SortOrder int    `gorm:"type:integer;not null"`
}

// ReviewAspect is how many stars a review gives one aspect. 5 is always best.
type ReviewAspect struct {
	ContentID uint    `gorm:"primaryKey;autoIncrement:false"`
	AspectID  uint    `gorm:"primaryKey;autoIncrement:false;index"`
	Stars     int     `gorm:"type:smallint;not null;check:stars BETWEEN 1 AND 5"`
	Content   Content `gorm:"foreignKey:ContentID;constraint:OnDelete:CASCADE" json:"-"`
	Aspect    Aspect  `gorm:"foreignKey:AspectID;constraint:OnDelete:RESTRICT" json:"-"`
}

// Image is a picture for a review. It waits without a review until the review is
// published. Data holds an uploaded picture. URL is set instead for the links to
// other sites that photo posts had before.
type Image struct {
	ID         uint      `gorm:"primaryKey"`
	UploaderID uint      `gorm:"not null;index"`
	ContentID  *uint     `gorm:"index"`
	Position   int       `gorm:"type:integer;not null"`
	Data       []byte    `gorm:"type:bytea"`
	URL        string    `gorm:"size:500;not null;check:chk_images_one_source,(data IS NOT NULL) <> (url <> '')"`
	CreatedAt  time.Time `gorm:"not null;index"`
	Uploader   User      `gorm:"foreignKey:UploaderID;constraint:OnDelete:RESTRICT" json:"-"`
	Content    *Content  `gorm:"foreignKey:ContentID;constraint:OnDelete:CASCADE" json:"-"`
}

// DefaultAspects returns the aspects that a new site starts with, in their order.
func DefaultAspects() []Aspect {
	aspects := []Aspect{
		{Key: "day", Label: "Daytime safety"},
		{Key: "night", Label: "Night safety"},
		{Key: "phone", Label: "Phone safety"},
		{Key: "theft", Label: "Safe from theft"},
		{Key: "solo", Label: "Comfortable alone"},
		{Key: "harassment", Label: "Free from harassment"},
		{Key: "lighting", Label: "Street lighting"},
		{Key: "traffic", Label: "Traffic safety"},
	}
	for i := range aspects {
		aspects[i].IsActive = true
		aspects[i].SortOrder = i + 1
	}
	return aspects
}
