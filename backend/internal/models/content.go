package models

import "time"

const (
	ContentKindReview  = "review"
	ContentKindComment = "comment"
)

const (
	ContentStatusVisible = "visible"
	ContentStatusRemoved = "removed"
	ContentStatusDeleted = "deleted"
)

// Content is a review of a neighborhood, or a comment under one. What a review
// rates is in ReviewAspect and its pictures are in Image.
type Content struct {
	ID             uint   `gorm:"primaryKey;uniqueIndex:idx_contents_id_neighborhood_id,priority:1"`
	Kind           string `gorm:"type:text;not null;check:kind IN ('review','comment')"`
	AuthorID       uint   `gorm:"not null"`
	NeighborhoodID uint   `gorm:"not null;uniqueIndex:idx_contents_id_neighborhood_id,priority:2"`
	ParentID       *uint  `gorm:"type:bigint;check:(kind = 'comment') = (parent_id IS NOT NULL)"`
	RootID         *uint  `gorm:"type:bigint;check:(parent_id IS NOT NULL) = (root_id IS NOT NULL)"`
	Depth          int    `gorm:"type:integer;not null"`
	Title          string `gorm:"size:200;not null"`
	Body           string `gorm:"type:text;not null"`
	// IsAnonymous hides the author from everybody else. It is set only on reviews
	// made from the ratings of before, which were never public.
	IsAnonymous  bool         `gorm:"not null;default:false"`
	Status       string       `gorm:"type:text;not null;default:visible;check:status IN ('visible','removed','deleted')"`
	Upvotes      int          `gorm:"type:integer;not null"`
	Downvotes    int          `gorm:"type:integer;not null"`
	Score        int          `gorm:"type:integer;not null"`
	EditedAt     *time.Time   `gorm:"type:timestamptz"`
	CreatedAt    time.Time    `gorm:"not null"`
	UpdatedAt    time.Time    `gorm:"not null"`
	User         User         `gorm:"foreignKey:AuthorID;constraint:OnDelete:RESTRICT" json:"-"`
	Neighborhood Neighborhood `gorm:"foreignKey:NeighborhoodID;constraint:OnDelete:RESTRICT" json:"-"`
	Parent       *Content     `gorm:"foreignKey:ParentID;constraint:OnDelete:RESTRICT" json:"-"`
	Root         *Content     `gorm:"foreignKey:RootID;constraint:OnDelete:RESTRICT" json:"-"`
}

// ContentVote is one user's vote on one content item.
type ContentVote struct {
	UserID    uint      `gorm:"primaryKey;autoIncrement:false"`
	ContentID uint      `gorm:"primaryKey;autoIncrement:false"`
	Value     int       `gorm:"type:smallint;not null;check:value IN (-1,1)"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
	User      User      `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	Content   Content   `gorm:"foreignKey:ContentID;constraint:OnDelete:CASCADE" json:"-"`
}
