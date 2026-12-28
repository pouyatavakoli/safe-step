package repository

import (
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

// ListVisibleContent returns the visible content of one kind in a neighborhood.
func ListVisibleContent(tx *gorm.DB, neighborhoodID uint, kind, sortBy string, limit int) ([]models.Content, error) {
	contents := []models.Content{}
	query := tx.Where("neighborhood_id = ? AND status = ? AND kind = ?",
		neighborhoodID, models.ContentStatusVisible, kind)
	err := orderContent(query, sortBy).Limit(limit).Find(&contents).Error
	return contents, err
}

// ListNeighborhoodContent returns one page of the posts in a neighborhood and
// the total number of them. An empty kind means every kind except comments.
//
// Hidden posts stay in the list while they have visible replies, so that the
// replies can still be read. A hidden post shows no text and no author, so a
// search never finds it.
func ListNeighborhoodContent(tx *gorm.DB, neighborhoodID uint, kind, search, sortBy string, limit, offset int) ([]ContentRow, int64, error) {
	scope := func() *gorm.DB {
		query := tx.Table("contents").
			Joins("JOIN users ON users.id = contents.author_id").
			Where("contents.neighborhood_id = ? AND contents.kind != ?", neighborhoodID, models.ContentKindComment)
		if kind != "" {
			query = query.Where("contents.kind = ?", kind)
		}
		if search == "" {
			return query.Where(
				"(contents.status = ? OR EXISTS (SELECT 1 FROM contents AS r WHERE r.root_id = contents.id AND r.status = ?))",
				models.ContentStatusVisible, models.ContentStatusVisible)
		}
		like := "%" + escapeLike(search) + "%"
		return query.Where("contents.status = ?", models.ContentStatusVisible).
			Where("(contents.title ILIKE ? ESCAPE '\\' OR contents.body ILIKE ? ESCAPE '\\' OR users.display_name ILIKE ? ESCAPE '\\')",
				like, like, like)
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

// ListThreadContent returns every comment under a root post, in no order.
func ListThreadContent(tx *gorm.DB, rootID uint) ([]ContentRow, error) {
	rows := []ContentRow{}
	err := selectContentRow(joinContentPlace(tx)).
		Where("contents.root_id = ?", rootID).
		Scan(&rows).Error
	return rows, err
}

// ListContentNeighbors returns the visible posts right before and after a post
// in the order from new to old. Either is nil at the end of the list.
func ListContentNeighbors(tx *gorm.DB, post models.Content) (previous, next *models.Content, err error) {
	beside := func(compare, order string) (*models.Content, error) {
		var rows []models.Content
		err := tx.Where("neighborhood_id = ? AND status = ? AND kind != ?",
			post.NeighborhoodID, models.ContentStatusVisible, models.ContentKindComment).
			Where("(created_at, id) "+compare+" (?, ?)", post.CreatedAt, post.ID).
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
// post counts its whole thread.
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
// of open cities. kind is "posts" (non-comment content) or "replies" (comments
// with a visible root post).
func contentByUserScope(tx *gorm.DB, userID uint, kind string) *gorm.DB {
	query := tx.Table("contents").
		Joins("JOIN neighborhoods ON neighborhoods.id = contents.neighborhood_id").
		Joins("JOIN cities ON cities.id = neighborhoods.city_id").
		Where("contents.author_id = ? AND contents.status = ? AND cities.status = ? AND neighborhoods.status = ?",
			userID, models.ContentStatusVisible, "open", "open")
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

// ListContentByUser returns one page of a user's visible content in open
// neighborhoods of open cities plus the total number of matching rows, newest
// first.
func ListContentByUser(tx *gorm.DB, userID uint, kind string, limit, offset int) ([]ContentRow, int64, error) {
	var total int64
	if err := contentByUserScope(tx, userID, kind).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	rows := []ContentRow{}
	err := selectContentRow(contentByUserScope(tx, userID, kind).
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
	Scope  CityScope
	Kind   string
	Status string
	// City is a city slug. Empty means every city in scope.
	City string
	// Search matches the title, body, author name or place names.
	Search string
}

// adminContentScope starts a query over the content an admin may see. Content
// that its author deleted stays out, while removed content stays readable.
func adminContentScope(tx *gorm.DB, filter AdminContentFilter) *gorm.DB {
	query := joinContentPlace(tx).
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
				"users.display_name ILIKE ? ESCAPE '\\' OR neighborhoods.name ILIKE ? ESCAPE '\\' OR "+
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
		Group("contents.author_id").
		Scan(&rows).Error
	for _, row := range rows {
		counts[row.AuthorID] = row.Count
	}
	return counts, err
}
