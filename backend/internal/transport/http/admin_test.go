package httpapi

import (
	"fmt"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

var reportKeys = []string{
	"id", "kind", "reason", "details", "status", "created_at", "decided_by", "decided_at",
	"reporter", "content", "cat", "user",
}

// adminPlaces is two open cities with an owner, a writer and a reporter.
type adminPlaces struct {
	handler                 http.Handler
	svc                     *service.Service
	ashford, briar          models.Neighborhood
	owner, writer, reporter models.User
	ownerCookie             *http.Cookie
}

func adminTest(t *testing.T) adminPlaces {
	t.Helper()
	handler, svc := authTest(t)
	p := adminPlaces{
		handler: handler, svc: svc,
		ashford: userTestPlace(t, svc, "open", "ashford", "market"),
		briar:   userTestPlace(t, svc, "open", "briar", "old-gate"),
		owner:   testutil.Owner(t, svc.DB), writer: testutil.User(t, svc.DB), reporter: testutil.User(t, svc.DB),
	}
	p.ownerCookie = userSession(t, svc, p.owner.ID)
	return p
}

// admin returns the session of a new admin with these permissions. Without a
// city they work everywhere.
func (p adminPlaces) admin(t *testing.T, cityID *uint, permissions ...string) *http.Cookie {
	t.Helper()
	admin := testutil.Admin(t, p.svc.DB)
	for _, key := range permissions {
		testutil.Grant(t, p.svc.DB, admin, testutil.AdminGrantSpec{PermissionKey: key, GrantedByID: p.owner.ID, CityID: cityID})
	}
	return userSession(t, p.svc, admin.ID)
}

func (p adminPlaces) post(t *testing.T, areaID uint, title string) models.Content {
	t.Helper()
	return scorePost(t, p.svc, p.writer.ID, areaID, title, 0, 0)
}

// report stores an open report by the reporter, this long before now.
func (p adminPlaces) report(t *testing.T, contentID, userID *uint, reason string, age time.Duration) models.Report {
	t.Helper()
	report := models.Report{
		ReporterID: p.reporter.ID, ContentID: contentID, TargetUserID: userID,
		Reason: reason, Status: "open", CreatedAt: testNow.Add(-age),
	}
	if err := p.svc.DB.Create(&report).Error; err != nil {
		t.Fatalf("create report: %v", err)
	}
	return report
}

// reportPost stores an open report about a new post.
func (p adminPlaces) reportPost(t *testing.T, areaID uint, title string) models.Report {
	t.Helper()
	post := p.post(t, areaID, title)
	return p.report(t, &post.ID, nil, "Spam", 0)
}

func (p adminPlaces) resolve(t *testing.T, id uint, upheld bool, cookie *http.Cookie) {
	t.Helper()
	assertDone(t, p.handler, http.MethodPost, resolvePath(id), fmt.Sprintf(`{"upheld":%t}`, upheld), cookie)
}

func (p adminPlaces) contentStatus(t *testing.T, id uint) string {
	t.Helper()
	var content models.Content
	if err := p.svc.DB.First(&content, id).Error; err != nil {
		t.Fatalf("find content: %v", err)
	}
	return content.Status
}

func resolvePath(id uint) string { return fmt.Sprintf("/api/admin/reports/%d/resolve", id) }

// assertReports lists reports and checks their IDs, their order and the total.
func assertReports(t *testing.T, handler http.Handler, query string, cookie *http.Cookie, want ...models.Report) []map[string]any {
	t.Helper()
	body := decodeObject(t, send(handler, http.MethodGet, "/api/admin/reports"+query, "", cookie), http.StatusOK)
	assertKeys(t, body, "items", "total")
	items := body["items"].([]any)
	got, wanted := []uint{}, []uint{}
	rows := make([]map[string]any, len(items))
	for i, item := range items {
		rows[i] = item.(map[string]any)
		assertKeys(t, rows[i], reportKeys...)
		got = append(got, uint(rows[i]["id"].(float64)))
	}
	for _, report := range want {
		wanted = append(wanted, report.ID)
	}
	if fmt.Sprint(got) != fmt.Sprint(wanted) || body["total"] != float64(len(want)) {
		t.Fatalf("reports %q = %v of %v, want %v", query, got, body["total"], wanted)
	}
	return rows
}

func assertStats(t *testing.T, handler http.Handler, cookie *http.Cookie, reports, applications, areas, banned float64) {
	t.Helper()
	body := decodeObject(t, send(handler, http.MethodGet, "/api/admin/stats", "", cookie), http.StatusOK)
	assertKeys(t, body, "open_reports", "pending_applications", "open_neighborhoods", "banned_users")
	if body["open_reports"] != reports || body["pending_applications"] != applications ||
		body["open_neighborhoods"] != areas || body["banned_users"] != banned {
		t.Fatalf("stats = %v, want %v, %v, %v, %v", body, reports, applications, areas, banned)
	}
}

// statsData adds reports in both cities and about a person, one application
// and one banned user.
func (p adminPlaces) statsData(t *testing.T) {
	t.Helper()
	db := p.svc.DB
	first, second := p.post(t, p.ashford.ID, "first"), p.post(t, p.briar.ID, "second")
	p.report(t, &first.ID, nil, "Spam", 0)
	p.report(t, &second.ID, nil, "Spam", 0)
	p.report(t, nil, &p.writer.ID, "Spam", 0)
	decided := p.reportPost(t, p.ashford.ID, "third")
	if err := db.Model(&decided).Update("status", "dismissed").Error; err != nil {
		t.Fatalf("decide report: %v", err)
	}
	userTestPlace(t, p.svc, "locked", "cedar", "harbour")
	for _, application := range []models.AdminApplication{
		{UserID: p.writer.ID, Message: "Please", Status: "pending"},
		{UserID: p.reporter.ID, Message: "Please", Status: "rejected"},
	} {
		if err := db.Create(&application).Error; err != nil {
			t.Fatalf("create application: %v", err)
		}
	}
	// Two active bans of one person, and one that has ended.
	past := testNow.Add(-time.Hour)
	testutil.Ban(t, db, p.writer, nil)
	testutil.Ban(t, db, p.writer, nil)
	testutil.Ban(t, db, p.reporter, &past)
}

func TestAdminStats_ReturnsCorrectCounts(t *testing.T) {
	p := adminTest(t)
	assertStats(t, p.handler, p.ownerCookie, 0, 0, 2, 0)
	p.statsData(t)
	assertStats(t, p.handler, p.ownerCookie, 3, 1, 2, 1)
	assertStats(t, p.handler, p.admin(t, nil, service.PermStatsView), 3, 1, 2, 1)
}

func TestAdminStats_CityScoped(t *testing.T) {
	p := adminTest(t)
	p.statsData(t)
	assertStats(t, p.handler, p.admin(t, &p.ashford.CityID, service.PermStatsView), 1, 1, 1, 1)
}

func TestAdminStats_NoPermission(t *testing.T) {
	p := adminTest(t)
	banned := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{PermissionKey: service.PermStatsView, GrantedByID: p.owner.ID})
	testutil.Ban(t, p.svc.DB, banned, nil)
	for _, path := range []string{"/api/admin/stats", "/api/admin/activity"} {
		assertError(t, send(p.handler, http.MethodGet, path, "", nil), http.StatusUnauthorized, "unauthorized")
		for name, cookie := range map[string]*http.Cookie{
			"user":             userSession(t, p.svc, p.writer.ID),
			"other permission": p.admin(t, nil, service.PermReportsReview),
			"banned admin":     userSession(t, p.svc, banned.ID),
		} {
			t.Run(name+path, func(t *testing.T) {
				assertError(t, send(p.handler, http.MethodGet, path, "", cookie), http.StatusForbidden, "not_allowed")
			})
		}
	}
}

func TestAdminActivity_ReturnsRecent(t *testing.T) {
	p := adminTest(t)
	titled, untitled := p.post(t, p.ashford.ID, "Dark stairs"), p.post(t, p.briar.ID, "")
	log := func(action string, contentID, userID *uint, age time.Duration) {
		t.Helper()
		if err := p.svc.DB.Create(&models.ModerationAction{
			ActorID: p.owner.ID, Action: action, ContentID: contentID, TargetUserID: userID, CreatedAt: testNow.Add(-age),
		}).Error; err != nil {
			t.Fatalf("create action: %v", err)
		}
	}
	list := func(cookie *http.Cookie) []string {
		t.Helper()
		rec := send(p.handler, http.MethodGet, "/api/admin/activity", "", cookie)
		var got []string
		for _, item := range decodeRows(t, rec) {
			assertKeys(t, item, "id", "actor", "action", "target", "place", "created_at")
			if item["actor"] != p.owner.DisplayName {
				t.Fatalf("actor = %v", item["actor"])
			}
			place := "-"
			if at, ok := item["place"].(map[string]any); ok {
				assertKeys(t, at, "city_slug", "neighborhood_slug")
				place = fmt.Sprintf("%v/%v", at["city_slug"], at["neighborhood_slug"])
			}
			got = append(got, fmt.Sprintf("%v %v %v", item["action"], item["target"], place))
		}
		return got
	}

	log("content_removed", &titled.ID, nil, 1*time.Hour)
	log("report_upheld", &untitled.ID, nil, 2*time.Hour)
	log("user_banned", nil, &p.writer.ID, 3*time.Hour)
	// The site has no words for these, and the ban has its own entry.
	log("report_upheld", nil, &p.writer.ID, 0)
	log("setting_updated", nil, nil, 0)
	log("admin_permission_granted", nil, &p.writer.ID, 0)

	removed, banned := "removed Dark stairs ashford/market", "banned "+p.writer.DisplayName+" -"
	want := []string{removed, "removed " + p.briar.Name + " briar/old-gate", banned}
	if got := list(p.ownerCookie); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("activity = %q, want %q", got, want)
	}
	want = []string{removed, banned}
	if got := list(p.admin(t, &p.ashford.CityID, service.PermStatsView)); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("activity in one city = %q, want %q", got, want)
	}

	for range 8 {
		log("ban_lifted", nil, &p.writer.ID, 0)
	}
	got := list(p.ownerCookie)
	if len(got) != 8 || got[7] != "unbanned "+p.writer.DisplayName+" -" {
		t.Fatalf("activity = %q, want the latest 8", got)
	}
}

func TestAdminReports_Open(t *testing.T) {
	p := adminTest(t)
	stairs, gate := p.post(t, p.ashford.ID, "Dark stairs"), p.post(t, p.briar.ID, "Gate")
	old := p.report(t, &stairs.ID, nil, "Spam", time.Hour)
	person := p.report(t, nil, &p.writer.ID, "Unkind", 0)
	fresh := p.report(t, &gate.ID, nil, "100% false", time.Minute)

	rows := assertReports(t, p.handler, "", p.ownerCookie, person, fresh, old)
	user, _ := rows[0]["user"].(map[string]any)
	assertKeys(t, user, "id", "display_name", "bio", "post_karma", "comment_karma", "contribution_count", "created_at", "role", "ban")
	if rows[0]["kind"] != "user" || rows[0]["content"] != nil || user["id"] != float64(p.writer.ID) ||
		user["contribution_count"] != 2.0 || user["role"] != "user" || user["ban"] != nil {
		t.Fatalf("report about a person = %v", rows[0])
	}
	content, _ := rows[2]["content"].(map[string]any)
	assertContentKeys(t, content)
	reporter, _ := rows[2]["reporter"].(map[string]any)
	if rows[2]["kind"] != "post" || rows[2]["user"] != nil || content["title"] != "Dark stairs" ||
		reporter["display_name"] != p.reporter.DisplayName || rows[2]["decided_by"] != nil || rows[2]["decided_at"] != nil {
		t.Fatalf("report about a post = %v", rows[2])
	}

	// A city admin sees neither other cities nor reports about people.
	assertReports(t, p.handler, "", p.admin(t, &p.ashford.CityID, service.PermReportsReview), old)
	assertError(t, send(p.handler, http.MethodGet, "/api/admin/reports", "", p.admin(t, nil, service.PermStatsView)),
		http.StatusForbidden, "not_allowed")

	for search, want := range map[string][]models.Report{
		"STAIRS":               {old},
		p.briar.Name:           {fresh},
		"unkind":               {person},
		"0%":                   {fresh},
		p.reporter.DisplayName: {person, fresh, old},
		p.writer.DisplayName:   {person},
		"nothing":              {},
	} {
		assertReports(t, p.handler, "?query="+url.QueryEscape(search), p.ownerCookie, want...)
	}
	for _, query := range []string{"?status=closed", "?kind=comment", "?query=%00"} {
		assertError(t, send(p.handler, http.MethodGet, "/api/admin/reports"+query, "", p.ownerCookie), http.StatusBadRequest, "invalid")
	}

	page := decodeObject(t, send(p.handler, http.MethodGet, "/api/admin/reports?limit=1&offset=1", "", p.ownerCookie), http.StatusOK)
	if items := page["items"].([]any); page["total"] != 3.0 || len(items) != 1 || items[0].(map[string]any)["id"] != float64(fresh.ID) {
		t.Fatalf("second page = %v", page)
	}

	// A deleted account takes the reports about it out of the list, and leaves
	// the ones it sent without a name.
	for _, user := range []models.User{p.writer, p.reporter} {
		if err := p.svc.DB.Delete(&user).Error; err != nil {
			t.Fatalf("delete user: %v", err)
		}
	}
	rows = assertReports(t, p.handler, "", p.ownerCookie, fresh, old)
	if content := rows[0]["content"].(map[string]any); rows[0]["reporter"] != nil || content["author"] != nil {
		t.Fatalf("report shows a deleted account: %v", rows[0])
	}
}

func TestAdminReports_Decided(t *testing.T) {
	p := adminTest(t)
	first, second, third := p.post(t, p.ashford.ID, "First"), p.post(t, p.ashford.ID, "Second"), p.post(t, p.ashford.ID, "Third")
	upheld := p.report(t, &first.ID, nil, "Spam", 0)
	dismissed := p.report(t, &second.ID, nil, "Spam", time.Hour)
	open := p.report(t, &third.ID, nil, "Spam", 0)
	p.resolve(t, upheld.ID, true, p.ownerCookie)
	p.svc.Now = func() time.Time { return testNow.Add(time.Minute) }
	p.resolve(t, dismissed.ID, false, p.ownerCookie)

	rows := assertReports(t, p.handler, "?status=decided", p.ownerCookie, dismissed, upheld)
	if rows[0]["status"] != "dismissed" || rows[0]["decided_by"] != p.owner.DisplayName || rows[0]["decided_at"] == nil {
		t.Fatalf("dismissed report = %v", rows[0])
	}
	// An admin can still read what was removed.
	content := rows[1]["content"].(map[string]any)
	if rows[1]["status"] != "upheld" || content["status"] != "removed" || content["title"] != "First" || content["author"] == nil {
		t.Fatalf("upheld report = %v", rows[1])
	}
	assertReports(t, p.handler, "?status=open", p.ownerCookie, open)
}

func TestAdminReports_KindFilter(t *testing.T) {
	p := adminTest(t)
	post := p.reportPost(t, p.ashford.ID, "Post")
	person := p.report(t, nil, &p.writer.ID, "Spam", 0)

	assertReports(t, p.handler, "?kind=post", p.ownerCookie, post)
	assertReports(t, p.handler, "?kind=user", p.ownerCookie, person)
	assertReports(t, p.handler, "?kind=cat", p.ownerCookie)
	assertReports(t, p.handler, "?kind=", p.ownerCookie, person, post)
}

func TestResolveReport_Uphold(t *testing.T) {
	p := adminTest(t)
	post, elsewhere := p.post(t, p.ashford.ID, "Post"), p.post(t, p.briar.ID, "Elsewhere")
	report, other := p.report(t, &post.ID, nil, "Spam", 0), p.report(t, &elsewhere.ID, nil, "Spam", 0)
	cookie := p.admin(t, &p.ashford.CityID, service.PermReportsReview)

	for _, body := range []string{`{}`, `{"upheld":null}`, `{"upheld":"yes"}`} {
		assertError(t, send(p.handler, http.MethodPost, resolvePath(report.ID), body, cookie), http.StatusBadRequest, "invalid")
	}
	upheld := `{"upheld":true}`
	assertError(t, send(p.handler, http.MethodPost, resolvePath(other.ID), upheld, cookie), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, resolvePath(999999), upheld, cookie), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodPost, resolvePath(report.ID), upheld, userSession(t, p.svc, p.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(p.handler, http.MethodPost, resolvePath(report.ID), upheld, nil), http.StatusUnauthorized, "unauthorized")

	p.resolve(t, report.ID, true, cookie)

	if got := p.contentStatus(t, post.ID); got != models.ContentStatusRemoved {
		t.Fatalf("content status = %s, want removed", got)
	}
	assertError(t, send(p.handler, http.MethodGet, contentPath(post.ID, ""), "", nil), http.StatusNotFound, "not_found")
}

func TestResolveReport_Dismiss(t *testing.T) {
	p := adminTest(t)
	post := p.post(t, p.ashford.ID, "Post")
	report := p.report(t, &post.ID, nil, "Spam", 0)

	p.resolve(t, report.ID, true, p.ownerCookie)
	p.resolve(t, report.ID, false, p.ownerCookie)
	if got := p.contentStatus(t, post.ID); got != models.ContentStatusVisible {
		t.Fatalf("content status = %s, want visible", got)
	}

	// Dismissing an open report does not bring back what was removed for
	// another reason.
	removed := userTestPost(t, p.svc, p.writer.ID, p.ashford.ID, models.ContentKindPost, models.ContentStatusRemoved, testNow)
	p.resolve(t, p.report(t, &removed.ID, nil, "Spam", 0).ID, false, p.ownerCookie)
	if got := p.contentStatus(t, removed.ID); got != models.ContentStatusRemoved {
		t.Fatalf("content status = %s, want removed", got)
	}
}

func TestResolveReport_UpholdUser(t *testing.T) {
	p := adminTest(t)
	report := p.report(t, nil, &p.writer.ID, "Unkind", 0)
	target := userSession(t, p.svc, p.writer.ID)

	assertError(t, send(p.handler, http.MethodPost, resolvePath(report.ID), `{"upheld":true}`, p.admin(t, nil, service.PermReportsReview)),
		http.StatusForbidden, "not_allowed")
	if me := getMe(t, p.handler, target); me["ban"] != nil {
		t.Fatalf("ban = %v, want none", me["ban"])
	}

	cookie := p.admin(t, nil, service.PermReportsReview, service.PermUsersBan)
	p.resolve(t, report.ID, true, cookie)
	ban, _ := getMe(t, p.handler, target)["ban"].(map[string]any)
	// The first ban lasts one day.
	ends, err := time.Parse(time.RFC3339, fmt.Sprint(ban["ends_at"]))
	if err != nil || ban["reason"] != "Unkind" || !ends.Equal(testNow.Add(day)) {
		t.Fatalf("ban = %v, %v", ban, err)
	}

	// Only somebody who may ban can take the ban back.
	assertError(t, send(p.handler, http.MethodPost, resolvePath(report.ID), `{"upheld":false}`, p.admin(t, nil, service.PermReportsReview)),
		http.StatusForbidden, "not_allowed")
	p.resolve(t, report.ID, false, cookie)
	if me := getMe(t, p.handler, target); me["ban"] != nil {
		t.Fatalf("ban = %v, want none", me["ban"])
	}

	// Nobody can ban the owner, also not through a report.
	about := p.report(t, nil, &p.owner.ID, "Unkind", 0)
	assertError(t, send(p.handler, http.MethodPost, resolvePath(about.ID), `{"upheld":true}`, cookie), http.StatusForbidden, "not_allowed")
	assertReports(t, p.handler, "", p.ownerCookie, about)
}

func TestResolveReport_AlreadySameStatus(t *testing.T) {
	p := adminTest(t)
	report := p.reportPost(t, p.ashford.ID, "Post")
	for _, upheld := range []bool{true, false} {
		p.resolve(t, report.ID, upheld, p.ownerCookie)
		assertError(t, send(p.handler, http.MethodPost, resolvePath(report.ID), fmt.Sprintf(`{"upheld":%t}`, upheld), p.ownerCookie),
			http.StatusConflict, "conflict")
	}
}
