package httpapi

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

var (
	teamApplicationKeys = []string{"id", "user", "message", "karma_at_apply", "created_at"}
	teamPublicUserKeys  = []string{"id", "display_name", "bio", "post_karma", "comment_karma", "contribution_count", "created_at"}
)

func decideApplicationPath(id uint) string {
	return fmt.Sprintf("/api/admin/applications/%d/decide", id)
}

func createTeamApplication(t *testing.T, svc *service.Service, userID uint, message string, karma int, age time.Duration, status string) models.AdminApplication {
	t.Helper()
	application := models.AdminApplication{
		UserID:       userID,
		Message:      message,
		KarmaAtApply: karma,
		Status:       status,
		CreatedAt:    testNow.Add(-age),
	}
	if err := svc.DB.Create(&application).Error; err != nil {
		t.Fatalf("create application: %v", err)
	}
	return application
}

func getTeamUser(t *testing.T, svc *service.Service, id uint) models.User {
	t.Helper()
	var user models.User
	if err := svc.DB.First(&user, id).Error; err != nil {
		t.Fatalf("find user: %v", err)
	}
	return user
}

func getTeamApplication(t *testing.T, svc *service.Service, id uint) models.AdminApplication {
	t.Helper()
	var application models.AdminApplication
	if err := svc.DB.First(&application, id).Error; err != nil {
		t.Fatalf("find application: %v", err)
	}
	return application
}

func assertDecisionLogged(t *testing.T, svc *service.Service, actorID, targetID uint, action string) {
	t.Helper()
	// Notifications are added by T111 (model and service.Notify) and wired into
	// service decisions by T112 (issue #214, item 17), so until then the decision
	// record is the persisted decision on the application plus this log entry
	// aimed at the applicant, as in T105's report decisions.
	var count int64
	if err := svc.DB.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND target_user_id = ? AND action = ?", actorID, targetID, action).
		Count(&count).Error; err != nil {
		t.Fatalf("count moderation actions: %v", err)
	}
	if count != 1 {
		t.Fatalf("%s log entries for user %d = %d, want 1", action, targetID, count)
	}
}

func TestApplications_OwnerOnly(t *testing.T) {
	p := adminTest(t)

	empty := send(p.handler, http.MethodGet, "/api/admin/applications", "", p.ownerCookie)
	if empty.Code != http.StatusOK || empty.Body.String() != "[]\n" {
		t.Fatalf("empty applications = %d %q, want 200 []", empty.Code, empty.Body.String())
	}

	adminCookie := p.admin(t, nil, service.PermAdminsManage, service.PermUsersView)
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", adminCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", p.admin(t, &p.ashford.CityID, service.PermStatsView)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", userSession(t, p.svc, p.reporter.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", nil), http.StatusUnauthorized, "unauthorized")

	if err := p.svc.DB.Model(&p.writer).Updates(map[string]any{
		"post_karma": 150, "comment_karma": 30, "bio": "Lives near the market",
	}).Error; err != nil {
		t.Fatalf("update writer: %v", err)
	}
	userTestPost(t, p.svc, p.writer.ID, p.ashford.ID, models.ContentKindReview, models.ContentStatusVisible, testNow)

	first := createTeamApplication(t, p.svc, p.writer.ID, "Older application", 180, 2*time.Hour, "pending")
	secondUser := testutil.User(t, p.svc.DB)
	second := createTeamApplication(t, p.svc, secondUser.ID, "Newer application", 140, time.Hour, "pending")
	createTeamApplication(t, p.svc, p.reporter.ID, "Already rejected", 120, 3*time.Hour, "rejected")

	rows := decodeRows(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", p.ownerCookie))
	if len(rows) != 2 {
		t.Fatalf("pending applications = %d, want 2: %v", len(rows), rows)
	}

	wantIDs := []uint{first.ID, second.ID}
	wantMessages := []string{"Older application", "Newer application"}
	wantKarma := []float64{180, 140}
	for i, row := range rows {
		assertKeys(t, row, teamApplicationKeys...)
		if row["id"] != float64(wantIDs[i]) || row["message"] != wantMessages[i] || row["karma_at_apply"] != wantKarma[i] {
			t.Fatalf("application %d = %v", i, row)
		}
		if created, ok := row["created_at"].(string); !ok || created == "" {
			t.Fatalf("created_at = %v", row["created_at"])
		}
		userRow, ok := row["user"].(map[string]any)
		if !ok {
			t.Fatalf("user = %T, want object", row["user"])
		}
		assertKeys(t, userRow, teamPublicUserKeys...)
	}

	applicantUser := rows[0]["user"].(map[string]any)
	if applicantUser["id"] != float64(p.writer.ID) || applicantUser["display_name"] != p.writer.DisplayName ||
		applicantUser["bio"] != "Lives near the market" || applicantUser["post_karma"] != float64(150) ||
		applicantUser["comment_karma"] != float64(30) || applicantUser["contribution_count"] != float64(1) {
		t.Fatalf("public user = %v", applicantUser)
	}
	if rows[1]["user"].(map[string]any)["id"] != float64(secondUser.ID) {
		t.Fatalf("second applicant = %v", rows[1]["user"])
	}

	// A banned owner may read, but applications checks writing too (service.Applications).
	testutil.Ban(t, p.svc.DB, p.owner, nil)
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", p.ownerCookie), http.StatusForbidden, "not_allowed")
}

func TestApplications_DeletedApplicantOmitted(t *testing.T) {
	p := adminTest(t)
	first := createTeamApplication(t, p.svc, p.writer.ID, "Keep me", 180, 2*time.Hour, "pending")
	gone := testutil.User(t, p.svc.DB)
	createTeamApplication(t, p.svc, gone.ID, "Deleted account", 140, time.Hour, "pending")
	other := testutil.User(t, p.svc.DB)
	third := createTeamApplication(t, p.svc, other.ID, "Also keep me", 160, 30*time.Minute, "pending")
	if err := p.svc.DB.Delete(&gone).Error; err != nil {
		t.Fatalf("soft-delete applicant: %v", err)
	}

	rows := decodeRows(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", p.ownerCookie))
	if len(rows) != 2 {
		t.Fatalf("pending applications = %d (%v), want 2", len(rows), rows)
	}
	if rows[0]["id"] != float64(first.ID) || rows[1]["id"] != float64(third.ID) {
		t.Fatalf("application IDs = %v, %v, want %d, %d", rows[0]["id"], rows[1]["id"], first.ID, third.ID)
	}
}

func TestDecide_Approve(t *testing.T) {
	p := adminTest(t)
	application := createTeamApplication(t, p.svc, p.writer.ID, "Let me help", 160, time.Hour, "pending")
	applicantCookie := userSession(t, p.svc, p.writer.ID)
	approveBody := `{"approve":true}`

	assertError(t, send(p.handler, http.MethodPost, decideApplicationPath(application.ID), approveBody, p.admin(t, nil, service.PermAdminsManage)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, decideApplicationPath(application.ID), approveBody, applicantCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, decideApplicationPath(application.ID), approveBody, nil), http.StatusUnauthorized, "unauthorized")

	assertDone(t, p.handler, http.MethodPost, decideApplicationPath(application.ID), approveBody, p.ownerCookie)

	storedUser := getTeamUser(t, p.svc, p.writer.ID)
	if !storedUser.IsAdmin || storedUser.RemovedAt != nil || storedUser.AppointedByID == nil || *storedUser.AppointedByID != p.owner.ID {
		t.Fatalf("approved user = is_admin %v, removed %v, appointed_by %v", storedUser.IsAdmin, storedUser.RemovedAt, storedUser.AppointedByID)
	}

	var grantCount int64
	if err := p.svc.DB.Model(&models.AdminGrant{}).Where("admin_id = ?", p.writer.ID).Count(&grantCount).Error; err != nil {
		t.Fatalf("count grants: %v", err)
	}
	if grantCount != 0 {
		t.Fatalf("new admin grants = %d, want 0", grantCount)
	}

	me := getMe(t, p.handler, applicantCookie)
	if me["role"] != "admin" || len(me["permissions"].([]any)) != 0 || me["application"] != "approved" {
		t.Fatalf("me after approval = role %v, permissions %v, application %v", me["role"], me["permissions"], me["application"])
	}

	storedApp := getTeamApplication(t, p.svc, application.ID)
	if storedApp.Status != "approved" || storedApp.DecidedByID == nil || *storedApp.DecidedByID != p.owner.ID || storedApp.DecidedAt == nil {
		t.Fatalf("stored application = %+v", storedApp)
	}
	assertDecisionLogged(t, p.svc, p.owner.ID, p.writer.ID, "admin_application_approved")

	// The new admin is still not the owner.
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", applicantCookie), http.StatusForbidden, "not_allowed")
	if rows := decodeRows(t, send(p.handler, http.MethodGet, "/api/admin/applications", "", p.ownerCookie)); len(rows) != 0 {
		t.Fatalf("pending applications after approval = %v", rows)
	}
}

func TestDecide_Reject(t *testing.T) {
	p := adminTest(t)
	application := createTeamApplication(t, p.svc, p.writer.ID, "Let me help", 160, time.Hour, "pending")
	applicantCookie := userSession(t, p.svc, p.writer.ID)
	rejectBody := `{"approve":false}`

	assertError(t, send(p.handler, http.MethodPost, decideApplicationPath(application.ID), rejectBody, p.admin(t, nil, service.PermAdminsManage)), http.StatusForbidden, "not_allowed")
	assertDone(t, p.handler, http.MethodPost, decideApplicationPath(application.ID), rejectBody, p.ownerCookie)

	storedUser := getTeamUser(t, p.svc, p.writer.ID)
	if storedUser.IsAdmin || storedUser.IsOwner != nil {
		t.Fatalf("rejected user is_admin = %v, is_owner = %v; want ordinary user", storedUser.IsAdmin, storedUser.IsOwner)
	}
	me := getMe(t, p.handler, applicantCookie)
	if me["role"] != "user" || len(me["permissions"].([]any)) != 0 || me["application"] != "rejected" {
		t.Fatalf("me after rejection = role %v, permissions %v, application %v", me["role"], me["permissions"], me["application"])
	}
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/stats", "", applicantCookie), http.StatusForbidden, "not_allowed")

	storedApp := getTeamApplication(t, p.svc, application.ID)
	if storedApp.Status != "rejected" || storedApp.DecidedByID == nil || *storedApp.DecidedByID != p.owner.ID || storedApp.DecidedAt == nil {
		t.Fatalf("stored application = %+v", storedApp)
	}
	assertDecisionLogged(t, p.svc, p.owner.ID, p.writer.ID, "admin_application_rejected")
}

func TestDecide_AlreadyDecided(t *testing.T) {
	p := adminTest(t)
	approved := createTeamApplication(t, p.svc, p.writer.ID, "First", 150, 3*time.Hour, "pending")
	rejected := createTeamApplication(t, p.svc, p.reporter.ID, "Second", 150, 2*time.Hour, "pending")

	assertDone(t, p.handler, http.MethodPost, decideApplicationPath(approved.ID), `{"approve":true}`, p.ownerCookie)
	assertDone(t, p.handler, http.MethodPost, decideApplicationPath(rejected.ID), `{"approve":false}`, p.ownerCookie)

	for _, tc := range []struct {
		id   uint
		body string
	}{
		{approved.ID, `{"approve":true}`},
		{approved.ID, `{"approve":false}`},
		{rejected.ID, `{"approve":true}`},
		{rejected.ID, `{"approve":false}`},
	} {
		assertError(t, send(p.handler, http.MethodPost, decideApplicationPath(tc.id), tc.body, p.ownerCookie), http.StatusConflict, "conflict")
	}

	for _, tc := range []struct {
		app      models.AdminApplication
		status   string
		adminNow bool
	}{
		{approved, "approved", true},
		{rejected, "rejected", false},
	} {
		stored := getTeamApplication(t, p.svc, tc.app.ID)
		if stored.Status != tc.status || stored.DecidedAt == nil {
			t.Fatalf("application %d after conflict = status %q decided_at %v", tc.app.ID, stored.Status, stored.DecidedAt)
		}
		if got := getTeamUser(t, p.svc, tc.app.UserID).IsAdmin; got != tc.adminNow {
			t.Fatalf("user %d is_admin = %v, want %v", tc.app.UserID, got, tc.adminNow)
		}
	}
}

func TestDecide_InvalidBodyAndID(t *testing.T) {
	p := adminTest(t)
	application := createTeamApplication(t, p.svc, p.writer.ID, "Careful", 150, time.Hour, "pending")

	for _, body := range []string{
		``, `{}`, `{"approve":null}`, `{"approve":"yes"}`, `{"approve":1}`,
		`{"approved":true}`, `{"approve":true,"extra":1}`, `not json`, `{"approve":true}{"approve":false}`,
	} {
		assertError(t, send(p.handler, http.MethodPost, decideApplicationPath(application.ID), body, p.ownerCookie), http.StatusBadRequest, "invalid")
	}
	for _, rawID := range []string{"abc", "-1", "0"} {
		path := fmt.Sprintf("/api/admin/applications/%s/decide", rawID)
		assertError(t, send(p.handler, http.MethodPost, path, `{"approve":true}`, p.ownerCookie), http.StatusBadRequest, "invalid")
	}
	assertError(t, send(p.handler, http.MethodPost, decideApplicationPath(999999), `{"approve":true}`, p.ownerCookie), http.StatusNotFound, "not_found")

	if got := getTeamApplication(t, p.svc, application.ID).Status; got != "pending" {
		t.Fatalf("application status after invalid bodies = %q, want pending", got)
	}
	if getTeamUser(t, p.svc, p.writer.ID).IsAdmin {
		t.Fatal("user became admin after invalid decision requests")
	}
}

func TestDecide_BannedApplicant(t *testing.T) {
	p := adminTest(t)
	application := createTeamApplication(t, p.svc, p.writer.ID, "Please", 150, time.Hour, "pending")
	testutil.Ban(t, p.svc.DB, p.writer, nil)

	assertError(t, send(p.handler, http.MethodPost, decideApplicationPath(application.ID), `{"approve":true}`, p.ownerCookie), http.StatusForbidden, "not_allowed")
	if getTeamUser(t, p.svc, p.writer.ID).IsAdmin || getTeamApplication(t, p.svc, application.ID).Status != "pending" {
		t.Fatal("banned applicant approval must roll back")
	}

	assertDone(t, p.handler, http.MethodPost, decideApplicationPath(application.ID), `{"approve":false}`, p.ownerCookie)
	if got := getTeamApplication(t, p.svc, application.ID).Status; got != "rejected" {
		t.Fatalf("status of rejected banned applicant = %q, want rejected", got)
	}
}

var (
	teamMemberKeys     = []string{"id", "display_name", "bio", "post_karma", "comment_karma", "contribution_count", "created_at", "role", "ban", "permissions"}
	teamPermissionKeys = []string{"id", "key", "city_id", "city_slug"}
)

func removeTeamMemberPath(id uint) string { return fmt.Sprintf("/api/admin/team/%d", id) }
func grantTeamMemberPath(id uint) string  { return fmt.Sprintf("/api/admin/team/%d/grants", id) }
func revokeTeamGrantPath(id uint) string  { return fmt.Sprintf("/api/admin/grants/%d", id) }

func ensureTeamPermission(t *testing.T, svc *service.Service, key string) models.Permission {
	t.Helper()
	permission := models.Permission{Key: key}
	if err := svc.DB.Where("key = ?", key).FirstOrCreate(&permission).Error; err != nil {
		t.Fatalf("ensure permission %q: %v", key, err)
	}
	return permission
}

func listTeam(t *testing.T, handler http.Handler, cookie *http.Cookie) []map[string]any {
	t.Helper()
	return decodeRows(t, send(handler, http.MethodGet, "/api/admin/team", "", cookie))
}

func findTeamMember(rows []map[string]any, id uint) map[string]any {
	for _, row := range rows {
		if row["id"] == float64(id) {
			return row
		}
	}
	return nil
}

func teamPermissions(row map[string]any) []map[string]any {
	raw := row["permissions"].([]any)
	out := make([]map[string]any, len(raw))
	for i, item := range raw {
		out[i] = item.(map[string]any)
	}
	return out
}

func findPermissionRow(perms []map[string]any, key string, cityID *uint) map[string]any {
	for _, perm := range perms {
		if perm["key"] != key {
			continue
		}
		if cityID == nil && perm["city_id"] == nil {
			return perm
		}
		if cityID != nil && perm["city_id"] == float64(*cityID) {
			return perm
		}
	}
	return nil
}

func activeGrantCount(t *testing.T, svc *service.Service, adminID uint) int64 {
	t.Helper()
	var count int64
	if err := svc.DB.Model(&models.AdminGrant{}).Where("admin_id = ? AND revoked_at IS NULL", adminID).Count(&count).Error; err != nil {
		t.Fatalf("count active grants: %v", err)
	}
	return count
}

func TestAdminTeam_ListsAdmins(t *testing.T) {
	p := adminTest(t)
	now := testNow.Add(-time.Minute)
	adminA := testutil.Admin(t, p.svc.DB)
	grantA1 := testutil.Grant(t, p.svc.DB, adminA, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID, CityID: &p.ashford.CityID,
	})
	grantA2 := testutil.Grant(t, p.svc.DB, adminA, testutil.AdminGrantSpec{
		PermissionKey: service.PermReportsReview, GrantedByID: p.owner.ID,
	})
	testutil.Grant(t, p.svc.DB, adminA, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID, RevokedAt: &now,
	})

	adminB := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID, CityID: &p.briar.CityID,
	})
	testutil.Ban(t, p.svc.DB, adminB, nil)

	removed := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermUsersView, GrantedByID: p.owner.ID,
	})
	if err := p.svc.DB.Model(&removed).Updates(map[string]any{"is_admin": false, "removed_at": testNow}).Error; err != nil {
		t.Fatalf("mark removed admin: %v", err)
	}

	rows := listTeam(t, p.handler, p.ownerCookie)
	if len(rows) != 3 {
		t.Fatalf("team size = %d, want 3 (owner and two active admins): %v", len(rows), rows)
	}
	for _, row := range rows {
		assertKeys(t, row, teamMemberKeys...)
		for _, perm := range teamPermissions(row) {
			assertKeys(t, perm, teamPermissionKeys...)
		}
	}
	if findTeamMember(rows, removed.ID) != nil || findTeamMember(rows, p.writer.ID) != nil {
		t.Fatalf("team lists removed admin or ordinary user: %v", rows)
	}

	rowA := findTeamMember(rows, adminA.ID)
	if rowA == nil || rowA["role"] != "admin" || rowA["ban"] != nil || rowA["display_name"] != adminA.DisplayName {
		t.Fatalf("admin A row = %v", rowA)
	}
	permsA := teamPermissions(rowA)
	if len(permsA) != 2 {
		t.Fatalf("admin A permissions = %v, want 2 active grants", permsA)
	}
	cityPerm := findPermissionRow(permsA, service.PermContentModerate, &p.ashford.CityID)
	globalPerm := findPermissionRow(permsA, service.PermReportsReview, nil)
	if cityPerm == nil || globalPerm == nil || cityPerm["id"] != float64(grantA1.ID) || globalPerm["id"] != float64(grantA2.ID) {
		t.Fatalf("admin A permission IDs/scopes = %v", permsA)
	}
	citySlug, ok := cityPerm["city_slug"].(string)
	if !ok || citySlug == "" || globalPerm["city_slug"] != nil {
		t.Fatalf("city slugs = %v, %v", cityPerm["city_slug"], globalPerm["city_slug"])
	}
	if findPermissionRow(permsA, service.PermStatsView, nil) != nil {
		t.Fatalf("revoked grant listed for admin A: %v", permsA)
	}

	rowB := findTeamMember(rows, adminB.ID)
	if rowB == nil || rowB["role"] != "admin" || rowB["ban"] == nil {
		t.Fatalf("banned admin B must be listed with their ban: %v", rowB)
	}
	banMap, ok := rowB["ban"].(map[string]any)
	if !ok {
		t.Fatalf("ban = %T", rowB["ban"])
	}
	assertKeys(t, banMap, "id", "reason", "starts_at", "ends_at")
	// Like the sample heldBy(), a ban pauses permissions without erasing grants.
	if len(teamPermissions(rowB)) != 1 || findPermissionRow(teamPermissions(rowB), service.PermStatsView, &p.briar.CityID) == nil {
		t.Fatalf("banned admin held permissions = %v", teamPermissions(rowB))
	}

	ownerRow := findTeamMember(rows, p.owner.ID)
	if ownerRow == nil || ownerRow["role"] != "owner" || ownerRow["ban"] != nil {
		t.Fatalf("owner row = %v", ownerRow)
	}
	ownerPerms := teamPermissions(ownerRow)
	if len(ownerPerms) != 10 {
		t.Fatalf("owner permissions = %d, want 10", len(ownerPerms))
	}
	for _, perm := range ownerPerms {
		if perm["id"].(float64) >= 0 || perm["city_id"] != nil || perm["city_slug"] != nil {
			t.Fatalf("owner permission = %v", perm)
		}
	}

	// An admin with admins.manage can also list the team.
	adminViewer := p.admin(t, nil, service.PermAdminsManage)
	viewerRows := listTeam(t, p.handler, adminViewer)
	if findTeamMember(viewerRows, adminA.ID) == nil {
		t.Fatalf("admins.manage holder does not see admin A: %v", viewerRows)
	}
}

func TestAdminTeam_PermissionRequired(t *testing.T) {
	p := adminTest(t)
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/team", "", nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/team", "", userSession(t, p.svc, p.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/team", "", p.admin(t, nil, service.PermStatsView, service.PermUsersView)), http.StatusForbidden, "not_allowed")

	// Even looking at a team containing only themselves, an admin without
	// admins.manage gets 403 (GrantsOf skips that check only when self == target).
	adminOnlyManager := testutil.Admin(t, p.svc.DB)
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/team", "", userSession(t, p.svc, adminOnlyManager.ID)), http.StatusForbidden, "not_allowed")

	// admins.manage is global-only, so a hand-inserted city-scoped row does not count.
	adminPerm := ensureTeamPermission(t, p.svc, service.PermAdminsManage)
	scopedOnly := testutil.Admin(t, p.svc.DB)
	if err := p.svc.DB.Create(&models.AdminGrant{
		AdminID: scopedOnly.ID, PermissionID: adminPerm.ID, CityID: &p.ashford.CityID, GrantedByID: p.owner.ID, GrantedAt: testNow,
	}).Error; err != nil {
		t.Fatalf("insert city-scoped admins.manage: %v", err)
	}
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/team", "", userSession(t, p.svc, scopedOnly.ID)), http.StatusForbidden, "not_allowed")

	bannedManager := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	})
	testutil.Ban(t, p.svc.DB, bannedManager, nil)
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/team", "", userSession(t, p.svc, bannedManager.ID)), http.StatusForbidden, "not_allowed")
}

func TestRemoveAdmin_Valid(t *testing.T) {
	p := adminTest(t)
	actor := testutil.Admin(t, p.svc.DB)
	for _, spec := range []testutil.AdminGrantSpec{
		{PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID},
		{PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID},
		{PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID},
	} {
		testutil.Grant(t, p.svc.DB, actor, spec)
	}
	actorCookie := userSession(t, p.svc, actor.ID)

	target := testutil.Admin(t, p.svc.DB)
	testutil.Grant(t, p.svc.DB, target, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID,
	})
	testutil.Grant(t, p.svc.DB, target, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID, CityID: &p.ashford.CityID,
	})
	targetCookie := userSession(t, p.svc, target.ID)

	assertDone(t, p.handler, http.MethodDelete, removeTeamMemberPath(target.ID), "", actorCookie)

	stored := getTeamUser(t, p.svc, target.ID)
	if stored.IsAdmin || stored.RemovedAt == nil || stored.IsOwner != nil {
		t.Fatalf("removed user = is_admin %v, removed_at %v, is_owner %v", stored.IsAdmin, stored.RemovedAt, stored.IsOwner)
	}
	if active := activeGrantCount(t, p.svc, target.ID); active != 0 {
		t.Fatalf("active grants after removal = %d, want 0", active)
	}
	var totalGrants int64
	if err := p.svc.DB.Model(&models.AdminGrant{}).Where("admin_id = ?", target.ID).Count(&totalGrants).Error; err != nil || totalGrants != 2 {
		t.Fatalf("total grant history rows = %d, err %v; want 2 (revoked, not deleted)", totalGrants, err)
	}

	me := getMe(t, p.handler, targetCookie)
	if me["role"] != "user" || len(me["permissions"].([]any)) != 0 {
		t.Fatalf("removed admin me = role %v, permissions %v", me["role"], me["permissions"])
	}
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/stats", "", targetCookie), http.StatusForbidden, "not_allowed")
	if findTeamMember(listTeam(t, p.handler, p.ownerCookie), target.ID) != nil {
		t.Fatal("removed admin still in team list")
	}

	assertDecisionLogged(t, p.svc, actor.ID, target.ID, "admin_removed")
	activity := decodeRows(t, send(p.handler, http.MethodGet, "/api/admin/activity", "", actorCookie))
	if len(activity) == 0 || activity[0]["action"] != "removed_admin" || activity[0]["target"] != target.DisplayName {
		t.Fatalf("latest activity = %v, want removed_admin of %s", activity, target.DisplayName)
	}
}

func TestRemoveAdmin_Self(t *testing.T) {
	p := adminTest(t)
	manager := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	})
	managerCookie := userSession(t, p.svc, manager.ID)

	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(manager.ID), "", managerCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(p.owner.ID), "", p.ownerCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(p.owner.ID), "", managerCookie), http.StatusForbidden, "not_allowed")

	if !getTeamUser(t, p.svc, manager.ID).IsAdmin || activeGrantCount(t, p.svc, manager.ID) != 1 {
		t.Fatal("self removal changed the admin or their grants")
	}
	if !getTeamUser(t, p.svc, p.owner.ID).IsAdmin || getTeamUser(t, p.svc, p.owner.ID).RemovedAt != nil {
		t.Fatal("owner was removed")
	}
}

func TestRemoveAdmin_ScopeAndTargets(t *testing.T) {
	p := adminTest(t)
	target := testutil.Admin(t, p.svc.DB)
	testutil.Grant(t, p.svc.DB, target, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID,
	})

	// Only admins.manage, without the target's stats.view.
	noStats := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	})
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(target.ID), "", userSession(t, p.svc, noStats.ID)), http.StatusForbidden, "not_allowed")

	// City-scoped stats.view for Ashford does not cover a global stats.view target.
	cityStats := testutil.Admin(t, p.svc.DB)
	testutil.Grant(t, p.svc.DB, cityStats, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	})
	testutil.Grant(t, p.svc.DB, cityStats, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID, CityID: &p.ashford.CityID,
	})
	cityStatsCookie := userSession(t, p.svc, cityStats.ID)
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(target.ID), "", cityStatsCookie), http.StatusForbidden, "not_allowed")
	if activeGrantCount(t, p.svc, target.ID) != 1 || !getTeamUser(t, p.svc, target.ID).IsAdmin {
		t.Fatal("failed removal must leave target and grants untouched")
	}

	// Narrow target's grant to Ashford: now cityStats covers it.
	decodeObject(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), fmt.Sprintf(`{"key":"stats.view","city_id":%d}`, p.ashford.CityID), p.ownerCookie), http.StatusCreated)
	var globalGrant models.AdminGrant
	if err := p.svc.DB.Where("admin_id = ? AND city_id IS NULL AND revoked_at IS NULL", target.ID).First(&globalGrant).Error; err != nil {
		t.Fatalf("find global grant: %v", err)
	}
	assertDone(t, p.handler, http.MethodDelete, revokeTeamGrantPath(globalGrant.ID), "", p.ownerCookie)
	assertDone(t, p.handler, http.MethodDelete, removeTeamMemberPath(target.ID), "", cityStatsCookie)

	// Ordinary user, missing user, second removal, and caller without admins.manage.
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(p.writer.ID), "", p.ownerCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(999999), "", p.ownerCookie), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(target.ID), "", p.ownerCookie), http.StatusForbidden, "not_allowed")

	otherAdmin := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID,
	})
	// cityStats has admins.manage but only Ashford stats.view, not global.
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(otherAdmin.ID), "", cityStatsCookie), http.StatusForbidden, "not_allowed")
	noManage := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID,
	})
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(otherAdmin.ID), "", userSession(t, p.svc, noManage.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, removeTeamMemberPath(otherAdmin.ID), "", nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(p.handler, http.MethodDelete, "/api/admin/team/not-a-number", "", p.ownerCookie), http.StatusBadRequest, "invalid")
}

func TestGrant_Valid(t *testing.T) {
	p := adminTest(t)
	for _, key := range []string{service.PermAdminsManage, service.PermContentModerate, service.PermStatsView, service.PermCitiesManage} {
		ensureTeamPermission(t, p.svc, key)
	}
	actor := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	}, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID,
	})
	actorCookie := userSession(t, p.svc, actor.ID)
	target := testutil.Admin(t, p.svc.DB)

	rec := send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), `{"key":"content.moderate","city_id":null}`, actorCookie)
	created := decodeObject(t, rec, http.StatusCreated)
	if len(created) != 0 {
		t.Fatalf("grant response body = %v, want {}", created)
	}

	var globalGrant models.AdminGrant
	if err := p.svc.DB.Where("admin_id = ? AND revoked_at IS NULL AND city_id IS NULL", target.ID).First(&globalGrant).Error; err != nil {
		t.Fatalf("find created global grant: %v", err)
	}
	if globalGrant.GrantedByID != actor.ID {
		t.Fatalf("granted_by_id = %d, want %d", globalGrant.GrantedByID, actor.ID)
	}

	// Same key in a specific city is a separate permission scope, not a duplicate.
	cityBody := decodeObject(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), fmt.Sprintf(`{"key":"content.moderate","city_id":%d}`, p.ashford.CityID), p.ownerCookie), http.StatusCreated)
	if len(cityBody) != 0 {
		t.Fatalf("city grant response = %v, want {}", cityBody)
	}

	rows := listTeam(t, p.handler, p.ownerCookie)
	perms := teamPermissions(findTeamMember(rows, target.ID))
	if len(perms) != 2 || findPermissionRow(perms, service.PermContentModerate, nil) == nil || findPermissionRow(perms, service.PermContentModerate, &p.ashford.CityID) == nil {
		t.Fatalf("target permissions after grants = %v", perms)
	}
	access, err := p.svc.Access(target.ID)
	if err != nil || !access.HasPermission(service.PermContentModerate) {
		t.Fatalf("Access after grant = %+v, err %v", access, err)
	}
	assertDecisionLogged(t, p.svc, actor.ID, target.ID, "admin_permission_granted")
}

func TestGrant_CityOnGlobalKey(t *testing.T) {
	p := adminTest(t)
	target := testutil.Admin(t, p.svc.DB)

	globalOnlyKeys := []string{
		service.PermCitiesManage, service.PermUsersView, service.PermUsersBan,
		service.PermSafetyManage, service.PermSettingsManage, service.PermAdminsManage,
	}
	for _, key := range globalOnlyKeys {
		ensureTeamPermission(t, p.svc, key)
		body := fmt.Sprintf(`{"key":%q,"city_id":%d}`, key, p.ashford.CityID)
		assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), body, p.ownerCookie), http.StatusBadRequest, "invalid")
	}

	// A global-only key without a city is fine.
	globalCities := decodeObject(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), `{"key":"cities.manage","city_id":null}`, p.ownerCookie), http.StatusCreated)
	if len(globalCities) != 0 {
		t.Fatalf("grant body = %v", globalCities)
	}

	// Zero, negative, missing or unknown keys and malformed IDs are 400.
	ensureTeamPermission(t, p.svc, service.PermContentModerate)
	for _, tc := range []struct {
		path string
		body string
	}{
		{grantTeamMemberPath(target.ID), fmt.Sprintf(`{"key":"content.moderate","city_id":%d}`, 0)},
		{grantTeamMemberPath(target.ID), `{"key":"content.moderate","city_id":-1}`},
		{grantTeamMemberPath(target.ID), `{"key":"content.moderate","city_id":"1"}`},
		{grantTeamMemberPath(target.ID), `{"key":"unknown.permission","city_id":null}`},
		{grantTeamMemberPath(target.ID), `{"key":"unknown.permission","city_id":3}`},
		{grantTeamMemberPath(target.ID), `{"city_id":null}`},
		{grantTeamMemberPath(target.ID), `{}`},
		{grantTeamMemberPath(0), `{"key":"content.moderate","city_id":null}`},
		{fmt.Sprintf("/api/admin/team/%s/grants", "abc"), `{"key":"content.moderate","city_id":null}`},
	} {
		assertError(t, send(p.handler, http.MethodPost, tc.path, tc.body, p.ownerCookie), http.StatusBadRequest, "invalid")
	}

	if got := activeGrantCount(t, p.svc, target.ID); got != 1 {
		t.Fatalf("active grants after invalid grant attempts = %d, want 1", got)
	}
}

func TestGrant_Duplicate(t *testing.T) {
	p := adminTest(t)
	ensureTeamPermission(t, p.svc, service.PermContentModerate)
	target := testutil.Admin(t, p.svc.DB)
	manager := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	}, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID,
	})
	managerCookie := userSession(t, p.svc, manager.ID)

	cityBody := fmt.Sprintf(`{"key":"content.moderate","city_id":%d}`, p.ashford.CityID)
	globalBody := `{"key":"content.moderate","city_id":null}`

	decodeObject(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), cityBody, p.ownerCookie), http.StatusCreated)
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), cityBody, p.ownerCookie), http.StatusConflict, "conflict")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), cityBody, managerCookie), http.StatusConflict, "conflict")

	decodeObject(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), globalBody, managerCookie), http.StatusCreated)
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), globalBody, p.ownerCookie), http.StatusConflict, "conflict")

	if got := activeGrantCount(t, p.svc, target.ID); got != 2 {
		t.Fatalf("active grants after duplicate conflicts = %d, want 2", got)
	}

	// Once revoked, the permission can be granted again.
	rows := listTeam(t, p.handler, p.ownerCookie)
	perm := findPermissionRow(teamPermissions(findTeamMember(rows, target.ID)), service.PermContentModerate, &p.ashford.CityID)
	assertDone(t, p.handler, http.MethodDelete, revokeTeamGrantPath(uint(perm["id"].(float64))), "", managerCookie)
	decodeObject(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), cityBody, managerCookie), http.StatusCreated)
	if got := activeGrantCount(t, p.svc, target.ID); got != 2 {
		t.Fatalf("active grants after re-grant = %d, want 2", got)
	}
}

func TestGrant_ActorLacksPermission(t *testing.T) {
	p := adminTest(t)
	ensureTeamPermission(t, p.svc, service.PermContentModerate)
	ensureTeamPermission(t, p.svc, service.PermStatsView)
	ensureTeamPermission(t, p.svc, service.PermAdminsManage)
	target := testutil.Admin(t, p.svc.DB)

	// Has admins.manage, but not content.moderate.
	onlyManage := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	})
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), `{"key":"content.moderate","city_id":null}`, userSession(t, p.svc, onlyManage.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), fmt.Sprintf(`{"key":"content.moderate","city_id":%d}`, p.ashford.CityID), userSession(t, p.svc, onlyManage.ID)), http.StatusForbidden, "not_allowed")

	// Has content.moderate for Ashford, but not globally or for Briar.
	ashfordManager := testutil.Admin(t, p.svc.DB)
	testutil.Grant(t, p.svc.DB, ashfordManager, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	})
	testutil.Grant(t, p.svc.DB, ashfordManager, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID, CityID: &p.ashford.CityID,
	})
	ashfordCookie := userSession(t, p.svc, ashfordManager.ID)

	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), `{"key":"content.moderate","city_id":null}`, ashfordCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), fmt.Sprintf(`{"key":"content.moderate","city_id":%d}`, p.briar.CityID), ashfordCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), fmt.Sprintf(`{"key":"stats.view","city_id":%d}`, p.ashford.CityID), ashfordCookie), http.StatusForbidden, "not_allowed")

	// Holding the key itself, but without admins.manage, is also refused.
	moderator := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID,
	})
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), `{"key":"content.moderate","city_id":null}`, userSession(t, p.svc, moderator.ID)), http.StatusForbidden, "not_allowed")

	if got := activeGrantCount(t, p.svc, target.ID); got != 0 {
		t.Fatalf("unauthorized grants created = %d, want 0", got)
	}

	// Same scope is allowed and returns 201.
	sameScope := decodeObject(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), fmt.Sprintf(`{"key":"content.moderate","city_id":%d}`, p.ashford.CityID), ashfordCookie), http.StatusCreated)
	if len(sameScope) != 0 {
		t.Fatalf("grant body = %v", sameScope)
	}

	// Self-grants and grants to the owner are refused even for a full manager.
	ownerManager := testutil.Admin(t, p.svc.DB)
	testutil.Grant(t, p.svc.DB, ownerManager, testutil.AdminGrantSpec{PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID})
	testutil.Grant(t, p.svc.DB, ownerManager, testutil.AdminGrantSpec{PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID})
	ownerManagerCookie := userSession(t, p.svc, ownerManager.ID)
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(ashfordManager.ID), `{"key":"content.moderate","city_id":null}`, ashfordCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(ownerManager.ID), `{"key":"content.moderate","city_id":null}`, ownerManagerCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(p.owner.ID), `{"key":"content.moderate","city_id":null}`, p.ownerCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(p.writer.ID), `{"key":"content.moderate","city_id":null}`, p.ownerCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(999999), `{"key":"content.moderate","city_id":null}`, p.ownerCookie), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID), `{"key":"content.moderate","city_id":null}`, nil), http.StatusUnauthorized, "unauthorized")
}

func TestRevoke_Valid(t *testing.T) {
	p := adminTest(t)
	actor := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	}, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID,
	})
	actorCookie := userSession(t, p.svc, actor.ID)

	target := testutil.Admin(t, p.svc.DB)
	cityGrant := testutil.Grant(t, p.svc.DB, target, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID, CityID: &p.ashford.CityID,
	})
	globalGrant := testutil.Grant(t, p.svc.DB, target, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID,
	})

	assertDone(t, p.handler, http.MethodDelete, revokeTeamGrantPath(cityGrant.ID), "", actorCookie)

	var stored models.AdminGrant
	if err := p.svc.DB.First(&stored, cityGrant.ID).Error; err != nil {
		t.Fatalf("find revoked grant: %v", err)
	}
	if stored.RevokedAt == nil {
		t.Fatal("revoked_at must be set after revoke")
	}
	if active := activeGrantCount(t, p.svc, target.ID); active != 1 {
		t.Fatalf("active grants after revoking one = %d, want 1", active)
	}
	access, err := p.svc.Access(target.ID)
	if err != nil || len(access.Permissions) != 1 || access.Permissions[0].ID != int64(globalGrant.ID) {
		t.Fatalf("target Access after revoke = %+v, err %v", access, err)
	}
	assertDecisionLogged(t, p.svc, actor.ID, target.ID, "admin_permission_revoked")

	// Revoking the global grant too leaves no permissions on the admin.
	assertDone(t, p.handler, http.MethodDelete, revokeTeamGrantPath(globalGrant.ID), "", p.ownerCookie)
	if rows := listTeam(t, p.handler, p.ownerCookie); len(teamPermissions(findTeamMember(rows, target.ID))) != 0 {
		t.Fatalf("permissions of admin after revoking all = %v", teamPermissions(findTeamMember(rows, target.ID)))
	}
}

func TestRevoke_OwnGrant(t *testing.T) {
	p := adminTest(t)
	admin := testutil.Admin(t, p.svc.DB)
	manageGrant := testutil.Grant(t, p.svc.DB, admin, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	})
	ownGrant := testutil.Grant(t, p.svc.DB, admin, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID,
	})
	adminCookie := userSession(t, p.svc, admin.ID)

	assertError(t, send(p.handler, http.MethodDelete, revokeTeamGrantPath(ownGrant.ID), "", adminCookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, revokeTeamGrantPath(manageGrant.ID), "", adminCookie), http.StatusForbidden, "not_allowed")
	if activeGrantCount(t, p.svc, admin.ID) != 2 {
		t.Fatal("self revoke removed an active grant")
	}

	// Somebody else holding admins.manage and content.moderate can revoke it.
	other := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	}, testutil.AdminGrantSpec{
		PermissionKey: service.PermContentModerate, GrantedByID: p.owner.ID,
	})
	otherCookie := userSession(t, p.svc, other.ID)
	assertDone(t, p.handler, http.MethodDelete, revokeTeamGrantPath(ownGrant.ID), "", otherCookie)
	if activeGrantCount(t, p.svc, admin.ID) != 1 {
		t.Fatal("authorized revoke by another admin did not take effect")
	}
}

func TestRevoke_ScopeAndTargets(t *testing.T) {
	p := adminTest(t)
	ensureTeamPermission(t, p.svc, service.PermStatsView)
	ensureTeamPermission(t, p.svc, service.PermContentModerate)
	target := testutil.Admin(t, p.svc.DB)
	globalStats := testutil.Grant(t, p.svc.DB, target, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID,
	})
	cityStats := testutil.Grant(t, p.svc.DB, target, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID, CityID: &p.ashford.CityID,
	})

	// City-scoped manager cannot revoke a wider (global) grant, only the city one.
	cityManager := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermAdminsManage, GrantedByID: p.owner.ID,
	}, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID, CityID: &p.ashford.CityID,
	})
	cityManagerCookie := userSession(t, p.svc, cityManager.ID)
	assertError(t, send(p.handler, http.MethodDelete, revokeTeamGrantPath(globalStats.ID), "", cityManagerCookie), http.StatusForbidden, "not_allowed")
	assertDone(t, p.handler, http.MethodDelete, revokeTeamGrantPath(cityStats.ID), "", cityManagerCookie)

	// Missing admins.manage, missing grant, bad IDs, guests and second revoke.
	noManage := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID,
	})
	assertError(t, send(p.handler, http.MethodDelete, revokeTeamGrantPath(globalStats.ID), "", userSession(t, p.svc, noManage.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodDelete, revokeTeamGrantPath(999999), "", p.ownerCookie), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodDelete, revokeTeamGrantPath(0), "", p.ownerCookie), http.StatusBadRequest, "invalid")
	assertError(t, send(p.handler, http.MethodDelete, "/api/admin/grants/xyz", "", p.ownerCookie), http.StatusBadRequest, "invalid")
	assertError(t, send(p.handler, http.MethodDelete, revokeTeamGrantPath(globalStats.ID), "", nil), http.StatusUnauthorized, "unauthorized")
	assertDone(t, p.handler, http.MethodDelete, revokeTeamGrantPath(globalStats.ID), "", p.ownerCookie)
	assertError(t, send(p.handler, http.MethodDelete, revokeTeamGrantPath(globalStats.ID), "", p.ownerCookie), http.StatusConflict, "conflict")
}

func TestGrant_CityIDTooLarge(t *testing.T) {
	p := adminTest(t)
	ensureTeamPermission(t, p.svc, service.PermContentModerate)
	target := testutil.Admin(t, p.svc.DB)
	assertError(t, send(p.handler, http.MethodPost, grantTeamMemberPath(target.ID),
		`{"key":"content.moderate","city_id":18446744073709551615}`, p.ownerCookie), http.StatusNotFound, "not_found")
}
