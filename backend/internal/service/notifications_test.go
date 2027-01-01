package service

import (
	"errors"
	"fmt"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
	"strings"
	"testing"
	"time"
)

func TestNotify_RollsBackWithAction(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	actor := testutil.User(t, tx)
	recipient := testutil.User(t, tx)

	originalName := actor.DisplayName
	rollbackErr := errors.New("forced rollback")

	err := tx.Transaction(func(actionTx *gorm.DB) error {
		if err := actionTx.Model(&models.User{}).
			Where("id = ?", actor.ID).
			Update("display_name", "Changed inside transaction").Error; err != nil {
			return err
		}

		if err := s.notify(actionTx, models.Notification{
			UserID:  recipient.ID,
			ActorID: &actor.ID,
			Kind:    "reply",
			Text:    "A new reply",
		}); err != nil {
			return err
		}

		var changedActor models.User
		if err := actionTx.First(&changedActor, actor.ID).Error; err != nil {
			return err
		}

		if changedActor.DisplayName != "Changed inside transaction" {
			t.Fatalf("main action was not applied inside transaction")
		}

		var count int64
		if err := actionTx.Model(&models.Notification{}).
			Where("user_id = ?", recipient.ID).
			Count(&count).Error; err != nil {
			return err
		}

		if count != 1 {
			t.Fatalf("notifications inside transaction = %d; want 1", count)
		}

		return rollbackErr
	})

	if !errors.Is(err, rollbackErr) {
		t.Fatalf("transaction error = %v; want forced rollback", err)
	}

	var count int64
	requireNoError(t, tx.Model(&models.Notification{}).
		Where("user_id = ?", recipient.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("notifications after rollback = %d; want 0", count)
	}

	var unchangedActor models.User
	requireNoError(t, tx.First(&unchangedActor, actor.ID).Error)

	if unchangedActor.DisplayName != originalName {
		t.Fatalf(
			"actor name after rollback = %q; want %q",
			unchangedActor.DisplayName,
			originalName,
		)
	}
}

func TestNotify_DeletedAccount(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	actor := testutil.User(t, tx)
	recipient := testutil.User(t, tx)

	requireNoError(t, repository.DeleteUser(tx, recipient.ID, s.Now()))

	requireNoError(t, s.notify(tx, models.Notification{
		UserID:  recipient.ID,
		ActorID: &actor.ID,
		Kind:    "reply",
		Text:    "This notification must not be stored",
	}))

	var count int64
	requireNoError(t, tx.Model(&models.Notification{}).
		Where("user_id = ?", recipient.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("notifications for deleted account = %d; want 0", count)
	}
}
func TestNotify_NonexistentUser(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	const userID uint = 987654

	var userCount int64
	requireNoError(t, db.Unscoped().Model(&models.User{}).
		Where("id = ?", userID).
		Count(&userCount).Error)

	if userCount != 0 {
		t.Fatal("test user must not exist")
	}

	err := db.Transaction(func(tx *gorm.DB) error {
		return s.notify(tx, models.Notification{
			UserID: userID,
			Kind:   "reply",
			Text:   "test",
		})
	})

	requireErrorIs(t, err, ErrNotFound)

	var count int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", userID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("notifications for nonexistent user = %d; want 0", count)
	}
}

func TestNotifications_NewestFirst(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	user := testutil.User(t, db)

	base := time.Date(2026, 12, 29, 10, 0, 0, 0, time.UTC)

	for i, createdAt := range []time.Time{
		base.Add(-time.Hour),
		base,
		base.Add(-2 * time.Hour),
		base,
	} {
		notification := models.Notification{
			UserID:    user.ID,
			Kind:      "reply",
			Text:      fmt.Sprintf("notification %d", i),
			CreatedAt: createdAt,
		}
		requireNoError(t, db.Create(&notification).Error)
	}

	items, total, err := s.Notifications(user.ID, 2, 0)
	requireNoError(t, err)

	if total != 4 {
		t.Fatalf("total = %d; want 4", total)
	}
	if len(items) != 2 {
		t.Fatalf("first page length = %d; want 2", len(items))
	}
	if items[0].Text != "notification 3" || items[1].Text != "notification 1" {
		t.Fatalf("first page order = %q, %q", items[0].Text, items[1].Text)
	}

	secondPage, secondTotal, err := s.Notifications(user.ID, 2, 2)
	requireNoError(t, err)

	if secondTotal != 4 || len(secondPage) != 2 {
		t.Fatalf("second page: total=%d length=%d", secondTotal, len(secondPage))
	}
	if secondPage[0].Text != "notification 0" || secondPage[1].Text != "notification 2" {
		t.Fatalf("second page order = %q, %q", secondPage[0].Text, secondPage[1].Text)
	}
}

func TestNotifications_DeletedActor(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	actor := testutil.User(t, db)
	recipient := testutil.User(t, db)

	requireNoError(t, s.notify(db, models.Notification{
		UserID:  recipient.ID,
		ActorID: &actor.ID,
		Kind:    "reply",
		Text:    "A reply was posted",
	}))

	before, total, err := s.Notifications(recipient.ID, 10, 0)
	requireNoError(t, err)

	if total != 1 || len(before) != 1 || before[0].Actor == nil {
		t.Fatalf("expected one notification with an actor before deletion")
	}

	requireNoError(t, repository.DeleteUser(db, actor.ID, s.Now()))

	after, total, err := s.Notifications(recipient.ID, 10, 0)
	requireNoError(t, err)

	if total != 1 || len(after) != 1 {
		t.Fatalf("notification disappeared after actor deletion")
	}

	if after[0].Actor != nil {
		t.Fatalf("deleted actor must be null; got %+v", after[0].Actor)
	}

	if after[0].Text != "A reply was posted" {
		t.Fatalf("notification text changed: %q", after[0].Text)
	}
}

func TestNotifications_RemovedPost(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	author := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	neighborhood := testutil.Neighborhood(t, db, city)

	post := models.Content{
		Kind:           models.ContentKindPost,
		AuthorID:       author.ID,
		NeighborhoodID: neighborhood.ID,
		Title:          "Removed post title",
		Body:           "Removed post body",
		Status:         models.ContentStatusRemoved,
	}
	requireNoError(t, db.Create(&post).Error)

	requireNoError(t, s.notify(db, models.Notification{
		UserID:         author.ID,
		Kind:           "post_removed",
		ContentID:      &post.ID,
		NeighborhoodID: &neighborhood.ID,
		Text:           "Your post was removed",
	}))

	items, total, err := s.Notifications(author.ID, 10, 0)
	requireNoError(t, err)

	if total != 1 || len(items) != 1 {
		t.Fatalf("expected one notification, got total=%d len=%d", total, len(items))
	}

	if items[0].Post == nil {
		t.Fatal("removed post should remain available in notification")
	}
	if items[0].Post.Kind != models.ContentKindPost ||
		items[0].Post.Text != "Removed post title" {
		t.Fatalf("unexpected post: %+v", items[0].Post)
	}

	if items[0].Place == nil ||
		items[0].Place.CitySlug != city.Slug ||
		items[0].Place.NeighborhoodSlug != neighborhood.Slug {
		t.Fatalf("unexpected place: %+v", items[0].Place)
	}

	requireNoError(t, db.Model(&post).
		Update("status", models.ContentStatusDeleted).Error)

	items, total, err = s.Notifications(author.ID, 10, 0)
	requireNoError(t, err)

	if total != 1 || len(items) != 1 {
		t.Fatalf("notification disappeared after post deletion")
	}
	if items[0].Post != nil {
		t.Fatalf("deleted post must be null; got %+v", items[0].Post)
	}
	if items[0].ContentID == nil || *items[0].ContentID != post.ID {
		t.Fatalf("content ID changed after deletion: %v", items[0].ContentID)
	}
}

func TestUnreadCount(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	user := testutil.User(t, db)
	other := testutil.User(t, db)

	count, err := s.UnreadCount(user.ID)
	requireNoError(t, err)
	if count != 0 {
		t.Fatalf("initial unread count = %d; want 0", count)
	}

	for _, notification := range []models.Notification{
		{UserID: user.ID, Kind: "reply", Text: "unread one"},
		{UserID: user.ID, Kind: "reply", Text: "unread two"},
		{UserID: user.ID, Kind: "reply", Text: "already read", IsRead: true},
		{UserID: other.ID, Kind: "reply", Text: "other user's notification"},
	} {
		requireNoError(t, db.Create(&notification).Error)
	}

	count, err = s.UnreadCount(user.ID)
	requireNoError(t, err)

	if count != 2 {
		t.Fatalf("unread count = %d; want 2", count)
	}

	otherCount, err := s.UnreadCount(other.ID)
	requireNoError(t, err)

	if otherCount != 1 {
		t.Fatalf("other user's unread count = %d; want 1", otherCount)
	}

	_, err = s.UnreadCount(0)
	requireErrorIs(t, err, ErrInvalid)
}

func TestMarkNotificationsRead_OnlyOwn(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	user := testutil.User(t, db)
	other := testutil.User(t, db)

	for _, notification := range []models.Notification{
		{UserID: user.ID, Kind: "reply", Text: "first"},
		{UserID: user.ID, Kind: "reply", Text: "second"},
		{UserID: other.ID, Kind: "reply", Text: "other user's notification"},
	} {
		requireNoError(t, db.Create(&notification).Error)
	}

	requireNoError(t, s.MarkNotificationsRead(user.ID))
	requireNoError(t, s.MarkNotificationsRead(user.ID))

	userUnread, err := s.UnreadCount(user.ID)
	requireNoError(t, err)

	if userUnread != 0 {
		t.Fatalf("user unread count = %d; want 0", userUnread)
	}

	otherUnread, err := s.UnreadCount(other.ID)
	requireNoError(t, err)

	if otherUnread != 1 {
		t.Fatalf("other unread count = %d; want 1", otherUnread)
	}

	items, total, err := s.Notifications(user.ID, 10, 0)
	requireNoError(t, err)

	if total != 2 || len(items) != 2 {
		t.Fatalf("user notifications: total=%d len=%d; want 2", total, len(items))
	}

	for _, item := range items {
		if !item.Read {
			t.Fatalf("notification %d was not marked as read", item.ID)
		}
	}

	otherItems, _, err := s.Notifications(other.ID, 10, 0)
	requireNoError(t, err)

	if len(otherItems) != 1 || otherItems[0].Read {
		t.Fatal("other user's notification was modified")
	}

	requireErrorIs(t, s.MarkNotificationsRead(0), ErrInvalid)
}

func TestDeleteAccount_DeletesNotifications(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	password := "TestPassword123!"
	user, err := s.Register("notifications-delete@example.test", password, "Delete Test")
	requireNoError(t, err)

	other := testutil.User(t, db)

	requireNoError(t, s.notify(db, models.Notification{
		UserID:  user.ID,
		ActorID: &other.ID,
		Kind:    "reply",
		Text:    "Notification received by deleted user",
	}))

	requireNoError(t, s.notify(db, models.Notification{
		UserID:  other.ID,
		ActorID: &user.ID,
		Kind:    "reply",
		Text:    "Notification sent by deleted user",
	}))

	requireNoError(t, s.DeleteAccount(user.ID, password))

	var receivedCount int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", user.ID).
		Count(&receivedCount).Error)

	if receivedCount != 0 {
		t.Fatalf("deleted user's notifications = %d; want 0", receivedCount)
	}

	items, total, err := s.Notifications(other.ID, 10, 0)
	requireNoError(t, err)

	if total != 1 || len(items) != 1 {
		t.Fatalf("other user's notifications: total=%d len=%d; want 1", total, len(items))
	}

	if items[0].Actor != nil {
		t.Fatalf("deleted actor must be null; got %+v", items[0].Actor)
	}

	if items[0].Text != "Notification sent by deleted user" {
		t.Fatalf("other user's notification changed: %q", items[0].Text)
	}
}

func TestNotify_ConcurrentAccountDeletion(t *testing.T) {
	db := testutil.NewDB(t)
	s := New(db)

	sqlDB, err := db.DB()
	requireNoError(t, err)
	sqlDB.SetMaxOpenConns(4)

	recipient := testutil.User(t, db)

	deleteTx := db.Begin()
	requireNoError(t, deleteTx.Error)

	requireNoError(t, repository.LockUserModeration(deleteTx, recipient.ID))

	result := make(chan error, 1)
	started := make(chan struct{})

	go func() {
		result <- db.Transaction(func(tx *gorm.DB) error {
			close(started)
			return s.notify(tx, models.Notification{
				UserID: recipient.ID,
				Kind:   "reply",
				Text:   "Concurrent notification",
			})
		})
	}()

	<-started

	select {
	case err := <-result:
		_ = deleteTx.Rollback()
		t.Fatalf("notification finished while deletion lock was held: %v", err)
	case <-time.After(150 * time.Millisecond):
	}

	if err := repository.DeleteUser(deleteTx, recipient.ID, time.Now()); err != nil {
		_ = deleteTx.Rollback()
		t.Fatalf("delete user: %v", err)
	}

	requireNoError(t, deleteTx.Commit().Error)

	select {
	case err := <-result:
		requireNoError(t, err)
	case <-time.After(5 * time.Second):
		t.Fatal("notification transaction did not finish")
	}

	var count int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", recipient.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("notifications after concurrent deletion = %d; want 0", count)
	}
}

func TestNotify_InvalidInput(t *testing.T) {
	db := testDB(t)
	s := testService(db)
	user := testutil.User(t, db)

	tests := []struct {
		name string
		kind string
		text string
	}{
		{"invalid kind", "unknown", "Valid text"},
		{"empty kind", "", "Valid text"},
		{"text too long", "reply", strings.Repeat("x", 301)},
		{"invalid UTF-8", "reply", string([]byte{0xff})},
		{"NUL byte", "reply", "bad\x00text"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := s.notify(db, models.Notification{
				UserID: user.ID,
				Kind:   tc.kind,
				Text:   tc.text,
			})
			requireErrorIs(t, err, ErrInvalid)
		})
	}

	var count int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", user.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("invalid notifications were saved: %d", count)
	}
}

func TestNotify_ApplicationWithoutText(t *testing.T) {
	db := testDB(t)
	s := testService(db)
	user := testutil.User(t, db)

	for _, kind := range []string{
		"application_approved",
		"application_rejected",
	} {
		requireNoError(t, s.notify(db, models.Notification{
			UserID: user.ID,
			Kind:   kind,
			Text:   "",
		}))
	}

	items, total, err := s.Notifications(user.ID, 10, 0)
	requireNoError(t, err)

	if total != 2 || len(items) != 2 {
		t.Fatalf("total=%d len=%d; want 2", total, len(items))
	}

	if items[0].Kind != "application_rejected" ||
		items[1].Kind != "application_approved" {
		t.Fatalf("unexpected notification kinds: %+v", items)
	}

	for _, item := range items {
		if item.Text != "" {
			t.Fatalf("notification text = %q; want empty", item.Text)
		}
		if item.Read {
			t.Fatalf("notification %d should be unread", item.ID)
		}
	}
}

func TestNotificationExcerpt(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "short text unchanged",
			input: "  Short text  ",
			want:  "  Short text  ",
		},
		{
			name:  "exactly 80 characters",
			input: strings.Repeat("a", 80),
			want:  strings.Repeat("a", 80),
		},
		{
			name:  "long word",
			input: strings.Repeat("a", 100),
			want:  strings.Repeat("a", 80) + "…",
		},
		{
			name:  "whole word boundary",
			input: strings.Repeat("a", 70) + " " + strings.Repeat("b", 20),
			want:  strings.Repeat("a", 70) + "…",
		},
		{
			name:  "persian text",
			input: strings.Repeat("س", 70) + " " + strings.Repeat("م", 20),
			want:  strings.Repeat("س", 70) + "…",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := notificationExcerpt(tc.input)
			if got != tc.want {
				t.Fatalf("got %q; want %q", got, tc.want)
			}
		})
	}
}

func TestNotify_ActorOnlyForReply(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	actor := testutil.User(t, db)
	recipient := testutil.User(t, db)

	requireNoError(t, s.notify(db, models.Notification{
		UserID:  recipient.ID,
		ActorID: &actor.ID,
		Kind:    "reply",
		Text:    "A reply",
	}))

	requireNoError(t, s.notify(db, models.Notification{
		UserID:  recipient.ID,
		ActorID: &actor.ID,
		Kind:    "post_removed",
		Text:    "Post removed",
	}))

	var notifications []models.Notification
	requireNoError(t, db.
		Where("user_id = ?", recipient.ID).
		Order("id ASC").
		Find(&notifications).Error)

	if len(notifications) != 2 {
		t.Fatalf("notifications = %d; want 2", len(notifications))
	}

	if notifications[0].ActorID == nil ||
		*notifications[0].ActorID != actor.ID {
		t.Fatalf("reply actor = %v; want %d", notifications[0].ActorID, actor.ID)
	}

	if notifications[1].ActorID != nil {
		t.Fatalf("non-reply actor must be nil; got %v", *notifications[1].ActorID)
	}
}

func TestNotifications_RemovedPostWithoutTitle(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	author := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	neighborhood := testutil.Neighborhood(t, db, city)

	body := strings.Repeat("a", 70) + " " + strings.Repeat("b", 20)

	post := models.Content{
		Kind:           models.ContentKindNote,
		AuthorID:       author.ID,
		NeighborhoodID: neighborhood.ID,
		Title:          "",
		Body:           body,
		Status:         models.ContentStatusRemoved,
	}
	requireNoError(t, db.Create(&post).Error)

	requireNoError(t, s.notify(db, models.Notification{
		UserID:         author.ID,
		Kind:           "post_removed",
		ContentID:      &post.ID,
		NeighborhoodID: &neighborhood.ID,
		Text:           "Your content was removed",
	}))

	items, total, err := s.Notifications(author.ID, 10, 0)
	requireNoError(t, err)

	if total != 1 || len(items) != 1 {
		t.Fatalf("total=%d len=%d; want 1", total, len(items))
	}

	if items[0].Post == nil {
		t.Fatal("removed content must have post details")
	}

	if items[0].Post.Kind != models.ContentKindNote {
		t.Fatalf("post kind = %q; want note", items[0].Post.Kind)
	}

	want := strings.Repeat("a", 70) + "…"
	if items[0].Post.Text != want {
		t.Fatalf("post text = %q; want %q", items[0].Post.Text, want)
	}
}

func TestNotify_EmptyTextAllowed(t *testing.T) {
	db := testDB(t)
	s := testService(db)
	user := testutil.User(t, db)

	requireNoError(t, s.notify(db, models.Notification{
		UserID: user.ID,
		Kind:   "reply",
		Text:   "",
	}))

	items, total, err := s.Notifications(user.ID, 10, 0)
	requireNoError(t, err)

	if total != 1 || len(items) != 1 {
		t.Fatalf("total=%d len=%d; want 1", total, len(items))
	}

	if items[0].Text != "" {
		t.Fatalf("text = %q; want empty string", items[0].Text)
	}
}

func TestNotifications_OnlyOwn(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	user := testutil.User(t, db)
	other := testutil.User(t, db)

	for _, notification := range []models.Notification{
		{UserID: user.ID, Kind: "reply", Text: "mine one"},
		{UserID: other.ID, Kind: "reply", Text: "other one"},
		{UserID: user.ID, Kind: "reply", Text: "mine two"},
		{UserID: other.ID, Kind: "reply", Text: "other two"},
	} {
		requireNoError(t, db.Create(&notification).Error)
	}

	items, total, err := s.Notifications(user.ID, 10, 0)
	requireNoError(t, err)

	if total != 2 || len(items) != 2 {
		t.Fatalf("total=%d len=%d; want 2", total, len(items))
	}

	for _, item := range items {
		if item.Text != "mine one" && item.Text != "mine two" {
			t.Fatalf("other user's notification leaked: %q", item.Text)
		}
	}

	otherItems, otherTotal, err := s.Notifications(other.ID, 10, 0)
	requireNoError(t, err)

	if otherTotal != 2 || len(otherItems) != 2 {
		t.Fatalf("other total=%d len=%d; want 2", otherTotal, len(otherItems))
	}
}

func TestNotify_PreservesText(t *testing.T) {
	db := testDB(t)
	s := testService(db)
	user := testutil.User(t, db)

	original := "  متن اعلان با فاصله  "

	requireNoError(t, s.notify(db, models.Notification{
		UserID: user.ID,
		Kind:   "reply",
		Text:   original,
	}))

	items, total, err := s.Notifications(user.ID, 10, 0)
	requireNoError(t, err)

	if total != 1 || len(items) != 1 {
		t.Fatalf("total=%d len=%d; want 1", total, len(items))
	}

	if items[0].Text != original {
		t.Fatalf("text = %q; want %q", items[0].Text, original)
	}
}
func TestNotify_NULDoesNotAbortTransaction(t *testing.T) {
	db := testDB(t)
	s := testService(db)
	user := testutil.User(t, db)

	err := db.Transaction(func(tx *gorm.DB) error {
		err := s.notify(tx, models.Notification{
			UserID: user.ID,
			Kind:   "reply",
			Text:   "bad\x00text",
		})

		requireErrorIs(t, err, ErrInvalid)

		return s.notify(tx, models.Notification{
			UserID: user.ID,
			Kind:   "reply",
			Text:   "Valid text",
		})
	})

	requireNoError(t, err)

	var count int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", user.ID).
		Count(&count).Error)

	if count != 1 {
		t.Fatalf("notifications = %d; want 1", count)
	}
}
func TestResolve_NotifiesWriterOnCommentRemoval(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	postAuthor, area := contentPlace(t, db, "open")
	commentAuthor := testutil.User(t, db)
	reporter := testutil.User(t, db)

	post := models.Content{
		Kind:           models.ContentKindPost,
		NeighborhoodID: area.ID,
		Title:          "Original post",
		Body:           "Body",
	}
	requireNoError(t, s.CreateContent(postAuthor.ID, &post))

	comment, err := s.Reply(commentAuthor.ID, post.ID, "Reported comment")
	requireNoError(t, err)

	requireNoError(t, s.Report(reporter.ID, comment.ID, "Spam", ""))

	var report models.Report
	requireNoError(t, db.Where("content_id = ?", comment.ID).
		First(&report).Error)

	requireNoError(t, s.Resolve(owner.ID, report.ID, true))

	var updated models.Content
	requireNoError(t, db.First(&updated, comment.ID).Error)

	if updated.Status != models.ContentStatusRemoved {
		t.Fatalf("comment status = %q, want removed", updated.Status)
	}

	var notifications []models.Notification
	requireNoError(t, db.Where(
		"user_id = ? AND kind = ?",
		commentAuthor.ID, "post_removed",
	).Find(&notifications).Error)

	if len(notifications) != 1 {
		t.Fatalf("writer notifications = %d, want 1", len(notifications))
	}

	n := notifications[0]
	if n.ContentID == nil ||
		*n.ContentID != comment.ID ||
		n.NeighborhoodID == nil ||
		*n.NeighborhoodID != area.ID ||
		n.Text != report.Reason ||
		n.ActorID != nil {
		t.Fatalf("invalid removal notification: %+v", n)
	}

	var leaked int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ? AND kind = ?", commentAuthor.ID, "report_upheld").
		Count(&leaked).Error)

	if leaked != 0 {
		t.Fatalf("report identity leaked through %d notifications", leaked)
	}
}
