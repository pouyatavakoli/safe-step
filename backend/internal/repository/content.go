package repository

import (
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

// ListVisibleContent returns visible content for a neighborhood, sorted and
// paginated in SQL. kind=="" or kind=="all" means all visible non-comment
// content; otherwise the rows are filtered to that exact kind (comment
// included when explicitly requested).
func ListVisibleContent(tx *gorm.DB, neighborhoodID uint, kind, sortBy string, limit, offset int) ([]models.Content, error) {
	var contents []models.Content
	query := tx.Model(&models.Content{}).
		Where("neighborhood_id = ? AND status = ?", neighborhoodID, models.ContentStatusVisible)
	switch {
	case kind == "" || kind == "all":
		query = query.Where("kind != ?", models.ContentKindComment)
	default:
		query = query.Where("kind = ?", kind)
	}
	switch sortBy {
	case "new":
		query = query.Order("created_at DESC, id DESC")
	case "top":
		query = query.Order("score DESC, created_at DESC, id DESC")
	case "hot":
		query = query.Order(
			"(CASE WHEN score > 0 THEN 1 WHEN score < 0 THEN -1 ELSE 0 END) * " +
				"(LOG(GREATEST(ABS(score), 1)) / LOG(10)) + " +
				"FLOOR(EXTRACT(epoch FROM created_at)) / 45000.0 DESC, id DESC",
		)
	}
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	if err := query.Find(&contents).Error; err != nil {
		return nil, err
	}
	if contents == nil {
		contents = []models.Content{}
	}
	return contents, nil
}

// ListOpenCityContentByUser returns the visible content one user wrote in open
// cities, newest first.
func ListOpenCityContentByUser(tx *gorm.DB, userID uint) ([]models.Content, error) {
	contents := []models.Content{}
	err := tx.Model(&models.Content{}).
		Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("contents.author_id = ? AND contents.status = ? AND cities.status = ?",
			userID, models.ContentStatusVisible, "open").
		Order("contents.created_at DESC, contents.id DESC").
		Find(&contents).Error
	return contents, err
}

// ContentByUserRow is one visible content item of a user in an open city,
// together with the place slugs, author name and visible reply count.
type ContentByUserRow struct {
	models.Content
	CitySlug         string
	NeighborhoodSlug string
	AuthorName       string
	ReplyCount       int
}

// contentByUserScope filters visible content of one user in open cities.
// kind is "posts" (non-comment content) or "replies" (comments with a visible
// root post).
func contentByUserScope(tx *gorm.DB, userID uint, kind string) *gorm.DB {
	query := tx.Table("contents").
		Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("contents.author_id = ? AND contents.status = ? AND cities.status = ?",
			userID, models.ContentStatusVisible, "open")
	switch kind {
	case "posts":
		query = query.Where("contents.kind != ?", models.ContentKindComment)
	case "replies":
		query = query.Where(
			"contents.kind = ? AND EXISTS (SELECT 1 FROM contents AS root WHERE root.id = contents.root_id AND root.status = ?)",
			models.ContentKindComment, models.ContentStatusVisible,
		)
	}
	return query
}

// ListContentByUser returns one page of a user's visible content in open cities
// plus the total number of matching rows, newest first.
func ListContentByUser(tx *gorm.DB, userID uint, kind string, limit, offset int) ([]ContentByUserRow, int64, error) {
	var total int64
	if err := contentByUserScope(tx, userID, kind).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []ContentByUserRow{}
	err := contentByUserScope(tx, userID, kind).
		Select(`contents.*, cities.slug AS city_slug, neighborhoods.slug AS neighborhood_slug,
			users.display_name AS author_name,
			(CASE WHEN contents.kind = 'comment' THEN
				(SELECT count(*) FROM contents AS r WHERE r.parent_id = contents.id AND r.status = ?)
			ELSE
				(SELECT count(*) FROM contents AS r WHERE r.root_id = contents.id AND r.status = ?)
			END) AS reply_count`,
			models.ContentStatusVisible, models.ContentStatusVisible).
		Joins("JOIN users ON users.id = contents.author_id").
		Order("contents.created_at DESC, contents.id DESC").
		Limit(limit).Offset(offset).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// CountOpenCityContentByUser counts all visible content authored by one user in
// open cities, including comments.
func CountOpenCityContentByUser(tx *gorm.DB, userID uint) (int64, error) {
	var total int64
	err := contentByUserScope(tx, userID, "all").
		Count(&total).Error
	return total, err
}

// ListContentOptionIDs returns the chosen option IDs of each content item,
// ordered by option ID.
func ListContentOptionIDs(tx *gorm.DB, contentIDs []uint) (map[uint][]uint, error) {
	result := make(map[uint][]uint)
	if len(contentIDs) == 0 {
		return result, nil
	}
	var rows []struct {
		ContentID uint
		OptionID  uint
	}
	if err := tx.Table("safety_note_values").
		Select("content_id, option_id").
		Where("content_id IN ?", contentIDs).
		Order("content_id ASC, option_id ASC").
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ContentID] = append(result[row.ContentID], row.OptionID)
	}
	return result, nil
}

// ContentVotesByUser returns the vote (-1 or 1) of one viewer on each content
// item. Items without a vote are absent from the map.
func ContentVotesByUser(tx *gorm.DB, userID uint, contentIDs []uint) (map[uint]int, error) {
	result := make(map[uint]int)
	if userID == 0 || len(contentIDs) == 0 {
		return result, nil
	}
	var rows []models.ContentVote
	if err := tx.Model(&models.ContentVote{}).
		Select("content_id", "value").
		Where("user_id = ? AND content_id IN ?", userID, contentIDs).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		result[row.ContentID] = row.Value
	}
	return result, nil
}

// ThreadDescendants returns every comment whose root_id is rootID, all statuses.
func ThreadDescendants(tx *gorm.DB, rootID uint) ([]models.Content, error) {
	var descendants []models.Content
	if err := tx.Where("root_id = ?", rootID).Find(&descendants).Error; err != nil {
		return nil, err
	}
	if descendants == nil {
		descendants = []models.Content{}
	}
	return descendants, nil
}
