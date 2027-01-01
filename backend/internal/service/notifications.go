package service

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"gorm.io/gorm"
)

type NotificationActor struct {
	ID          uint   `json:"id"`
	DisplayName string `json:"display_name"`
}

type NotificationPlace struct {
	CitySlug         string `json:"city_slug"`
	NeighborhoodSlug string `json:"neighborhood_slug"`
}

type NotificationPost struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

type NotificationItem struct {
	ID        uint               `json:"id"`
	Kind      string             `json:"kind"`
	Read      bool               `json:"read"`
	CreatedAt time.Time          `json:"created_at"`
	Actor     *NotificationActor `json:"actor"`
	ContentID *uint              `json:"content_id"`
	Place     *NotificationPlace `json:"place"`
	Text      string             `json:"text"`
	Post      *NotificationPost  `json:"post"`
}

func (s *Service) notify(tx *gorm.DB, notification models.Notification) error {
	if tx == nil || notification.UserID == 0 {
		return ErrInvalid
	}

	if !validText(notification.Text) {
		return ErrInvalid
	}

	if utf8.RuneCountInString(notification.Text) > 300 {
		return ErrInvalid
	}

	switch notification.Kind {
	case "reply",
		"post_removed",
		"report_upheld",
		"report_dismissed",
		"donation_deleted",
		"cat_changed",
		"cat_hidden",
		"cat_leaving",
		"application_approved",
		"application_rejected":
	default:
		return ErrInvalid
	}
	if notification.Kind != "reply" {
		notification.ActorID = nil
	}
	if err := repository.LockUserModeration(tx, notification.UserID); err != nil {
		return mapDBError(err)
	}

	var recipient models.User
	if err := tx.Unscoped().First(&recipient, notification.UserID).Error; err != nil {
		return mapDBError(err)
	}
	if recipient.DeletedAt.Valid {
		return nil
	}

	notification.ID = 0
	notification.IsRead = false
	notification.CreatedAt = s.Now()

	return mapDBError(repository.CreateNotification(tx, &notification))
}

func (s *Service) Notifications(userID uint, limit, offset int) ([]NotificationItem, int, error) {
	if userID == 0 || offset < 0 {
		return nil, 0, ErrInvalid
	}

	rows, err := repository.ListNotifications(s.DB, userID, pageLimit(limit), offset)
	if err != nil {
		return nil, 0, mapDBError(err)
	}

	total, err := repository.CountNotifications(s.DB, userID)
	if err != nil {
		return nil, 0, mapDBError(err)
	}

	actorIDs := make([]uint, 0, len(rows))
	contentIDs := make([]uint, 0, len(rows))
	neighborhoodIDs := make([]uint, 0, len(rows))

	for _, row := range rows {
		if row.ActorID != nil {
			actorIDs = append(actorIDs, *row.ActorID)
		}
		if row.Kind == "post_removed" && row.ContentID != nil {
			contentIDs = append(contentIDs, *row.ContentID)
		}
		if row.NeighborhoodID != nil {
			neighborhoodIDs = append(neighborhoodIDs, *row.NeighborhoodID)
		}
	}

	actors, err := repository.NotificationActors(s.DB, actorIDs)
	if err != nil {
		return nil, 0, mapDBError(err)
	}

	contents, err := repository.NotificationContents(s.DB, contentIDs)
	if err != nil {
		return nil, 0, mapDBError(err)
	}

	neighborhoods, err := repository.NotificationNeighborhoods(s.DB, neighborhoodIDs)
	if err != nil {
		return nil, 0, mapDBError(err)
	}

	items := make([]NotificationItem, 0, len(rows))

	for _, row := range rows {
		item := NotificationItem{
			ID:        row.ID,
			Kind:      row.Kind,
			Read:      row.IsRead,
			CreatedAt: row.CreatedAt,
			ContentID: row.ContentID,
			Text:      row.Text,
		}

		if row.ActorID != nil {
			if actor, ok := actors[*row.ActorID]; ok {
				item.Actor = &NotificationActor{
					ID:          actor.ID,
					DisplayName: actor.DisplayName,
				}
			}
		}

		if row.NeighborhoodID != nil {
			if neighborhood, ok := neighborhoods[*row.NeighborhoodID]; ok {
				item.Place = &NotificationPlace{
					CitySlug:         neighborhood.City.Slug,
					NeighborhoodSlug: neighborhood.Slug,
				}
			}
		}

		if row.Kind == "post_removed" && row.ContentID != nil {
			if content, ok := contents[*row.ContentID]; ok {
				item.Post = &NotificationPost{
					Kind: content.Kind,
					Text: contentLabel(content.Title, content.Body, content.Neighborhood.Name),
				}
			}
		}

		items = append(items, item)
	}

	return items, int(total), nil
}

// contentLabel names a content item: by its title, by the start of its text, or
// by its neighborhood when it has only stars or images.
func contentLabel(title, body, neighborhood string) string {
	if title != "" {
		return title
	}
	if body = strings.TrimSpace(body); body != "" {
		return notificationExcerpt(body)
	}
	return neighborhood
}

func notificationExcerpt(value string) string {
	runes := []rune(value)
	if len(runes) <= 80 {
		return value
	}

	prefix := runes[:81]
	cut := len(prefix)

	for i := len(prefix) - 1; i >= 0; i-- {
		if unicode.IsSpace(prefix[i]) {
			cut = i
			for cut > 0 && unicode.IsSpace(prefix[cut-1]) {
				cut--
			}
			break
		}
	}

	if cut > 80 {
		cut = 80
	}

	return string(prefix[:cut]) + "…"
}

func (s *Service) UnreadCount(userID uint) (int, error) {
	if userID == 0 {
		return 0, ErrInvalid
	}

	count, err := repository.CountUnreadNotifications(s.DB, userID)
	if err != nil {
		return 0, mapDBError(err)
	}

	return int(count), nil
}

func (s *Service) MarkNotificationsRead(userID uint) error {
	if userID == 0 {
		return ErrInvalid
	}

	return mapDBError(repository.MarkAllNotificationsRead(s.DB, userID))
}
