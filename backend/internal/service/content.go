package service

import (
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const maxBodyLen = 10000

// ReviewDraft is what a person writes in a review. At least one of the three is
// filled.
type ReviewDraft struct {
	Body     string
	Aspects  []AspectStars
	ImageIDs []uint
}

// reviewBody checks the text of a review. Only spaces and lines count as no
// text. Otherwise it stays exactly as the person wrote it.
func reviewBody(body string) (string, error) {
	if !validText(body) || utf8.RuneCountInString(body) > maxBodyLen {
		return "", ErrInvalid
	}
	if strings.TrimSpace(body) == "" {
		return "", nil
	}
	return body, nil
}

// lockDraftAspects locks the aspects of a draft. It runs before the lock on the
// neighborhood, because an admin who switches an aspect off locks the aspect
// first and the neighborhoods after it.
func lockDraftAspects(tx *gorm.DB, ratings []AspectStars) error {
	ids := make([]uint, 0, len(ratings))
	for _, rating := range ratings {
		if rating.AspectID == 0 || rating.AspectID > math.MaxInt64 {
			return ErrInvalid
		}
		ids = append(ids, rating.AspectID)
	}
	_, err := repository.ShareAspects(tx, ids)
	return mapDBError(err)
}

// CreateReview publishes a review. A person can write many for one neighborhood.
// With stars, it changes the scores there.
func (s *Service) CreateReview(authorID, neighborhoodID uint, draft ReviewDraft) (*models.Content, error) {
	var review *models.Content
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		// A ban at the same moment waits, and then finds this review.
		if err := repository.LockUserModeration(tx, authorID); err != nil {
			return mapDBError(err)
		}
		if err := s.ensureCanWrite(tx, authorID); err != nil {
			return err
		}
		if err := s.ensureOpenCity(tx, neighborhoodID); err != nil {
			return err
		}
		body, err := reviewBody(draft.Body)
		if err != nil {
			return err
		}
		if body == "" && len(draft.Aspects) == 0 && len(draft.ImageIDs) == 0 {
			return ErrInvalid
		}
		if err := lockDraftAspects(tx, draft.Aspects); err != nil {
			return err
		}
		if err := repository.LockNeighborhoodForScore(tx, neighborhoodID); err != nil {
			return mapDBError(err)
		}

		now := s.Now()
		review = &models.Content{
			Kind:           models.ContentKindReview,
			AuthorID:       authorID,
			NeighborhoodID: neighborhoodID,
			Body:           body,
			Status:         models.ContentStatusVisible,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
		if err := tx.Create(review).Error; err != nil {
			return mapDBError(err)
		}
		if err := s.setReviewAspects(tx, review.ID, draft.Aspects); err != nil {
			return err
		}
		if err := s.setReviewImages(tx, authorID, review.ID, draft.ImageIDs); err != nil {
			return err
		}
		if len(draft.Aspects) == 0 {
			return nil
		}
		return s.recalculate(tx, neighborhoodID)
	})
	if err != nil {
		return nil, err
	}
	return review, nil
}

// Reply creates a comment reply to a parent content item.
func (s *Service) Reply(authorID, parentID uint, body string) (*models.Content, error) {
	var content *models.Content
	err := s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, authorID); err != nil {
			return err
		}
		var parent models.Content
		// The lock keeps the parent there: an anonymous review can be deleted for
		// good together with the account of its author.
		if err := tx.Clauses(clause.Locking{Strength: "KEY SHARE"}).First(&parent, parentID).Error; err != nil {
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

// lockContent locks a content item until the transaction ends. Before a review it
// locks the neighborhood, because what happens to a review can change the scores.
func lockContent(tx *gorm.DB, contentID uint) (models.Content, error) {
	// The kind and the neighborhood of a content item never change.
	content, err := repository.GetReportContent(tx, contentID)
	if err != nil {
		return content, mapDBError(err)
	}
	if content.Kind == models.ContentKindReview {
		if err := repository.LockNeighborhoodForScore(tx, content.NeighborhoodID); err != nil {
			return content, mapDBError(err)
		}
	}
	content, err = repository.GetModerationContentForUpdate(tx, contentID)
	return content, mapDBError(err)
}

// lockOwnContent is lockContent for something that its author wants to change.
func (s *Service) lockOwnContent(tx *gorm.DB, actorID, contentID uint) (models.Content, error) {
	content, err := lockContent(tx, contentID)
	if err != nil {
		return content, err
	}
	if content.AuthorID != actorID {
		return content, ErrNotAllowed
	}
	if err := s.ensureOpenCity(tx, content.NeighborhoodID); err != nil {
		return content, err
	}
	if content.Status != models.ContentStatusVisible {
		return content, ErrNotAllowed
	}
	return content, nil
}

// saveBody stores an edited text.
func (s *Service) saveBody(tx *gorm.DB, contentID uint, body string) error {
	now := s.Now()
	return mapDBError(tx.Model(&models.Content{}).Where("id = ?", contentID).
		UpdateColumns(map[string]any{"body": body, "edited_at": now, "updated_at": now}).Error)
}

// EditReview replaces the text, the stars and the images of a visible review of
// the actor. An older review keeps its title, which counts as text.
func (s *Service) EditReview(actorID, contentID uint, draft ReviewDraft) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		// A ban at the same moment waits, and then finds the new stars.
		if err := repository.LockUserModeration(tx, actorID); err != nil {
			return mapDBError(err)
		}
		if err := s.ensureCanWrite(tx, actorID); err != nil {
			return err
		}
		if err := lockDraftAspects(tx, draft.Aspects); err != nil {
			return err
		}
		review, err := s.lockOwnContent(tx, actorID, contentID)
		if err != nil {
			return err
		}
		if review.Kind != models.ContentKindReview {
			return ErrInvalid
		}
		body, err := reviewBody(draft.Body)
		if err != nil {
			return err
		}
		if body == "" && review.Title == "" && len(draft.Aspects) == 0 && len(draft.ImageIDs) == 0 {
			return ErrInvalid
		}

		rated, err := repository.HasStars(tx, contentID)
		if err != nil {
			return mapDBError(err)
		}
		if err := s.saveBody(tx, contentID, body); err != nil {
			return err
		}
		if err := s.setReviewAspects(tx, contentID, draft.Aspects); err != nil {
			return err
		}
		if err := s.setReviewImages(tx, actorID, contentID, draft.ImageIDs); err != nil {
			return err
		}
		if !rated && len(draft.Aspects) == 0 {
			return nil
		}
		return s.recalculate(tx, review.NeighborhoodID)
	})
}

// EditComment replaces the text of a visible comment of the actor.
func (s *Service) EditComment(actorID, contentID uint, body string) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := s.ensureCanWrite(tx, actorID); err != nil {
			return err
		}
		comment, err := s.lockOwnContent(tx, actorID, contentID)
		if err != nil {
			return err
		}
		body, err := reviewBody(body)
		if err != nil {
			return err
		}
		if comment.Kind != models.ContentKindComment || body == "" {
			return ErrInvalid
		}
		return s.saveBody(tx, contentID, body)
	})
}

// Delete empties a visible content item owned by the actor. The row stays,
// because replies can be under it. A review loses its stars and images.
func (s *Service) Delete(actorID, contentID uint) error {
	return s.DB.Transaction(func(tx *gorm.DB) error {
		if err := repository.LockUserModeration(tx, actorID); err != nil {
			return mapDBError(err)
		}
		if err := s.ensureCanWrite(tx, actorID); err != nil {
			return err
		}
		content, err := s.lockOwnContent(tx, actorID, contentID)
		if err != nil {
			return err
		}
		rated, err := repository.HasStars(tx, contentID)
		if err != nil {
			return mapDBError(err)
		}
		// UpdateColumns keeps s.Now() as the time; edited_at does not change.
		if err := tx.Model(&models.Content{}).Where("id = ?", contentID).UpdateColumns(map[string]any{
			"status": models.ContentStatusDeleted, "title": "", "body": "", "updated_at": s.Now(),
		}).Error; err != nil {
			return mapDBError(err)
		}
		if !rated {
			return mapDBError(repository.DeleteReviewParts(tx, contentID))
		}
		// The author gets a new trust too, so lock them while the stars are there.
		if err := lockForScores(tx, []uint{content.NeighborhoodID}); err != nil {
			return err
		}
		if err := repository.DeleteReviewParts(tx, contentID); err != nil {
			return mapDBError(err)
		}
		return s.recalculate(tx, content.NeighborhoodID)
	})
}

const (
	defaultContentLimit = 20
	maxContentLimit     = 100
)

// ContentItem is one content item with what a reader needs around it: the place
// slugs, the author name, the stars, the images and the vote of the viewer.
// The author ID is 0 when the item is hidden, when that account is deleted, and
// for everybody but the author when the review is anonymous.
type ContentItem struct {
	Content          models.Content
	CitySlug         string
	NeighborhoodSlug string
	AuthorName       string
	Aspects          []repository.AspectRatingRow
	Images           []ReviewImage
	ReplyCount       int
	MyVote           int
}

// ReviewImage is an image of a review, with the address where a browser finds it.
type ReviewImage struct {
	ID  uint
	URL string
}

// ContentQuery says which reviews of a neighborhood to list.
type ContentQuery struct {
	// Aspect is the key of an aspect that the reviews must rate. Empty means
	// every review.
	Aspect string
	// Sort is hot, new or top. Empty means hot.
	Sort string
	// Search matches part of the title, the body or the name of an author who is
	// not anonymous.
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
	c.AuthorID, c.Title, c.Body = 0, "", ""
	return ContentItem{
		Content:          c,
		CitySlug:         row.CitySlug,
		NeighborhoodSlug: row.NeighborhoodSlug,
		ReplyCount:       row.ReplyCount,
	}
}

// contentItems adds the stars, the images and the votes of the viewer to rows.
// It redacts hidden ones, and hides who wrote an anonymous review.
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
	aspects, err := repository.ListReviewAspects(s.DB, ids)
	if err != nil {
		return nil, mapDBError(err)
	}
	images, err := repository.ListReviewImages(s.DB, ids)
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
		if row.AuthorDeleted || (row.IsAnonymous && row.AuthorID != viewerID) {
			row.AuthorID, row.AuthorName = 0, ""
		}
		item := ContentItem{
			Content:          row.Content,
			CitySlug:         row.CitySlug,
			NeighborhoodSlug: row.NeighborhoodSlug,
			AuthorName:       row.AuthorName,
			Aspects:          aspects[row.ID],
			ReplyCount:       row.ReplyCount,
			MyVote:           votes[row.ID],
		}
		for _, image := range images[row.ID] {
			item.Images = append(item.Images, ReviewImage{ID: image.ID, URL: imageURL(image)})
		}
		items = append(items, item)
	}
	return items, nil
}

// ListContent returns one page of the reviews in a neighborhood and the total
// number of them. Without an aspect and a search, hidden reviews are included
// while they have visible replies. An aspect that does not exist finds nothing.
// Locked-city neighborhoods are not readable.
func (s *Service) ListContent(neighborhoodID, viewerID uint, q ContentQuery) ([]ContentItem, int, error) {
	if err := s.ensureOpenCity(s.DB, neighborhoodID); err != nil {
		return nil, 0, err
	}
	switch q.Sort {
	case "":
		q.Sort = "hot"
	case "hot", "new", "top":
	default:
		return nil, 0, ErrInvalid
	}
	if q.Offset < 0 || !validText(q.Search) || !validText(q.Aspect) {
		return nil, 0, ErrInvalid
	}
	rows, total, err := repository.ListReviews(
		s.DB, neighborhoodID, q.Aspect, strings.TrimSpace(q.Search), q.Sort, pageLimit(q.Limit), q.Offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	items, err := s.contentItems(rows, viewerID)
	return items, int(total), err
}

// AdminContentQuery says which content an admin wants to see.
type AdminContentQuery struct {
	Kind, Status, City, Search string
	// Aspect is the key of an aspect that a review must rate.
	Aspect        string
	Limit, Offset int
}

// AdminContents returns one page of the content in the cities where actor has
// content.moderate, and the total number of matching rows. Deleted content is
// excluded; removed content stays readable for the admin. The author of an
// anonymous review stays hidden from admins too.
func (s *Service) AdminContents(actorID uint, q AdminContentQuery) ([]ContentItem, int, error) {
	scope, err := s.scopeOf(actorID, PermContentModerate)
	if err != nil {
		return nil, 0, err
	}
	switch q.Kind {
	case "", models.ContentKindReview, models.ContentKindComment:
	default:
		return nil, 0, ErrInvalid
	}
	switch q.Status {
	case "", models.ContentStatusVisible, models.ContentStatusRemoved:
	default:
		return nil, 0, ErrInvalid
	}
	if q.Offset < 0 || !validText(q.Search) || !validText(q.City) || !validText(q.Aspect) {
		return nil, 0, ErrInvalid
	}

	rows, total, err := repository.ListAdminContent(s.DB, repository.AdminContentFilter{
		Scope:  scope,
		Kind:   q.Kind,
		Aspect: q.Aspect,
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
// keeps its text, and its author unless it is anonymous. Missing or deleted content gives ErrNotFound.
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

// Content returns one visible review or comment. Hidden content and content in a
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

// Neighbor is a review beside another one. Without a title, Title is the start of
// its text, or else the name of the neighborhood.
type Neighbor struct {
	ID    uint
	Title string
}

// Neighbors returns the reviews before and after a visible review in its
// neighborhood, in the order from new to old. Either can be nil.
func (s *Service) Neighbors(contentID uint) (previous, next *Neighbor, err error) {
	row, err := repository.GetOpenContent(s.DB, contentID)
	if err != nil {
		return nil, nil, mapDBError(err)
	}
	if row.Kind == models.ContentKindComment {
		return nil, nil, ErrNotFound
	}
	before, after, err := repository.ListContentNeighbors(s.DB, row.Content)
	if err != nil {
		return nil, nil, mapDBError(err)
	}
	return newNeighbor(before), newNeighbor(after), nil
}

func newNeighbor(review *models.Content) *Neighbor {
	if review == nil {
		return nil
	}
	return &Neighbor{ID: review.ID, Title: contentLabel(review.Title, review.Body, review.Neighborhood.Name)}
}

// ContentByUser returns one page of a user's visible content in open cities,
// newest first. kind is "posts" (reviews) or "replies" (comments whose review is
// still visible). viewerID == 0 means a guest. Only the user finds their own
// anonymous reviews there.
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

	rows, total, err := repository.ListContentByUser(s.DB, userID, kind, viewerID == userID, pageLimit(limit), offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}
	items, err := s.contentItems(rows, viewerID)
	return items, int(total), err
}

// ContributionCount counts visible content authored by one user in open cities,
// without the anonymous reviews.
func (s *Service) ContributionCount(userID uint) (int, error) {
	count, err := repository.CountOpenCityContentByUser(s.DB, userID)
	if err != nil {
		return 0, mapDBError(err)
	}
	return int(count), nil
}

// Thread returns the replies under a review in depth-first order: the highest
// score first, then the oldest. The review may be hidden, because its replies stay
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
