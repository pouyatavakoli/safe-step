package models

import "time"

const (
	ContentKindPost    = "post"
	ContentKindReview  = "review"
	ContentKindTip     = "tip"
	ContentKindNote    = "note"
	ContentKindPhoto   = "photo"
	ContentKindComment = "comment"
)

const (
	ContentStatusVisible = "visible"
	ContentStatusRemoved = "removed"
	ContentStatusDeleted = "deleted"
)

// Rating is one user's per-neighborhood ratings.
type Rating struct {
	UserID         uint         `gorm:"primaryKey;autoIncrement:false"`
	NeighborhoodID uint         `gorm:"primaryKey;autoIncrement:false"`
	Overall        int          `gorm:"type:smallint;not null;check:overall BETWEEN 1 AND 5"`
	DaySafety      int          `gorm:"type:smallint;not null;check:day_safety BETWEEN 1 AND 5"`
	NightSafety    int          `gorm:"type:smallint;not null;check:night_safety BETWEEN 1 AND 5"`
	TheftRisk      int          `gorm:"type:smallint;not null;check:theft_risk BETWEEN 1 AND 5"`
	SoloComfort    int          `gorm:"type:smallint;not null;check:solo_comfort BETWEEN 1 AND 5"`
	Familiarity    int          `gorm:"type:smallint;not null;check:familiarity BETWEEN 1 AND 3"`
	CreatedAt      time.Time    `gorm:"not null"`
	UpdatedAt      time.Time    `gorm:"not null"`
	User           User         `gorm:"foreignKey:UserID;constraint:OnDelete:RESTRICT" json:"-"`
	Neighborhood   Neighborhood `gorm:"foreignKey:NeighborhoodID;constraint:OnDelete:RESTRICT" json:"-"`
}

// Content is a post, review, tip, note, photo or comment.
type Content struct {
	ID             uint         `gorm:"primaryKey;uniqueIndex:idx_contents_id_neighborhood_id,priority:1"`
	Kind           string       `gorm:"type:text;not null;check:kind IN ('post','review','tip','note','photo','comment')"`
	AuthorID       uint         `gorm:"not null"`
	NeighborhoodID uint         `gorm:"not null;uniqueIndex:idx_contents_id_neighborhood_id,priority:2"`
	ParentID       *uint        `gorm:"type:bigint;check:(kind = 'comment') = (parent_id IS NOT NULL)"`
	RootID         *uint        `gorm:"type:bigint;check:(parent_id IS NOT NULL) = (root_id IS NOT NULL)"`
	Depth          int          `gorm:"type:integer;not null"`
	Title          string       `gorm:"size:200;not null"`
	Body           string       `gorm:"type:text;not null"`
	URL            string       `gorm:"size:500;not null"`
	Status         string       `gorm:"type:text;not null;default:visible;check:status IN ('visible','removed','deleted')"`
	Upvotes        int          `gorm:"type:integer;not null"`
	Downvotes      int          `gorm:"type:integer;not null"`
	Score          int          `gorm:"type:integer;not null"`
	EditedAt       *time.Time   `gorm:"type:timestamptz"`
	CreatedAt      time.Time    `gorm:"not null"`
	UpdatedAt      time.Time    `gorm:"not null"`
	User           User         `gorm:"foreignKey:AuthorID;constraint:OnDelete:RESTRICT" json:"-"`
	Neighborhood   Neighborhood `gorm:"foreignKey:NeighborhoodID;constraint:OnDelete:RESTRICT" json:"-"`
	Parent         *Content     `gorm:"foreignKey:ParentID;constraint:OnDelete:RESTRICT" json:"-"`
	Root           *Content     `gorm:"foreignKey:RootID;constraint:OnDelete:RESTRICT" json:"-"`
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
