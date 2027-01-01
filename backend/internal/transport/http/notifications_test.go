package httpapi

import (
	"net/http"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

func TestNotifications_Guest(t *testing.T) {
	handler, _ := authTest(t)

	for _, tc := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/notifications"},
		{http.MethodPost, "/api/notifications/read"},
	} {
		assertError(
			t,
			send(handler, tc.method, tc.path, "", nil),
			http.StatusUnauthorized,
			"unauthorized",
		)
	}
}
func TestNotifications_List(t *testing.T) {
	handler, svc := authTest(t)

	user := testutil.User(t, svc.DB)
	other := testutil.User(t, svc.DB)
	cookie := userSession(t, svc, user.ID)

	notifications := []models.Notification{
		{UserID: user.ID, Kind: "report_upheld", Text: "First", CreatedAt: testNow.Add(-2 * time.Hour)},
		{UserID: user.ID, Kind: "report_dismissed", Text: "Second", CreatedAt: testNow.Add(-time.Hour)},
		{UserID: user.ID, Kind: "post_removed", Text: "Third", CreatedAt: testNow},
		{UserID: other.ID, Kind: "report_upheld", Text: "Other user", CreatedAt: testNow.Add(time.Hour)},
	}

	if err := svc.DB.Create(&notifications).Error; err != nil {
		t.Fatalf("create notifications: %v", err)
	}

	rec := send(handler, http.MethodGet, "/api/notifications?limit=2&offset=1", "", cookie)
	body := decodeObject(t, rec, http.StatusOK)

	assertKeys(t, body, "items", "total")

	if body["total"] != float64(3) {
		t.Fatalf("total = %v, want 3", body["total"])
	}

	items, ok := body["items"].([]any)
	if !ok || len(items) != 2 {
		t.Fatalf("items = %v, want 2 notifications", body["items"])
	}

	first := items[0].(map[string]any)
	second := items[1].(map[string]any)

	if first["text"] != "Second" || second["text"] != "First" {
		t.Fatalf("wrong order or pagination: %v", items)
	}

	for _, item := range items {
		row := item.(map[string]any)
		if row["text"] == "Other user" {
			t.Fatalf("another user's notification was exposed")
		}
	}
}
func TestNotifications_ReadAll(t *testing.T) {
	handler, svc := authTest(t)

	user := testutil.User(t, svc.DB)
	other := testutil.User(t, svc.DB)
	cookie := userSession(t, svc, user.ID)

	notifications := []models.Notification{
		{UserID: user.ID, Kind: "report_upheld", Text: "First", CreatedAt: testNow},
		{UserID: user.ID, Kind: "report_dismissed", Text: "Second", CreatedAt: testNow},
		{UserID: other.ID, Kind: "report_upheld", Text: "Other", CreatedAt: testNow},
	}

	if err := svc.DB.Create(&notifications).Error; err != nil {
		t.Fatalf("create notifications: %v", err)
	}

	assertDone(t, handler, http.MethodPost, "/api/notifications/read", "", cookie)

	var ownUnread, otherUnread int64

	if err := svc.DB.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", user.ID).
		Count(&ownUnread).Error; err != nil {
		t.Fatalf("count own unread: %v", err)
	}

	if err := svc.DB.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", other.ID).
		Count(&otherUnread).Error; err != nil {
		t.Fatalf("count other unread: %v", err)
	}

	if ownUnread != 0 || otherUnread != 1 {
		t.Fatalf("unread counts: own=%d, other=%d; want 0 and 1", ownUnread, otherUnread)
	}

	assertDone(t, handler, http.MethodPost, "/api/notifications/read", "", cookie)
}
func TestNotifications_UnreadCountInMe(t *testing.T) {
	handler, svc := authTest(t)

	user := testutil.User(t, svc.DB)
	cookie := userSession(t, svc, user.ID)

	notifications := []models.Notification{
		{UserID: user.ID, Kind: "report_upheld", Text: "Unread 1", CreatedAt: testNow},
		{UserID: user.ID, Kind: "report_dismissed", Text: "Unread 2", CreatedAt: testNow},
		{UserID: user.ID, Kind: "post_removed", Text: "Already read", IsRead: true, CreatedAt: testNow},
	}

	if err := svc.DB.Create(&notifications).Error; err != nil {
		t.Fatalf("create notifications: %v", err)
	}

	me := decodeObject(t, send(handler, http.MethodGet, "/api/me", "", cookie), http.StatusOK)
	if me["unread_count"] != float64(2) {
		t.Fatalf("unread_count = %v, want 2", me["unread_count"])
	}

	assertDone(t, handler, http.MethodPost, "/api/notifications/read", "", cookie)

	me = decodeObject(t, send(handler, http.MethodGet, "/api/me", "", cookie), http.StatusOK)
	if me["unread_count"] != float64(0) {
		t.Fatalf("unread_count after mark read = %v, want 0", me["unread_count"])
	}
}
func TestNotifications_Shape(t *testing.T) {
	handler, svc := authTest(t)

	user := testutil.User(t, svc.DB)
	cookie := userSession(t, svc, user.ID)

	empty := decodeObject(t,
		send(handler, http.MethodGet, "/api/notifications", "", cookie),
		http.StatusOK,
	)

	assertKeys(t, empty, "items", "total")

	items, ok := empty["items"].([]any)
	if !ok || len(items) != 0 {
		t.Fatalf("empty items = %v, want []", empty["items"])
	}

	if empty["total"] != float64(0) {
		t.Fatalf("empty total = %v, want 0", empty["total"])
	}

	notification := models.Notification{
		UserID: user.ID,
		Kind:   "report_dismissed",
		Text:   "Reported post",
	}
	if err := svc.DB.Create(&notification).Error; err != nil {
		t.Fatal(err)
	}

	body := decodeObject(t,
		send(handler, http.MethodGet, "/api/notifications", "", cookie),
		http.StatusOK,
	)

	items, ok = body["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("items = %v, want one notification", body["items"])
	}

	item, ok := items[0].(map[string]any)
	if !ok {
		t.Fatalf("notification is not an object: %v", items[0])
	}

	assertKeys(t, item,
		"id", "kind", "read", "created_at",
		"actor", "content_id", "place", "text", "post",
	)

	if item["kind"] != "report_dismissed" ||
		item["read"] != false ||
		item["text"] != "Reported post" ||
		item["actor"] != nil ||
		item["content_id"] != nil ||
		item["place"] != nil ||
		item["post"] != nil {
		t.Fatalf("unexpected notification shape: %v", item)
	}

	if item["id"] == nil || item["created_at"] == nil {
		t.Fatalf("missing id or created_at: %v", item)
	}
}
func TestNotifications_BannedUser(t *testing.T) {
	handler, svc := authTest(t)

	owner := testutil.Owner(t, svc.DB)
	user := testutil.User(t, svc.DB)
	cookie := userSession(t, svc, user.ID)

	_, err := svc.Ban(owner.ID, user.ID, "Test ban")
	if err != nil {
		t.Fatal(err)
	}

	notification := models.Notification{
		UserID: user.ID,
		Kind:   "report_upheld",
		Text:   "Reported content",
	}
	if err := svc.DB.Create(&notification).Error; err != nil {
		t.Fatal(err)
	}

	body := decodeObject(t,
		send(handler, http.MethodGet, "/api/notifications", "", cookie),
		http.StatusOK,
	)

	items, ok := body["items"].([]any)
	if !ok || len(items) != 1 {
		t.Fatalf("banned user's notifications = %v, want 1", body["items"])
	}

	assertDone(t, handler, http.MethodPost, "/api/notifications/read", "", cookie)

	var unread int64
	if err := svc.DB.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", user.ID).
		Count(&unread).Error; err != nil {
		t.Fatal(err)
	}

	if unread != 0 {
		t.Fatalf("unread notifications = %d, want 0", unread)
	}
}
