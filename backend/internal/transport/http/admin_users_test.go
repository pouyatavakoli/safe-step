package httpapi

import (
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

var adminUserKeys = []string{
	"id", "display_name", "bio", "post_karma", "comment_karma", "contribution_count",
	"created_at", "role", "ban",
}

func userBanPath(id uint) string { return fmt.Sprintf("/api/admin/users/%d/ban", id) }

// adminUsersPage loads a page of admin users and checks its envelope and item shape.
func adminUsersPage(t *testing.T, handler http.Handler, query string, cookie *http.Cookie) ([]map[string]any, float64) {
	t.Helper()
	body := decodeObject(t, send(handler, http.MethodGet, "/api/admin/users"+query, "", cookie), http.StatusOK)
	assertKeys(t, body, "items", "total")
	rawItems, ok := body["items"].([]any)
	if !ok {
		t.Fatalf("items is not an array: %v", body)
	}
	rows := make([]map[string]any, len(rawItems))
	for i, raw := range rawItems {
		row, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("item %d is not an object: %v", i, raw)
		}
		assertKeys(t, row, adminUserKeys...)
		switch row["role"] {
		case "user", "admin", "owner":
		default:
			t.Fatalf("unexpected role %v", row["role"])
		}
		if row["ban"] != nil {
			ban, ok := row["ban"].(map[string]any)
			if !ok {
				t.Fatalf("ban is not an object: %v", row["ban"])
			}
			assertKeys(t, ban, "id", "reason", "starts_at", "ends_at")
		}
		rows[i] = row
	}
	total, ok := body["total"].(float64)
	if !ok {
		t.Fatalf("total is not a number: %v", body["total"])
	}
	return rows, total
}

func assertUserIDs(t *testing.T, rows []map[string]any, total float64, want ...models.User) {
	t.Helper()
	got := make([]uint, len(rows))
	wantIDs := make([]uint, len(want))
	for i, row := range rows {
		got[i] = uint(row["id"].(float64))
	}
	for i, user := range want {
		wantIDs[i] = user.ID
	}
	if fmt.Sprint(got) != fmt.Sprint(wantIDs) || total != float64(len(want)) {
		t.Fatalf("admin users = %v of %v, want %v", got, total, wantIDs)
	}
}

// banFixture stores a ban with timestamps relative to the fixed test clock.
func banFixture(t *testing.T, svc *service.Service, userID, issuerID uint, endsAt, liftedAt *time.Time) models.Ban {
	t.Helper()
	ban := models.Ban{
		UserID: userID, IssuedByID: issuerID, Reason: "Earlier rule break",
		StartsAt: testNow.Add(-72 * time.Hour), EndsAt: endsAt, LiftedAt: liftedAt,
	}
	if err := svc.DB.Create(&ban).Error; err != nil {
		t.Fatalf("create ban fixture: %v", err)
	}
	return ban
}

func banDuration(t *testing.T, ban map[string]any) time.Duration {
	t.Helper()
	startRaw, ok := ban["starts_at"].(string)
	if !ok {
		t.Fatalf("starts_at = %v", ban["starts_at"])
	}
	start, err := time.Parse(time.RFC3339Nano, startRaw)
	if err != nil {
		t.Fatalf("starts_at = %v: %v", startRaw, err)
	}
	endRaw, ok := ban["ends_at"].(string)
	if !ok {
		t.Fatalf("ends_at = %v, want string", ban["ends_at"])
	}
	end, err := time.Parse(time.RFC3339Nano, endRaw)
	if err != nil {
		t.Fatalf("ends_at = %v: %v", endRaw, err)
	}
	return end.Sub(start)
}

func TestAdminUsers_FilterBanned(t *testing.T) {
	p := adminTest(t)
	permanent := testutil.User(t, p.svc.DB)
	timed := testutil.User(t, p.svc.DB)
	expired := testutil.User(t, p.svc.DB)
	lifted := testutil.User(t, p.svc.DB)
	ordinary := testutil.User(t, p.svc.DB)

	permBan := banFixture(t, p.svc, permanent.ID, p.owner.ID, nil, nil)
	future := testNow.Add(12 * time.Hour)
	banFixture(t, p.svc, timed.ID, p.owner.ID, &future, nil)
	past := testNow.Add(-time.Hour)
	banFixture(t, p.svc, expired.ID, p.owner.ID, &past, nil)
	liftedAt := testNow.Add(-2 * time.Hour)
	later := testNow.Add(24 * time.Hour)
	banFixture(t, p.svc, lifted.ID, p.owner.ID, &later, &liftedAt)

	viewer := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermUsersView, GrantedByID: p.owner.ID,
	})
	viewerCookie := userSession(t, p.svc, viewer.ID)
	for _, cookie := range []*http.Cookie{p.ownerCookie, viewerCookie} {
		rows, total := adminUsersPage(t, p.handler, "?status=banned", cookie)
		assertUserIDs(t, rows, total, permanent, timed)
		firstBan := rows[0]["ban"].(map[string]any)
		if firstBan["id"] != float64(permBan.ID) || firstBan["ends_at"] != nil || firstBan["reason"] != permBan.Reason {
			t.Fatalf("permanent ban = %v", firstBan)
		}
		secondBan := rows[1]["ban"].(map[string]any)
		parsedEnd, err := time.Parse(time.RFC3339Nano, secondBan["ends_at"].(string))
		if err != nil || !parsedEnd.Equal(future) {
			t.Fatalf("timed ban ends_at = %v (%v), want %v", secondBan["ends_at"], err, future)
		}
	}

	// Without a status filter every non-deleted user comes back, with ban set only on active bans.
	wantAll := []models.User{p.owner, p.writer, p.reporter, permanent, timed, expired, lifted, ordinary, viewer}
	sort.Slice(wantAll, func(i, j int) bool { return wantAll[i].ID < wantAll[j].ID })
	rows, total := adminUsersPage(t, p.handler, "", p.ownerCookie)
	assertUserIDs(t, rows, total, wantAll...)
	for _, row := range rows {
		id := uint(row["id"].(float64))
		if (row["ban"] != nil) != (id == permanent.ID || id == timed.ID) {
			t.Fatalf("user %d ban = %v", id, row["ban"])
		}
	}
}

func TestAdminUsers_FilterAdmins(t *testing.T) {
	p := adminTest(t)
	plainAdmin := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermUsersView, GrantedByID: p.owner.ID,
	})
	removedAdmin := testutil.Admin(t, p.svc.DB)
	if err := p.svc.DB.Model(&removedAdmin).Updates(map[string]any{
		"is_admin": false, "removed_at": testNow,
	}).Error; err != nil {
		t.Fatalf("remove admin: %v", err)
	}
	bannedAdmin := testutil.Admin(t, p.svc.DB)
	testutil.Ban(t, p.svc.DB, bannedAdmin, nil)

	// Like the sample view, owner and active admins count as admins; a banned
	// admin keeps the admin role, while a removed admin becomes an ordinary user.
	rows, total := adminUsersPage(t, p.handler, "?status=admins", p.ownerCookie)
	assertUserIDs(t, rows, total, p.owner, plainAdmin, bannedAdmin)
	if rows[0]["role"] != "owner" || rows[1]["role"] != "admin" || rows[2]["role"] != "admin" {
		t.Fatalf("roles = %v, %v, %v", rows[0]["role"], rows[1]["role"], rows[2]["role"])
	}
	if rows[2]["ban"] == nil {
		t.Fatal("banned admin must still show their active ban")
	}

	// Removed admin appears as an ordinary user when status is omitted.
	all, totalAll := adminUsersPage(t, p.handler, "", p.ownerCookie)
	assertUserIDs(t, all, totalAll, p.owner, p.writer, p.reporter, plainAdmin, removedAdmin, bannedAdmin)
	if all[4]["role"] != "user" || all[0]["role"] != "owner" {
		t.Fatalf("roles without filter = %v, %v", all[0]["role"], all[4]["role"])
	}
}

func TestAdminUsers_Search(t *testing.T) {
	p := adminTest(t)
	first, second, other := p.writer, p.reporter, testutil.User(t, p.svc.DB)
	if err := p.svc.DB.Model(&first).Update("display_name", "100% Mina North").Error; err != nil {
		t.Fatalf("rename first: %v", err)
	}
	if err := p.svc.DB.Model(&second).Update("display_name", "mina South").Error; err != nil {
		t.Fatalf("rename second: %v", err)
	}
	if err := p.svc.DB.Model(&other).Updates(map[string]any{
		"display_name": "Arash", "email": "mina-only-in-email@example.test",
	}).Error; err != nil {
		t.Fatalf("rename other: %v", err)
	}

	rows, total := adminUsersPage(t, p.handler, "?query=MINA", p.ownerCookie)
	assertUserIDs(t, rows, total, first, second)
	rows, total = adminUsersPage(t, p.handler, "?query=%20mina%20", p.ownerCookie)
	assertUserIDs(t, rows, total, first, second)
	rows, total = adminUsersPage(t, p.handler, "?query=mInA+nOrTh", p.ownerCookie)
	assertUserIDs(t, rows, total, first)
	rows, total = adminUsersPage(t, p.handler, "?query=south", p.ownerCookie)
	assertUserIDs(t, rows, total, second)

	// SQL wildcards in the query match literally.
	rows, total = adminUsersPage(t, p.handler, "?query="+url.QueryEscape("100%"), p.ownerCookie)
	assertUserIDs(t, rows, total, first)
	rows, total = adminUsersPage(t, p.handler, "?query=%25", p.ownerCookie)
	assertUserIDs(t, rows, total, first)

	rows, total = adminUsersPage(t, p.handler, "?query=no-such-person-anywhere", p.ownerCookie)
	if len(rows) != 0 || total != 0 {
		t.Fatalf("empty search = %v of %v", rows, total)
	}

	for _, bad := range []string{"?status=", "?status=unknown", "?status=deleted", "?status=BANNED", "?query=%00"} {
		assertError(t, send(p.handler, http.MethodGet, "/api/admin/users"+bad, "", p.ownerCookie),
			http.StatusBadRequest, "invalid")
	}
}

func TestAdminUsers_NoPermission(t *testing.T) {
	p := adminTest(t)
	bannedViewer := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermUsersView, GrantedByID: p.owner.ID,
	})
	testutil.Ban(t, p.svc.DB, bannedViewer, nil)
	cityViewer := p.admin(t, &p.ashford.CityID, service.PermUsersView)
	banOnlyAdmin := p.admin(t, nil, service.PermUsersBan)

	for name, cookie := range map[string]*http.Cookie{
		"ordinary user":      userSession(t, p.svc, p.writer.ID),
		"users.ban only":     banOnlyAdmin,
		"banned viewer":      userSession(t, p.svc, bannedViewer.ID),
		"city-scoped viewer": cityViewer,
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(p.handler, http.MethodGet, "/api/admin/users", "", cookie),
				http.StatusForbidden, "not_allowed")
		})
	}
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/users", "", nil),
		http.StatusUnauthorized, "unauthorized")

	// Ban and lift need users.ban, not merely users.view.
	viewer := p.admin(t, nil, service.PermUsersView)
	bannedTarget := testutil.User(t, p.svc.DB)
	activeBan := testutil.Ban(t, p.svc.DB, bannedTarget, nil)
	assertError(t, send(p.handler, http.MethodPost, userBanPath(p.reporter.ID), `{"reason":"Spam"}`, viewer),
		http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(bannedTarget.ID), "", viewer),
		http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(bannedTarget.ID), "", nil),
		http.StatusUnauthorized, "unauthorized")
	assertError(t, send(p.handler, http.MethodPost, userBanPath(p.reporter.ID), `{"reason":"Spam"}`, nil),
		http.StatusUnauthorized, "unauthorized")
	assertError(t, send(p.handler, http.MethodPost, userBanPath(p.reporter.ID), `{"reason":"Spam"}`, userSession(t, p.svc, p.writer.ID)),
		http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(bannedTarget.ID), "", userSession(t, p.svc, p.writer.ID)),
		http.StatusForbidden, "not_allowed")

	var stored models.Ban
	if err := p.svc.DB.First(&stored, activeBan.ID).Error; err != nil || stored.LiftedAt != nil {
		t.Fatalf("unauthorized lift changed ban: %+v, %v", stored, err)
	}
}

func TestAdminUsers_Pagination(t *testing.T) {
	p := adminTest(t)
	created := make([]models.User, 105)
	for i := range created {
		created[i] = models.User{
			Email: fmt.Sprintf("page-target-%d@example.test", i), PasswordHash: "test-hash",
			DisplayName: fmt.Sprintf("PageTarget %03d", i), TrustScore: 1,
		}
		if err := p.svc.DB.Create(&created[i]).Error; err != nil {
			t.Fatalf("create user %d: %v", i, err)
		}
	}
	bannedIDs := map[uint]bool{}
	for i := 0; i < 25; i++ {
		banFixture(t, p.svc, created[i].ID, p.owner.ID, nil, nil)
		bannedIDs[created[i].ID] = true
	}

	rows, total := adminUsersPage(t, p.handler, "?query=PageTarget", p.ownerCookie)
	if len(rows) != 20 || total != 105 || rows[0]["id"] != float64(created[0].ID) {
		t.Fatalf("default page = %d rows, total %v", len(rows), total)
	}
	rows, total = adminUsersPage(t, p.handler, "?query=PageTarget&limit=500", p.ownerCookie)
	if len(rows) != 100 || total != 105 || rows[99]["id"] != float64(created[99].ID) {
		t.Fatalf("capped page = %d rows, total %v", len(rows), total)
	}
	rows, total = adminUsersPage(t, p.handler, "?query=PageTarget&limit=10&offset=100", p.ownerCookie)
	if len(rows) != 5 || total != 105 || rows[4]["id"] != float64(created[104].ID) {
		t.Fatalf("last page = %v of %v", rows, total)
	}
	rows, total = adminUsersPage(t, p.handler, "?query=PageTarget&offset=200", p.ownerCookie)
	if len(rows) != 0 || total != 105 {
		t.Fatalf("page past end = %v of %v", rows, total)
	}

	// Total is the count of all matching rows, not just the page.
	rows, total = adminUsersPage(t, p.handler, "?query=PageTarget&status=banned&limit=10", p.ownerCookie)
	if len(rows) != 10 || total != 25 {
		t.Fatalf("filtered page = %d rows, total %v, want 10 of 25", len(rows), total)
	}
	for _, row := range rows {
		if !bannedIDs[uint(row["id"].(float64))] || row["ban"] == nil {
			t.Fatalf("unexpected user in banned filter: %v", row["id"])
		}
	}
}

func TestBanUser_Valid(t *testing.T) {
	p := adminTest(t)
	banner := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermUsersBan, GrantedByID: p.owner.ID,
	})
	cookie := userSession(t, p.svc, banner.ID)

	row := decodeObject(t, send(p.handler, http.MethodPost, userBanPath(p.writer.ID),
		`{"reason":"  Spam account  "}`, cookie), http.StatusCreated)
	assertKeys(t, row, adminUserKeys...)
	if row["id"] != float64(p.writer.ID) || row["role"] != "user" || row["display_name"] != p.writer.DisplayName {
		t.Fatalf("banned AdminUser = %v", row)
	}
	if _, leaked := row["email"]; leaked {
		t.Fatalf("AdminUser must not expose email: %v", row)
	}
	ban := row["ban"].(map[string]any)
	if ban["reason"] != "Spam account" || banDuration(t, ban) != 24*time.Hour {
		t.Fatalf("first ban = %v (duration %v)", ban, banDuration(t, ban))
	}

	var stored models.Ban
	if err := p.svc.DB.First(&stored, uint(ban["id"].(float64))).Error; err != nil {
		t.Fatalf("find stored ban: %v", err)
	}
	if stored.UserID != p.writer.ID || stored.IssuedByID != banner.ID || stored.LiftedAt != nil ||
		!stored.StartsAt.Equal(testNow) {
		t.Fatalf("stored ban = %+v", stored)
	}
	var action models.ModerationAction
	if err := p.svc.DB.Where("action = ? AND target_user_id = ?", "user_banned", p.writer.ID).First(&action).Error; err != nil {
		t.Fatalf("find user_banned log: %v", err)
	}
	if action.ActorID != banner.ID || action.Reason != "Spam account" {
		t.Fatalf("user_banned action = %+v", action)
	}

	// Second unlifted ban doubles ban_base_days (2 days by default).
	past := testNow.Add(-24 * time.Hour)
	banFixture(t, p.svc, p.reporter.ID, p.owner.ID, &past, nil)
	second := decodeObject(t, send(p.handler, http.MethodPost, userBanPath(p.reporter.ID),
		`{"reason":"Second offence"}`, p.ownerCookie), http.StatusCreated)
	if got := banDuration(t, second["ban"].(map[string]any)); got != 48*time.Hour {
		t.Fatalf("second unlifted ban duration = %v, want 48h", got)
	}

	// After max_timed_bans (5 by default) unlifted bans, the ban is permanent.
	sixth := testutil.User(t, p.svc.DB)
	for i := 0; i < 5; i++ {
		banFixture(t, p.svc, sixth.ID, p.owner.ID, &past, nil)
	}
	permanent := decodeObject(t, send(p.handler, http.MethodPost, userBanPath(sixth.ID),
		`{"reason":"Repeated offences"}`, cookie), http.StatusCreated)
	if permanent["ban"].(map[string]any)["ends_at"] != nil {
		t.Fatalf("sixth unlifted ban must be permanent: %v", permanent["ban"])
	}

	// Banned user loses permissions, e.g. an admin banned by the owner cannot use users.view.
	bannedAdmin := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermUsersView, GrantedByID: p.owner.ID,
	})
	bannedAdminRow := decodeObject(t, send(p.handler, http.MethodPost, userBanPath(bannedAdmin.ID),
		`{"reason":"Misconduct"}`, p.ownerCookie), http.StatusCreated)
	if bannedAdminRow["role"] != "admin" || bannedAdminRow["ban"] == nil {
		t.Fatalf("banned admin row = %v", bannedAdminRow)
	}
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/users", "", userSession(t, p.svc, bannedAdmin.ID)),
		http.StatusForbidden, "not_allowed")
}

func TestBanUser_AlreadyBanned(t *testing.T) {
	p := adminTest(t)
	future := testNow.Add(time.Hour)
	existing := banFixture(t, p.svc, p.writer.ID, p.owner.ID, &future, nil)

	assertError(t, send(p.handler, http.MethodPost, userBanPath(p.writer.ID), `{"reason":"Again"}`, p.ownerCookie),
		http.StatusConflict, "conflict")

	var bans []models.Ban
	if err := p.svc.DB.Where("user_id = ?", p.writer.ID).Find(&bans).Error; err != nil {
		t.Fatalf("list bans: %v", err)
	}
	if len(bans) != 1 || bans[0].ID != existing.ID || bans[0].LiftedAt != nil {
		t.Fatalf("bans after conflict = %+v", bans)
	}
	var logs int64
	if err := p.svc.DB.Model(&models.ModerationAction{}).
		Where("target_user_id = ? AND action = ?", p.writer.ID, "user_banned").Count(&logs).Error; err != nil || logs != 0 {
		t.Fatalf("conflicting ban wrote %d log rows, err %v", logs, err)
	}

	// Self-ban and banning the owner are forbidden.
	assertError(t, send(p.handler, http.MethodPost, userBanPath(p.owner.ID), `{"reason":"Me"}`, p.ownerCookie),
		http.StatusForbidden, "not_allowed")
	moderatorUser := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermUsersBan, GrantedByID: p.owner.ID,
	})
	moderator := userSession(t, p.svc, moderatorUser.ID)
	assertError(t, send(p.handler, http.MethodPost, userBanPath(p.owner.ID), `{"reason":"Owner"}`, moderator),
		http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, userBanPath(moderatorUser.ID), `{"reason":"Self"}`, moderator),
		http.StatusForbidden, "not_allowed")
}

func TestBanUser_BanAdmin_NotOwner(t *testing.T) {
	p := adminTest(t)
	adminB := testutil.Admin(t, p.svc.DB)
	notOwner := p.admin(t, nil, service.PermUsersBan)

	assertError(t, send(p.handler, http.MethodPost, userBanPath(adminB.ID), `{"reason":"Admin fight"}`, notOwner),
		http.StatusForbidden, "not_allowed")
	var count int64
	if err := p.svc.DB.Model(&models.Ban{}).Where("user_id = ?", adminB.ID).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("non-owner ban of admin created %d bans (err %v)", count, err)
	}

	row := decodeObject(t, send(p.handler, http.MethodPost, userBanPath(adminB.ID), `{"reason":"Owner decision"}`, p.ownerCookie),
		http.StatusCreated)
	if row["role"] != "admin" || row["ban"] == nil {
		t.Fatalf("owner ban of admin = %v", row)
	}
	banID := uint(row["ban"].(map[string]any)["id"].(float64))

	// Only the owner can lift an admin's ban too.
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(adminB.ID), "", notOwner),
		http.StatusForbidden, "not_allowed")
	var stored models.Ban
	if err := p.svc.DB.First(&stored, banID).Error; err != nil || stored.LiftedAt != nil {
		t.Fatalf("non-owner lifted admin ban: %+v, %v", stored, err)
	}

	lifted := decodeObject(t, send(p.handler, http.MethodDelete, userBanPath(adminB.ID), "", p.ownerCookie), http.StatusOK)
	assertKeys(t, lifted, adminUserKeys...)
	if lifted["ban"] != nil || lifted["role"] != "admin" {
		t.Fatalf("lifted admin row = %v", lifted)
	}
}

func TestLiftBan_Valid(t *testing.T) {
	p := adminTest(t)
	banned := decodeObject(t, send(p.handler, http.MethodPost, userBanPath(p.writer.ID),
		`{"reason":"Spam"}`, p.ownerCookie), http.StatusCreated)
	banID := uint(banned["ban"].(map[string]any)["id"].(float64))

	actor := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermUsersBan, GrantedByID: p.owner.ID,
	})
	cookie := userSession(t, p.svc, actor.ID)
	row := decodeObject(t, send(p.handler, http.MethodDelete, userBanPath(p.writer.ID), "", cookie), http.StatusOK)
	assertKeys(t, row, adminUserKeys...)
	if row["ban"] != nil || row["id"] != float64(p.writer.ID) || row["role"] != "user" {
		t.Fatalf("lifted AdminUser = %v", row)
	}

	var stored models.Ban
	if err := p.svc.DB.First(&stored, banID).Error; err != nil {
		t.Fatalf("find lifted ban: %v", err)
	}
	if stored.LiftedAt == nil || !stored.LiftedAt.Equal(testNow) {
		t.Fatalf("lifted_at = %v, want %v", stored.LiftedAt, testNow)
	}
	var action models.ModerationAction
	if err := p.svc.DB.Where("action = ? AND target_user_id = ?", "ban_lifted", p.writer.ID).First(&action).Error; err != nil {
		t.Fatalf("find ban_lifted log: %v", err)
	}
	if action.ActorID != actor.ID {
		t.Fatalf("ban_lifted actor = %d, want %d", action.ActorID, actor.ID)
	}

	// Lifting removes the user from status=banned.
	rows, total := adminUsersPage(t, p.handler, "?status=banned", p.ownerCookie)
	assertUserIDs(t, rows, total)

	// A lifted ban no longer counts as unlifted when banning again.
	rebanned := decodeObject(t, send(p.handler, http.MethodPost, userBanPath(p.writer.ID),
		`{"reason":"New offence"}`, cookie), http.StatusCreated)
	if got := banDuration(t, rebanned["ban"].(map[string]any)); got != 24*time.Hour {
		t.Fatalf("ban after lift duration = %v, want 24h", got)
	}
	rows, total = adminUsersPage(t, p.handler, "?status=banned", p.ownerCookie)
	assertUserIDs(t, rows, total, p.writer)
}

func TestLiftBan_NoBan(t *testing.T) {
	p := adminTest(t)
	past := testNow.Add(-time.Hour)
	banFixture(t, p.svc, p.reporter.ID, p.owner.ID, &past, nil)
	expiredTarget := p.reporter

	neverBanned := testutil.User(t, p.svc.DB)
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(neverBanned.ID), "", p.ownerCookie),
		http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(expiredTarget.ID), "", p.ownerCookie),
		http.StatusNotFound, "not_found")

	// Already lifted ban cannot be lifted again.
	liftedTarget := testutil.User(t, p.svc.DB)
	liftedAt := testNow.Add(-time.Minute)
	later := testNow.Add(time.Hour)
	banFixture(t, p.svc, liftedTarget.ID, p.owner.ID, &later, &liftedAt)
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(liftedTarget.ID), "", p.ownerCookie),
		http.StatusNotFound, "not_found")

	// Missing, soft-deleted accounts and invalid IDs.
	missing := testutil.User(t, p.svc.DB)
	testutil.Ban(t, p.svc.DB, missing, nil)
	if err := p.svc.DB.Delete(&missing).Error; err != nil {
		t.Fatalf("delete account: %v", err)
	}
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(missing.ID), "", p.ownerCookie),
		http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodDelete, userBanPath(999999), "", p.ownerCookie),
		http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodDelete, "/api/admin/users/abc/ban", "", p.ownerCookie),
		http.StatusBadRequest, "invalid")
}

func TestAdminUsers_ValidationAndBoundaries(t *testing.T) {
	p := adminTest(t)
	longReason := strings.Repeat("x", 301)
	cases := map[string]string{
		"missing reason": `{}`,
		"empty reason":   `{"reason":""}`,
		"blank reason":   `{"reason":"   "}`,
		"long reason":    fmt.Sprintf(`{"reason":%q}`, longReason),
		"nul reason":     `{"reason":"bad\u0000text"}`,
		"number reason":  `{"reason":12}`,
		"extra field":    `{"reason":"Spam","extra":true}`,
		"bad json":       `{`,
		"two objects":    `{"reason":"Spam"}{"reason":"Spam"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(p.handler, http.MethodPost, userBanPath(p.writer.ID), body, p.ownerCookie),
				http.StatusBadRequest, "invalid")
		})
	}
	assertError(t, send(p.handler, http.MethodPost, "/api/admin/users/abc/ban", `{"reason":"Spam"}`, p.ownerCookie),
		http.StatusBadRequest, "invalid")
	assertError(t, send(p.handler, http.MethodPost, userBanPath(0), `{"reason":"Spam"}`, p.ownerCookie),
		http.StatusBadRequest, "invalid")
	assertError(t, send(p.handler, http.MethodPost, userBanPath(999999), `{"reason":"Spam"}`, p.ownerCookie),
		http.StatusNotFound, "not_found")

	deletedUser := testutil.User(t, p.svc.DB)
	if err := p.svc.DB.Delete(&deletedUser).Error; err != nil {
		t.Fatalf("delete user: %v", err)
	}
	assertError(t, send(p.handler, http.MethodPost, userBanPath(deletedUser.ID), `{"reason":"Spam"}`, p.ownerCookie),
		http.StatusNotFound, "not_found")

	// A reason of 300 characters (counted in runes, not bytes) is accepted.
	reason := strings.Repeat("س", 300)
	row := decodeObject(t, send(p.handler, http.MethodPost, userBanPath(p.writer.ID),
		fmt.Sprintf(`{"reason":%q}`, reason), p.ownerCookie), http.StatusCreated)
	if row["ban"].(map[string]any)["reason"] != reason {
		t.Fatalf("300-rune reason not stored intact")
	}
	var count int64
	if err := p.svc.DB.Model(&models.Ban{}).Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("failed attempts created bans: count = %d, err = %v", count, err)
	}
}
