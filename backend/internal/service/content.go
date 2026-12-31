package service

import (
	"net/url"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	maxTitleLen = 200
	maxBodyLen  = 10000
	maxURLLen   = 500
)

// CreateContent creates a new post, review, tip or photo inside one transaction.
// Any caller-supplied ID, author, status or vote metadata is ignored.
func (s *Service) CreateContent(authorID uint, c *models.Content) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, authorID); err != nil {
			return err
		}
		if err := s.ensureOpenCity(tx, c.NeighborhoodID); err != nil {
			return err
		}
		// A comment uses Reply and a note uses CreateNote.
		switch c.Kind {
		case models.ContentKindPost, models.ContentKindReview, models.ContentKindTip, models.ContentKindPhoto:
		default:
			return ErrInvalid
		}
		title, body, u, err := validateContentFields(c.Kind, c.Title, c.Body, c.URL)
		if err != nil {
			return err
		}
		content := models.Content{
			Kind:           c.Kind,
			AuthorID:       authorID,
			NeighborhoodID: c.NeighborhoodID,
			Title:          title,
			Body:           body,
			URL:            u,
			Status:         models.ContentStatusVisible,
			Upvotes:        0,
			Downvotes:      0,
			Score:          0,
		}
		if err := tx.Create(&content).Error; err != nil {
			return mapDBError(err)
		}

		*c = content
		return nil
	})
}

// Reply creates a comment reply to a parent content item.
func (s *Service) Reply(authorID, parentID uint, body string) (*models.Content, error) {
	var content *models.Content
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, authorID); err != nil {
			return err
		}
		var parent models.Content
		if err := tx.First(&parent, parentID).Error; err != nil {
			return mapDBError(err)
		}
		if err := s.ensureOpenCity(tx, parent.NeighborhoodID); err != nil {
			return err
		}
		if parent.Status != models.ContentStatusVisible {
			return ErrNotAllowed
		}
		if !validText(body) || strings.TrimSpace(body) == "" {
			return ErrInvalid
		}
		if utf8.RuneCountInString(body) > maxBodyLen {
			return ErrInvalid
		}
		var rootID uint
		var depth int
		if parent.Kind == models.ContentKindComment {
			if parent.RootID == nil {
				return ErrInvalid
			}
			rootID = *parent.RootID
			depth = parent.Depth + 1
		} else {
			rootID = parent.ID
			depth = 1
		}
		if depth > 50 {
			return ErrInvalid
		}
		content = &models.Content{
			Kind:           models.ContentKindComment,
			AuthorID:       authorID,
			NeighborhoodID: parent.NeighborhoodID,
			Title:          "",
			Body:           body,
			URL:            "",
			Status:         models.ContentStatusVisible,
			ParentID:       &parent.ID,
			RootID:         &rootID,
			Depth:          depth,
			Upvotes:        0,
			Downvotes:      0,
			Score:          0,
		}
		if err := tx.Create(content).Error; err != nil {
			return mapDBError(err)
		}
		recipients := map[uint]struct{}{
			parent.AuthorID: {},
		}

		if parent.Kind == models.ContentKindComment {
			var root models.Content
			if err := tx.First(&root, rootID).Error; err != nil {
				return mapDBError(err)
			}
			recipients[root.AuthorID] = struct{}{}
		}

		recipientIDs := make([]uint, 0, len(recipients))
		for id := range recipients {
			if id != authorID {
				recipientIDs = append(recipientIDs, id)
			}
		}

		sort.Slice(recipientIDs, func(i, j int) bool {
			return recipientIDs[i] < recipientIDs[j]
		})

		for _, recipientID := range recipientIDs {

			actorID := authorID
			contentID := rootID
			neighborhoodID := parent.NeighborhoodID

			if err := s.notify(tx, models.Notification{
				UserID:         recipientID,
				ActorID:        &actorID,
				Kind:           "reply",
				ContentID:      &contentID,
				NeighborhoodID: &neighborhoodID,
				Text:           string([]rune(body)[:min(140, utf8.RuneCountInString(body))]),
			}); err != nil {
				return err
			}
		}
		return nil
	})
	return content, err
}

// Edit updates an existing visible content item owned by the actor.
func (s *Service) Edit(actorID, contentID uint, title, body, url string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, actorID); err != nil {
			return err
		}
		var content models.Content
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&content, contentID).Error; err != nil {
			return mapDBError(err)
		}
		if content.AuthorID != actorID {
			return ErrNotAllowed
		}
		if err := s.ensureOpenCity(tx, content.NeighborhoodID); err != nil {
			return err
		}
		if content.Status != models.ContentStatusVisible {
			return ErrNotAllowed
		}
		newTitle, newBody, newURL, err := validateContentFields(content.Kind, title, body, url)
		if err != nil {
			return err
		}
		now := s.Now()
		content.Title = newTitle
		content.Body = newBody
		content.URL = newURL
		content.EditedAt = &now
		content.UpdatedAt = now
		// SkipHooks keeps s.Now() instead of GORM's auto-update timestamp.
		if err := tx.Session(&gorm.Session{SkipHooks: true}).
			Select("title", "body", "url", "edited_at", "updated_at").
			Save(&content).Error; err != nil {
			return mapDBError(err)
		}
		return nil
	})
}

// Delete soft-deletes a visible content item owned by the actor.
func (s *Service) Delete(actorID, contentID uint) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, actorID); err != nil {
			return err
		}
		var content models.Content
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&content, contentID).Error; err != nil {
			return mapDBError(err)
		}
		if content.AuthorID != actorID {
			return ErrNotAllowed
		}
		if err := s.ensureOpenCity(tx, content.NeighborhoodID); err != nil {
			return err
		}
		if content.Status != models.ContentStatusVisible {
			return ErrNotAllowed
		}
		now := s.Now()
		content.Status = models.ContentStatusDeleted
		content.Title = ""
		content.Body = ""
		content.URL = ""
		content.UpdatedAt = now
		// SkipHooks keeps s.Now(); EditedAt is preserved unchanged.
		if err := tx.Session(&gorm.Session{SkipHooks: true}).
			Select("status", "title", "body", "url", "updated_at").
			Save(&content).Error; err != nil {
			return mapDBError(err)
		}
		return nil
	})
}

const (
	defaultContentLimit = 20
	maxContentLimit     = 100
)

// ContentItem is one content item with what a reader needs around it: the place
// slugs, the author name, the chosen options and the vote of the viewer.
// The author ID is 0 when the item is hidden or that account is deleted.
type ContentItem struct {
	Content          models.Content
	CitySlug         string
	NeighborhoodSlug string
	AuthorName       string
	OptionIDs        []uint
	ReplyCount       int
	MyVote           int
}

// ContentQuery says which posts of a neighborhood to list.
type ContentQuery struct {
	// Kind is one kind of post. Empty means every kind except comments.
	Kind string
	// Sort is hot, new or top. Empty means hot.
	Sort string
	// Search matches part of the title, the body or the author name.
	Search        string
	Limit, Offset int
}

// pageLimit applies the default and the maximum page size.
func pageLimit(limit int) int {
	if limit <= 0 {
		return defaultContentLimit
	}
	return min(limit, maxContentLimit)
}

// redacted keeps the place of a hidden item in a list or thread, without what
// was written or who wrote it.
func redacted(row repository.ContentRow) ContentItem {
	c := row.Content
	c.AuthorID, c.Title, c.Body, c.URL = 0, "", "", ""
	return ContentItem{
		Content:          c,
		CitySlug:         row.CitySlug,
		NeighborhoodSlug: row.NeighborhoodSlug,
		OptionIDs:        []uint{},
		ReplyCount:       row.ReplyCount,
	}
}

// contentItems adds the options and the votes of the viewer to rows, and
// redacts hidden ones.
// viewerID == 0 means a guest.
func (s *Service) contentItems(rows []repository.ContentRow, viewerID uint) ([]ContentItem, error) {
	return s.contentItemsFor(rows, viewerID, false)
}

// contentItemsFor is contentItems, and with showRemoved it keeps what an admin
// removed readable. What the author deleted is gone for everybody.
func (s *Service) contentItemsFor(rows []repository.ContentRow, viewerID uint, showRemoved bool) ([]ContentItem, error) {
	ids := make([]uint, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	options, err := repository.ListContentOptionIDs(s.DB, ids)
	if err != nil {
		return nil, mapDBError(err)
	}
	votes, err := repository.ContentVotesByUser(s.DB, viewerID, ids)
	if err != nil {
		return nil, mapDBError(err)
	}

	items := make([]ContentItem, 0, len(rows))
	for _, row := range rows {
		readable := row.Status == models.ContentStatusVisible ||
			(showRemoved && row.Status == models.ContentStatusRemoved)
		if !readable {
			items = append(items, redacted(row))
			continue
		}
		if row.AuthorDeleted {
			row.AuthorID, row.AuthorName = 0, ""
		}
		optionIDs := options[row.ID]
		if optionIDs == nil {
			optionIDs = []uint{}
		}
		items = append(items, ContentItem{
			Content:          row.Content,
			CitySlug:         row.CitySlug,
			NeighborhoodSlug: row.NeighborhoodSlug,
			AuthorName:       row.AuthorName,
			OptionIDs:        optionIDs,
			ReplyCount:       row.ReplyCount,
			MyVote:           votes[row.ID],
		})
	}
	return items, nil
}

// ListContent returns one page of the posts in a neighborhood and the total
// number of them. Hidden posts are included while they have visible replies.
// Locked-city neighborhoods are not readable.
func (s *Service) ListContent(neighborhoodID, viewerID uint, q ContentQuery) ([]ContentItem, int, error) {
	if err := s.ensureOpenCity(s.DB, neighborhoodID); err != nil {
		return nil, 0, err
	}
	switch q.Kind {
	case "", models.ContentKindPost, models.ContentKindReview, models.ContentKindTip,
		models.ContentKindPhoto, models.ContentKindNote:
	default:
		return nil, 0, ErrInvalid
	}
	switch q.Sort {
	case "":
		q.Sort = "hot"
	case "hot", "new", "top":
	default:
		return nil, 0, ErrInvalid
	}
	if q.Offset < 0 || !validText(q.Search) {
		return nil, 0, ErrInvalid
	}
	rows, total, err := repository.ListNeighborhoodContent(
		s.DB, neighborhoodID, q.Kind, strings.TrimSpace(q.Search), q.Sort, pageLimit(q.Limit), q.Offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	items, err := s.contentItems(rows, viewerID)
	return items, int(total), err
}

// AdminContentQuery says which content an admin wants to see.
type AdminContentQuery struct {
	Kind, Status, City, Search string
	Limit, Offset              int
}

// AdminContents returns one page of the content in the cities where actor has
// content.moderate, and the total number of matching rows. Deleted content is
// excluded; removed content stays readable with its author for the admin.
func (s *Service) AdminContents(actorID uint, q AdminContentQuery) ([]ContentItem, int, error) {
	scope, err := s.scopeOf(actorID, PermContentModerate)
	if err != nil {
		return nil, 0, err
	}
	switch q.Kind {
	case "", models.ContentKindPost, models.ContentKindReview, models.ContentKindTip,
		models.ContentKindNote, models.ContentKindPhoto, models.ContentKindComment:
	default:
		return nil, 0, ErrInvalid
	}
	switch q.Status {
	case "", models.ContentStatusVisible, models.ContentStatusRemoved:
	default:
		return nil, 0, ErrInvalid
	}
	if q.Offset < 0 || !validText(q.Search) || !validText(q.City) {
		return nil, 0, ErrInvalid
	}

	rows, total, err := repository.ListAdminContent(s.DB, repository.AdminContentFilter{
		Scope:  scope,
		Kind:   q.Kind,
		Status: q.Status,
		City:   strings.TrimSpace(q.City),
		Search: strings.TrimSpace(q.Search),
	}, pageLimit(q.Limit), q.Offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	items, err := s.contentItemsFor(rows, actorID, true)
	return items, int(total), err
}

// AdminContent returns one content item as an admin sees it: removed content
// keeps its text and author. Missing or deleted content gives ErrNotFound.
func (s *Service) AdminContent(actorID, contentID uint) (ContentItem, error) {
	rows, err := repository.ListContentRows(s.DB, []uint{contentID})
	if err != nil {
		return ContentItem{}, mapDBError(err)
	}
	if len(rows) == 0 || rows[0].Status == models.ContentStatusDeleted {
		return ContentItem{}, ErrNotFound
	}
	items, err := s.contentItemsFor(rows, actorID, true)
	if err != nil {
		return ContentItem{}, err
	}
	return items[0], nil
}

// Content returns one visible post or comment. Hidden content and content in a
// locked city give ErrNotFound.
func (s *Service) Content(contentID, viewerID uint) (ContentItem, error) {
	row, err := repository.GetOpenContent(s.DB, contentID)
	if err != nil {
		return ContentItem{}, mapDBError(err)
	}
	items, err := s.contentItems([]repository.ContentRow{row}, viewerID)
	if err != nil {
		return ContentItem{}, err
	}
	return items[0], nil
}

// Neighbors returns the posts before and after a visible post in its
// neighborhood, in the order from new to old. Either can be nil.
func (s *Service) Neighbors(contentID uint) (previous, next *models.Content, err error) {
	row, err := repository.GetOpenContent(s.DB, contentID)
	if err != nil {
		return nil, nil, mapDBError(err)
	}
	if row.Kind == models.ContentKindComment {
		return nil, nil, ErrNotFound
	}
	previous, next, err = repository.ListContentNeighbors(s.DB, row.Content)
	return previous, next, mapDBError(err)
}

// ContentByUser returns one page of a user's visible content in open cities,
// newest first. kind is "posts" (non-comment content) or "replies" (comments
// whose root post is still visible). viewerID == 0 means a guest.
func (s *Service) ContentByUser(userID, viewerID uint, kind string, limit, offset int) ([]ContentItem, int, error) {
	var user models.User
	if err := s.DB.First(&user, userID).Error; err != nil {
		return nil, 0, mapDBError(err)
	}
	if kind == "" {
		kind = "posts"
	}
	if kind != "posts" && kind != "replies" {
		return nil, 0, ErrInvalid
	}
	if offset < 0 {
		return nil, 0, ErrInvalid
	}

	rows, total, err := repository.ListContentByUser(s.DB, userID, kind, pageLimit(limit), offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	items, err := s.contentItems(rows, viewerID)
	return items, int(total), err
}

// ContributionCount counts visible content authored by one user in open cities.
func (s *Service) ContributionCount(userID uint) (int, error) {
	count, err := repository.CountOpenCityContentByUser(s.DB, userID)
	if err != nil {
		return 0, mapDBError(err)
	}
	return int(count), nil
}

// Thread returns the replies under a root post in depth-first order: the highest
// score first, then the oldest. The root may be hidden, because its replies stay
// readable. A hidden reply is included only while a visible one is under it.
// Hidden rows are redacted.
func (s *Service) Thread(rootID, viewerID uint) ([]ContentItem, error) {
	var root models.Content
	if err := s.DB.First(&root, rootID).Error; err != nil {
		return nil, mapDBError(err)
	}
	if root.Kind == models.ContentKindComment {
		return nil, ErrNotFound
	}
	if err := s.ensureOpenCity(s.DB, root.NeighborhoodID); err != nil {
		return nil, err
	}
	rows, err := repository.ListThreadContent(s.DB, rootID)
	if err != nil {
		return nil, mapDBError(err)
	}
	children := make(map[uint][]repository.ContentRow)
	for _, row := range rows {
		if row.ParentID != nil {
			children[*row.ParentID] = append(children[*row.ParentID], row)
		}
	}
	for _, replies := range children {
		sort.Slice(replies, func(i, j int) bool {
			a, b := replies[i], replies[j]
			if a.Score != b.Score {
				return a.Score > b.Score
			}
			if !a.CreatedAt.Equal(b.CreatedAt) {
				return a.CreatedAt.Before(b.CreatedAt)
			}
			return a.ID > b.ID
		})
	}

	var under func(parentID uint) []repository.ContentRow
	under = func(parentID uint) []repository.ContentRow {
		var found []repository.ContentRow
		for _, reply := range children[parentID] {
			below := under(reply.ID)
			if reply.Status == models.ContentStatusVisible || len(below) > 0 {
				found = append(append(found, reply), below...)
			}
		}
		return found
	}
	return s.contentItems(under(rootID), viewerID)
}

// contentRequirements reports the per-kind field rules.
func contentRequirements(kind string) (requireTitle, requireBody, requireURL, titleMustBeEmpty, urlMustBeEmpty bool, ok bool) {
	switch kind {
	case models.ContentKindPost, models.ContentKindReview, models.ContentKindTip:
		return true, false, false, false, false, true
	case models.ContentKindPhoto:
		return false, false, true, false, false, true
	case models.ContentKindNote:
		return false, false, false, false, false, true
	case models.ContentKindComment:
		return false, true, false, true, true, true
	default:
		return false, false, false, false, false, false
	}
}

// validateContentFields normalizes and validates title/body/url for a kind.
func validateContentFields(kind, title, body, url string) (string, string, string, error) {
	requireTitle, requireBody, requireURL, titleMustBeEmpty, urlMustBeEmpty, ok := contentRequirements(kind)
	if !ok {
		return "", "", "", ErrInvalid
	}
	if !validText(title) || !validText(body) || !validText(url) {
		return "", "", "", ErrInvalid
	}
	title = strings.TrimSpace(title)
	if utf8.RuneCountInString(title) > maxTitleLen {
		return "", "", "", ErrInvalid
	}
	if titleMustBeEmpty && title != "" {
		return "", "", "", ErrInvalid
	}
	if requireTitle && title == "" {
		return "", "", "", ErrInvalid
	}
	if utf8.RuneCountInString(body) > maxBodyLen {
		return "", "", "", ErrInvalid
	}
	if requireBody && strings.TrimSpace(body) == "" {
		return "", "", "", ErrInvalid
	}
	url, err := parseHTTPURL(url)
	if err != nil {
		return "", "", "", ErrInvalid
	}
	if urlMustBeEmpty && url != "" {
		return "", "", "", ErrInvalid
	}
	if requireURL && url == "" {
		return "", "", "", ErrInvalid
	}
	return title, body, url, nil
}

// parseHTTPURL trims and validates an optional or required http(s) URL.
func parseHTTPURL(raw string) (string, error) {
	u := strings.TrimSpace(raw)
	if u == "" {
		return "", nil
	}
	if utf8.RuneCountInString(u) > maxURLLen {
		return "", ErrInvalid
	}
	for _, r := range u {
		if r == ' ' || r < 32 || r == 127 {
			return "", ErrInvalid
		}
	}
	parsed, err := url.ParseRequestURI(u)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return "", ErrInvalid
	}
	return u, nil
}
