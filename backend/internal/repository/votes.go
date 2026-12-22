package repository

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

// GetContentVote returns the existing vote of one user on one content item,
// or gorm.ErrRecordNotFound when none exists.
func GetContentVote(tx *gorm.DB, userID, contentID uint) (*models.ContentVote, error) {
	var vote models.ContentVote
	if err := tx.Where("user_id = ? AND content_id = ?", userID, contentID).First(&vote).Error; err != nil {
		return nil, err
	}
	return &vote, nil
}

// CreateContentVote inserts a new vote row (value +1 or -1).
func CreateContentVote(tx *gorm.DB, vote *models.ContentVote) error {
	return tx.Create(vote).Error
}

// UpdateContentVoteValue changes the value of an existing vote row.
func UpdateContentVoteValue(tx *gorm.DB, userID, contentID uint, value int) error {
	return tx.Model(&models.ContentVote{}).
		Where("user_id = ? AND content_id = ?", userID, contentID).
		Update("value", value).Error
}

// DeleteContentVote removes the vote row of one user on one content item.
func DeleteContentVote(tx *gorm.DB, userID, contentID uint) error {
	return tx.Where("user_id = ? AND content_id = ?", userID, contentID).
		Delete(&models.ContentVote{}).Error
}

// CountVotes returns the number of upvotes (+1) and downvotes (-1) on content.
func CountVotes(tx *gorm.DB, contentID uint) (upvotes, downvotes int64, err error) {
	if err := tx.Model(&models.ContentVote{}).
		Where("content_id = ? AND value = ?", contentID, 1).Count(&upvotes).Error; err != nil {
		return 0, 0, err
	}
	if err := tx.Model(&models.ContentVote{}).
		Where("content_id = ? AND value = ?", contentID, -1).Count(&downvotes).Error; err != nil {
		return 0, 0, err
	}
	return upvotes, downvotes, nil
}

// UpdateContentCounters stores the vote counters on the content row without
// touching updated_at.
func UpdateContentCounters(tx *gorm.DB, contentID uint, upvotes, downvotes, score int) error {
	return tx.Model(&models.Content{}).
		Where("id = ?", contentID).
		UpdateColumns(map[string]any{
			"upvotes":   upvotes,
			"downvotes": downvotes,
			"score":     score,
		}).Error
}

// IncrementAuthorKarma atomically increments post_karma or comment_karma on
// the author so concurrent votes on different contents cannot lose updates.
func IncrementAuthorKarma(tx *gorm.DB, userID uint, kind string, delta int) error {
	column := "post_karma"
	if kind == models.ContentKindComment {
		column = "comment_karma"
	}
	return tx.Model(&models.User{}).
		Where("id = ?", userID).
		UpdateColumn(column, gorm.Expr(column+" + ?", delta)).Error
}
