package models

// SafetyDimension is a safety dimension such as lighting or crowds.
type SafetyDimension struct {
	ID         uint   `gorm:"primaryKey"`
	Key        string `gorm:"size:40;not null;unique"`
	Label      string `gorm:"size:60;not null"`
	IsRequired bool   `gorm:"not null"`
	IsActive   bool   `gorm:"not null"`
	SortOrder  int    `gorm:"type:integer;not null"`
}

// SafetyOption is an option within a safety dimension.
type SafetyOption struct {
	ID          uint            `gorm:"primaryKey;uniqueIndex:idx_safety_options_id_dimension_id,priority:1"`
	DimensionID uint            `gorm:"not null;uniqueIndex:idx_safety_options_id_dimension_id,priority:2;uniqueIndex:idx_safety_options_dimension_key,priority:1"`
	Key         string          `gorm:"size:40;not null;uniqueIndex:idx_safety_options_dimension_key,priority:2"`
	Label       string          `gorm:"size:60;not null"`
	IsActive    bool            `gorm:"not null"`
	SortOrder   int             `gorm:"type:integer;not null"`
	Dimension   SafetyDimension `gorm:"foreignKey:DimensionID;constraint:OnDelete:RESTRICT" json:"-"`
}

// SafetyNoteValue links a content item to a chosen option for a dimension.
type SafetyNoteValue struct {
	ContentID   uint            `gorm:"primaryKey;autoIncrement:false"`
	DimensionID uint            `gorm:"primaryKey;autoIncrement:false"`
	OptionID    uint            `gorm:"not null"`
	Content     Content         `gorm:"foreignKey:ContentID;constraint:OnDelete:CASCADE" json:"-"`
	Dimension   SafetyDimension `gorm:"foreignKey:DimensionID;constraint:OnDelete:RESTRICT" json:"-"`
	Option      SafetyOption    `gorm:"foreignKey:OptionID;constraint:OnDelete:RESTRICT" json:"-"`
}
