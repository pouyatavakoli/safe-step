package repository

import (
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"gorm.io/gorm"
)

// orderContent sorts contents by new, top or hot, as in docs/RULES.md.
func orderContent(query *gorm.DB, sortBy string) *gorm.DB {
	switch sortBy {
	case "new":
		return query.Order("contents.created_at DESC, contents.id DESC")
	case "top":
		return query.Order("contents.score DESC, contents.created_at DESC, contents.id DESC")
	case "hot":
		return query.Order(
			"(CASE WHEN contents.score > 0 THEN 1 WHEN contents.score < 0 THEN -1 ELSE 0 END) * " +
				"(LOG(GREATEST(ABS(contents.score), 1)) / LOG(10)) + " +
				"FLOOR(EXTRACT(epoch FROM contents.created_at)) / 45000.0 DESC, contents.id DESC",
		)
	}
	return query
}

// withAspect keeps the reviews that rate the aspect with this key. An empty key
// keeps everything.
func withAspect(query *gorm.DB, key string) *gorm.DB {
	if key == "" {
		return query
	}
	return query.Where(`EXISTS (SELECT 1 FROM review_aspects
		JOIN aspects ON aspects.id = review_aspects.aspect_id
		WHERE review_aspects.content_id = contents.id AND aspects.key = ?)`, key)
}

// ListReviews returns one page of the reviews in a neighborhood and the total
// number of them.
//
// Hidden reviews stay in the list while they have visible replies, so that the
// replies can still be read. A hidden review shows nothing that was written, so
// a search or an aspect never finds it. A search by name never finds an
// anonymous review either.
func ListReviews(tx *gorm.DB, neighborhoodID uint, aspect, search, sortBy string, limit, offset int) ([]ContentRow, int64, error) {
	scope := func() *gorm.DB {
		query := withAspect(tx.Table("contents").
			Joins("JOIN users ON users.id = contents.author_id").
			Where("contents.neighborhood_id = ? AND contents.kind = ?", neighborhoodID, models.ContentKindReview), aspect)
		if aspect == "" && search == "" {
			return query.Where(
				"(contents.status = ? OR EXISTS (SELECT 1 FROM contents AS r WHERE r.root_id = contents.id AND r.status = ?))",
				models.ContentStatusVisible, models.ContentStatusVisible)
		}
		query = query.Where("contents.status = ?", models.ContentStatusVisible)
		if search == "" {
			return query
		}
		like := "%" + escapeLike(search) + "%"
		return query.Where("(contents.title ILIKE ? ESCAPE '\\' OR contents.body ILIKE ? ESCAPE '\\' OR "+
			"(NOT contents.is_anonymous AND users.display_name ILIKE ? ESCAPE '\\'))", like, like, like)
	}

	var total int64
	if err := scope().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []ContentRow{}
	query := selectContentRow(scope().
		Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id"))
	err := orderContent(query, sortBy).Limit(limit).Offset(offset).Scan(&rows).Error
	return rows, total, err
}

// GetOpenContent returns one visible content item in an open neighborhood of an
// open city, or gorm.ErrRecordNotFound.
func GetOpenContent(tx *gorm.DB, id uint) (ContentRow, error) {
	var row ContentRow
	err := selectContentRow(joinContentPlace(tx)).
		Where("contents.id = ? AND contents.status = ? AND cities.status = ? AND neighborhoods.status = ?",
			id, models.ContentStatusVisible, "open", "open").
		Take(&row).Error
	return row, err
}

// ListThreadContent returns every comment under a review, in no order.
func ListThreadContent(tx *gorm.DB, rootID uint) ([]ContentRow, error) {
	rows := []ContentRow{}
	err := selectContentRow(joinContentPlace(tx)).
		Where("contents.root_id = ?", rootID).
		Scan(&rows).Error
	return rows, err
}

// ListContentNeighbors returns the visible reviews right before and after one in
// the order from new to old, with their neighborhood. Either is nil at the end of the list.
func ListContentNeighbors(tx *gorm.DB, review models.Content) (previous, next *models.Content, err error) {
	beside := func(compare, order string) (*models.Content, error) {
		var rows []models.Content
		err := tx.Where("neighborhood_id = ? AND status = ? AND kind = ?",
			review.NeighborhoodID, models.ContentStatusVisible, models.ContentKindReview).
			Preload("Neighborhood").
			Where("(created_at, id) "+compare+" (?, ?)", review.CreatedAt, review.ID).
			Order("created_at " + order + ", id " + order).
			Limit(1).
			Find(&rows).Error
		if err != nil || len(rows) == 0 {
			return nil, err
		}
		return &rows[0], nil
	}
	if previous, err = beside(">", "ASC"); err != nil {
		return nil, nil, err
	}
	if next, err = beside("<", "DESC"); err != nil {
		return nil, nil, err
	}
	return previous, next, nil
}

// ContentRow is one content item together with the place slugs, author name and
// visible reply count.
type ContentRow struct {
	models.Content
	CitySlug         string
	NeighborhoodSlug string
	AuthorName       string
	AuthorDeleted    bool
	ReplyCount       int
}

// joinContentPlace starts a query over contents with every table that
// selectContentRow reads.
func joinContentPlace(tx *gorm.DB) *gorm.DB {
	return tx.Table("contents").
		Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Joins("JOIN users ON users.id = contents.author_id")
}

// selectContentRow selects the columns of a ContentRow. The query must join
// neighborhoods, cities and users. A comment counts its direct replies and a
// review counts its whole thread.
func selectContentRow(query *gorm.DB) *gorm.DB {
	return query.Select(`contents.*, cities.slug AS city_slug, neighborhoods.slug AS neighborhood_slug,
		users.display_name AS author_name, users.deleted_at IS NOT NULL AS author_deleted,
		(CASE WHEN contents.kind = 'comment' THEN
			(SELECT count(*) FROM contents AS r WHERE r.parent_id = contents.id AND r.status = ?)
		ELSE
			(SELECT count(*) FROM contents AS r WHERE r.root_id = contents.id AND r.status = ?)
		END) AS reply_count`,
		models.ContentStatusVisible, models.ContentStatusVisible)
}

// contentByUserScope filters visible content of one user in open neighborhoods
// of open cities. kind is "posts" (reviews) or "replies" (comments under a
// visible review). Without showAnonymous it leaves out the anonymous reviews.
func contentByUserScope(tx *gorm.DB, userID uint, kind string, showAnonymous bool) *gorm.DB {
	query := tx.Table("contents").
		Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("contents.author_id = ? AND contents.status = ? AND cities.status = ? AND neighborhoods.status = ?",
			userID, models.ContentStatusVisible, "open", "open")
	if !showAnonymous {
		query = query.Where("NOT contents.is_anonymous")
	}
	switch kind {
	case "posts":
		query = query.Where("contents.kind = ?", models.ContentKindReview)
	case "replies":
		query = query.Where(
			"contents.kind = ? AND EXISTS (SELECT 1 FROM contents AS root WHERE root.id = contents.root_id AND root.status = ?)",
			models.ContentKindComment, models.ContentStatusVisible,
		)
	}
	return query
}

// ListContentByUser returns one page of a user's visible content in open
// neighborhoods of open cities plus the total number of matching rows, newest
// first.
func ListContentByUser(tx *gorm.DB, userID uint, kind string, showAnonymous bool, limit, offset int) ([]ContentRow, int64, error) {
	var total int64
	if err := contentByUserScope(tx, userID, kind, showAnonymous).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []ContentRow{}
	err := selectContentRow(contentByUserScope(tx, userID, kind, showAnonymous).
		Joins("JOIN users ON users.id = contents.author_id")).
		Order("contents.created_at DESC, contents.id DESC").
		Limit(limit).Offset(offset).
		Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// CountOpenCityContentByUser counts all visible content authored by one user in
// open cities, including comments. Everybody can see this number, so it leaves
// out the anonymous reviews.
func CountOpenCityContentByUser(tx *gorm.DB, userID uint) (int64, error) {
	var total int64
	err := contentByUserScope(tx, userID, "all", false).
		Count(&total).Error
	return total, err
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

// ListContentRows returns the content items with these IDs, hidden ones and
// those in locked cities too, in no order.
func ListContentRows(tx *gorm.DB, ids []uint) ([]ContentRow, error) {
	rows := []ContentRow{}
	if len(ids) == 0 {
		return rows, nil
	}
	err := selectContentRow(joinContentPlace(tx)).Where("contents.id IN ?", ids).Scan(&rows).Error
	return rows, err
}

// AdminContentFilter says which content an admin wants to see.
type AdminContentFilter struct {
	Scope CityScope
	Kind  string
	// Aspect is the key of an aspect that the review must rate.
	Aspect string
	Status string
	// City is a city slug. Empty means every city in scope.
	City string
	// Search matches the title, body, author name or place names. The author
	// name of an anonymous review never matches.
	Search string
}

// adminContentScope starts a query over the content an admin may see. Content
// that its author deleted stays out, while removed content stays readable.
func adminContentScope(tx *gorm.DB, filter AdminContentFilter) *gorm.DB {
	query := withAspect(joinContentPlace(tx), filter.Aspect).
		Where("contents.status != ?", models.ContentStatusDeleted)
	if !filter.Scope.All {
		query = query.Where("neighborhoods.city_id IN ?", filter.Scope.IDs)
	}
	if filter.Kind != "" {
		query = query.Where("contents.kind = ?", filter.Kind)
	}
	if filter.Status != "" {
		query = query.Where("contents.status = ?", filter.Status)
	}
	if filter.City != "" {
		query = query.Where("cities.slug = ?", filter.City)
	}
	if filter.Search != "" {
		like := "%" + escapeLike(filter.Search) + "%"
		query = query.Where(
			"(contents.title ILIKE ? ESCAPE '\\' OR contents.body ILIKE ? ESCAPE '\\' OR "+
				"(NOT contents.is_anonymous AND users.display_name ILIKE ? ESCAPE '\\') OR neighborhoods.name ILIKE ? ESCAPE '\\' OR "+
				"cities.name ILIKE ? ESCAPE '\\')",
			like, like, like, like, like)
	}
	return query
}

// ListAdminContent returns one page of the content matching filter, newest
// first, plus the total number of matching rows.
func ListAdminContent(tx *gorm.DB, filter AdminContentFilter, limit, offset int) ([]ContentRow, int64, error) {
	var total int64
	if err := adminContentScope(tx, filter).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []ContentRow{}
	err := selectContentRow(adminContentScope(tx, filter)).
		Order("contents.created_at DESC, contents.id DESC").
		Limit(limit).Offset(offset).
		Scan(&rows).Error
	return rows, total, err
}

// CountOpenCityContentByUsers is CountOpenCityContentByUser for several users.
// Users without content are absent.
func CountOpenCityContentByUsers(tx *gorm.DB, userIDs []uint) (map[uint]int, error) {
	counts := map[uint]int{}
	if len(userIDs) == 0 {
		return counts, nil
	}
	var rows []struct {
		AuthorID uint
		Count    int
	}
	err := joinContentPlace(tx).
		Select("contents.author_id, count(*) AS count").
		Where("contents.author_id IN ? AND contents.status = ? AND cities.status = ? AND neighborhoods.status = ?",
			userIDs, models.ContentStatusVisible, "open", "open").
		Where("NOT contents.is_anonymous").
		Group("contents.author_id").
		Scan(&rows).Error
	for _, row := range rows {
		counts[row.AuthorID] = row.Count
	}
	return counts, err
}

// LockAnonymousReviews locks every anonymous review of a person, hidden ones too,
// and returns their IDs.
func LockAnonymousReviews(tx *gorm.DB, userID uint) ([]uint, error) {
	var ids []uint
	err := tx.Raw("SELECT id FROM contents WHERE author_id = ? AND is_anonymous ORDER BY id FOR UPDATE", userID).
		Scan(&ids).Error
	return ids, err
}

// DeleteReviewsForGood deletes these reviews. One with replies, or that the
// moderation log points at, keeps an empty row like any deleted review.
func DeleteReviewsForGood(tx *gorm.DB, ids []uint, now time.Time) error {
	if len(ids) == 0 {
		return nil
	}
	if err := tx.Exec(`DELETE FROM contents
		WHERE id IN ?
		  AND NOT EXISTS (SELECT 1 FROM contents AS r WHERE r.root_id = contents.id)
		  AND NOT EXISTS (SELECT 1 FROM moderation_actions AS m WHERE m.content_id = contents.id)`, ids).Error; err != nil {
		return err
	}
	return tx.Model(&models.Content{}).Where("id IN ?", ids).UpdateColumns(map[string]any{
		"status": models.ContentStatusDeleted, "title": "", "body": "", "updated_at": now,
	}).Error
}
