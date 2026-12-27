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

// CreateContent creates a new post, review or tip inside one transaction.
// Any caller-supplied ID, author, status or vote metadata is ignored.
func (s *Service) CreateContent(authorID uint, c *models.Content) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, authorID); err != nil {
			return err
		}
		if err := s.ensureOpenCity(tx, c.NeighborhoodID); err != nil {
			return err
		}
		// CreateContent accepts only post, review, tip; photo uses AddPhoto,
		// comment uses Reply, note is reserved for T13.
		switch c.Kind {
		case models.ContentKindPost, models.ContentKindReview, models.ContentKindTip:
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

// AddPhoto creates a photo content item in a city-scoped neighborhood.
func (s *Service) AddPhoto(actorID, neighborhoodID uint, url string) (*models.Content, error) {
	var content *models.Content
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		var neighborhood models.Neighborhood
		if err := tx.First(&neighborhood, neighborhoodID).Error; err != nil {
			return mapDBError(err)
		}
		var city models.City
		if err := tx.First(&city, neighborhood.CityID).Error; err != nil {
			return mapDBError(err)
		}
		if city.Status != statusOpen {
			return ErrNotAllowed
		}
		cityID := neighborhood.CityID
		if err := s.can(tx, actorID, PermNeighborhoodsManage, &cityID); err != nil {
			return err
		}
		photoURL, err := parseHTTPURL(url)
		if err != nil || photoURL == "" {
			return ErrInvalid
		}
		content = &models.Content{
			Kind:           models.ContentKindPhoto,
			AuthorID:       actorID,
			NeighborhoodID: neighborhoodID,
			Title:          "",
			Body:           "",
			URL:            photoURL,
			Status:         models.ContentStatusVisible,
			Upvotes:        0,
			Downvotes:      0,
			Score:          0,
		}
		if err := tx.Create(content).Error; err != nil {
			return mapDBError(err)
		}
		return nil
	})
	return content, err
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
		if strings.TrimSpace(body) == "" {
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
		if content.Kind == models.ContentKindPhoto {
			var neighborhood models.Neighborhood
			if err := tx.First(&neighborhood, content.NeighborhoodID).Error; err != nil {
				return mapDBError(err)
			}
			cityID := neighborhood.CityID
			if err := s.can(tx, actorID, PermNeighborhoodsManage, &cityID); err != nil {
				return err
			}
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

// ListContent returns visible content for a neighborhood, sorted and paginated.
// Locked-city neighborhoods are not readable.
func (s *Service) ListContent(neighborhoodID uint, kind, sortBy string, limit, offset int) ([]models.Content, error) {
	var neighborhood models.Neighborhood
	if err := s.DB.First(&neighborhood, neighborhoodID).Error; err != nil {
		return nil, mapDBError(err)
	}
	if err := s.ensureOpenCity(s.DB, neighborhood.ID); err != nil {
		return nil, err
	}
	if sortBy == "" {
		sortBy = "new"
	}
	if sortBy != "new" && sortBy != "top" && sortBy != "hot" {
		return nil, ErrInvalid
	}
	if offset < 0 {
		return nil, ErrInvalid
	}
	if kind != "" && kind != "all" {
		switch kind {
		case models.ContentKindPost, models.ContentKindReview, models.ContentKindTip,
			models.ContentKindPhoto, models.ContentKindNote, models.ContentKindComment:
		default:
			return nil, ErrInvalid
		}
	}
	contents, err := repository.ListVisibleContent(s.DB, neighborhoodID, kind, sortBy, limit, offset)
	if err != nil {
		return nil, mapDBError(err)
	}
	return contents, nil
}

const (
	defaultUserContentLimit = 20
	maxUserContentLimit     = 100
)

// UserContent is one item of a user's public content list, with the place
// slugs and viewer vote needed to render it.
type UserContent struct {
	Content          models.Content
	CitySlug         string
	NeighborhoodSlug string
	AuthorName       string
	OptionIDs        []uint
	ReplyCount       int
	MyVote           int
}

// ContentByUser returns one page of a user's visible content in open cities,
// newest first. kind is "posts" (non-comment content) or "replies" (comments
// whose root post is still visible). viewerID == 0 means a guest.
func (s *Service) ContentByUser(userID, viewerID uint, kind string, limit, offset int) ([]UserContent, int, error) {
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
	if limit <= 0 {
		limit = defaultUserContentLimit
	}
	if limit > maxUserContentLimit {
		limit = maxUserContentLimit
	}
	if offset < 0 {
		return nil, 0, ErrInvalid
	}

	rows, total, err := repository.ListContentByUser(s.DB, userID, kind, limit, offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	ids := make([]uint, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	options, err := repository.ListContentOptionIDs(s.DB, ids)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	votes, err := repository.ContentVotesByUser(s.DB, viewerID, ids)
	if err != nil {
		return nil, 0, mapDBError(err)
	}

	items := make([]UserContent, 0, len(rows))
	for _, row := range rows {
		optionIDs := options[row.ID]
		if optionIDs == nil {
			optionIDs = []uint{}
		}
		items = append(items, UserContent{
			Content:          row.Content,
			CitySlug:         row.CitySlug,
			NeighborhoodSlug: row.NeighborhoodSlug,
			AuthorName:       row.AuthorName,
			OptionIDs:        optionIDs,
			ReplyCount:       row.ReplyCount,
			MyVote:           votes[row.ID],
		})
	}
	return items, int(total), nil
}

// ContributionCount counts visible content authored by one user in open cities.
func (s *Service) ContributionCount(userID uint) (int, error) {
	count, err := repository.CountOpenCityContentByUser(s.DB, userID)
	if err != nil {
		return 0, mapDBError(err)
	}
	return int(count), nil
}

// Thread returns the root row followed by every descendant comment in
// depth-first pre-order. All statuses are included; non-visible rows are redacted.
func (s *Service) Thread(contentID uint) ([]models.Content, error) {
	var target models.Content
	if err := s.DB.First(&target, contentID).Error; err != nil {
		return nil, mapDBError(err)
	}
	var rootID uint
	if target.Kind == models.ContentKindComment {
		if target.RootID == nil {
			return nil, ErrInvalid
		}
		rootID = *target.RootID
	} else {
		rootID = target.ID
	}
	var root models.Content
	if err := s.DB.First(&root, rootID).Error; err != nil {
		return nil, mapDBError(err)
	}
	if err := s.ensureOpenCity(s.DB, root.NeighborhoodID); err != nil {
		return nil, err
	}
	descendants, err := repository.ThreadDescendants(s.DB, rootID)
	if err != nil {
		return nil, mapDBError(err)
	}
	childrenByParent := make(map[uint][]models.Content)
	for _, c := range descendants {
		if c.ParentID != nil {
			childrenByParent[*c.ParentID] = append(childrenByParent[*c.ParentID], c)
		}
	}
	for parentID, children := range childrenByParent {
		sort.Slice(children, func(i, j int) bool {
			if children[i].Score != children[j].Score {
				return children[i].Score > children[j].Score
			}
			if children[i].CreatedAt.Equal(children[j].CreatedAt) {
				return children[i].ID > children[j].ID
			}
			return children[i].CreatedAt.Before(children[j].CreatedAt)
		})
		childrenByParent[parentID] = children
	}
	result := []models.Content{redactContent(root)}
	var dfs func(parentID uint)
	dfs = func(parentID uint) {
		for _, child := range childrenByParent[parentID] {
			result = append(result, redactContent(child))
			dfs(child.ID)
		}
	}
	dfs(root.ID)
	return result, nil
}

func redactContent(c models.Content) models.Content {
	switch c.Status {
	case models.ContentStatusDeleted:
		c.Title = "[deleted]"
		c.Body = "[deleted]"
		c.URL = ""
	case models.ContentStatusRemoved:
		c.Title = "[removed]"
		c.Body = "[removed]"
		c.URL = ""
	}
	return c
}

// contentRequirements reports the per-kind field rules.
func contentRequirements(kind string) (requireTitle, requireBody, requireURL, titleMustBeEmpty, urlMustBeEmpty bool, ok bool) {
	switch kind {
	case models.ContentKindPost:
		return true, true, false, false, false, true
	case models.ContentKindReview, models.ContentKindTip:
		return false, true, false, false, false, true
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
