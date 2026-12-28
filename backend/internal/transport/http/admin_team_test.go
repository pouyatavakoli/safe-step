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
	userTestPost(t, p.svc, p.writer.ID, p.ashford.ID, models.ContentKindPost, models.ContentStatusVisible, testNow)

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
