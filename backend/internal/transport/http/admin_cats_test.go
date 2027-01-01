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

// paidCat stores a cat of the writer in Ashford, unnamed, and its paid donation.
func (p adminPlaces) paidCat(t *testing.T, name string) (models.Cat, models.Donation) {
	t.Helper()
	cat := httpCat(t, p.svc, p.writer, p.ashford, name, true, testNow.Add(20*24*time.Hour))
	if err := p.svc.DB.Create(&cat).Error; err != nil {
		t.Fatal(err)
	}
	days, paid := 30, testNow
	donation := models.Donation{
		UserID: p.writer.ID, Kind: "cat", Status: "paid", Amount: 240_000, Days: &days, Anonymous: true,
		CatID: &cat.ID, CreatedAt: testNow, FinishedAt: &paid,
	}
	if err := p.svc.DB.Create(&donation).Error; err != nil {
		t.Fatal(err)
	}
	return cat, donation
}

func TestDonationsManage_Permission(t *testing.T) {
	p := adminTest(t)
	cat, donation := p.paidCat(t, "Milo")
	requests := []struct {
		method, path, body string
		status             int
	}{
		{http.MethodGet, "/api/admin/cats", "", http.StatusOK},
		{http.MethodGet, "/api/admin/donations", "", http.StatusOK},
		{http.MethodGet, fmt.Sprintf("/api/admin/donations/%d", donation.ID), "", http.StatusOK},
		{http.MethodGet, "/api/admin/income", "", http.StatusOK},
		{http.MethodPatch, fmt.Sprintf("/api/admin/cats/%d", cat.ID), `{"name":"Leo"}`, http.StatusOK},
		{http.MethodPut, "/api/admin/cats/prices/lion", `{"weekly_price":70000}`, http.StatusNoContent},
		{http.MethodPost, fmt.Sprintf("/api/admin/donations/%d/delete", donation.ID), `{"reason":"Mistake"}`, http.StatusOK},
	}
	without := p.admin(t, nil, service.PermReportsReview, service.PermSettingsManage)
	for _, r := range requests {
		assertError(t, send(p.handler, r.method, r.path, r.body, nil), http.StatusUnauthorized, "unauthorized")
		assertError(t, send(p.handler, r.method, r.path, r.body, without), http.StatusForbidden, "not_allowed")
		if got := send(p.handler, r.method, r.path, r.body, p.ownerCookie); got.Code != r.status {
			t.Errorf("owner: %s %s = %d; want %d", r.method, r.path, got.Code, r.status)
		}
	}
	with := p.admin(t, nil, service.PermDonationsManage)
	if got := send(p.handler, http.MethodGet, "/api/admin/cats", "", with); got.Code != http.StatusOK {
		t.Errorf("with the permission = %d", got.Code)
	}

	// It works for every city or not at all.
	target := testutil.Admin(t, p.svc.DB)
	path := grantTeamMemberPath(target.ID)
	assertError(t, send(p.handler, http.MethodPost, path, fmt.Sprintf(`{"key":"donations.manage","city_id":%d}`, p.ashford.CityID), p.ownerCookie), http.StatusBadRequest, "invalid")
	decodeObject(t, send(p.handler, http.MethodPost, path, `{"key":"donations.manage","city_id":null}`, p.ownerCookie), http.StatusCreated)
}

func TestAdminCats_Shape(t *testing.T) {
	p := adminTest(t)
	cat, donation := p.paidCat(t, "Milo")
	cookie := p.admin(t, nil, service.PermDonationsManage)
	catKeys := append([]string{"anonymous", "hidden_reason", "paid", "donation_id"}, catShapeKeys...)
	donationKeys := []string{"id", "kind", "status", "amount", "days", "anonymous", "created_at", "person", "cat", "deleted"}

	page := decodeObject(t, send(p.handler, http.MethodGet, "/api/admin/cats?limit=5", "", cookie), http.StatusOK)
	assertKeys(t, page, "items", "total")
	found := page["items"].([]any)[0].(map[string]any)
	assertKeys(t, found, catKeys...)
	owner := found["owner"].(map[string]any)
	assertKeys(t, owner, "id", "display_name")
	if owner["id"] != float64(p.writer.ID) || found["paid"] != 240_000.0 || found["donation_id"] != float64(donation.ID) {
		t.Errorf("cat = %v", found)
	}

	list := decodeObject(t, send(p.handler, http.MethodGet, "/api/admin/donations?status=paid", "", cookie), http.StatusOK)
	assertKeys(t, list["items"].([]any)[0].(map[string]any), donationKeys...)
	empty := decodeObject(t, send(p.handler, http.MethodGet, "/api/admin/donations?query=nothing", "", cookie), http.StatusOK)
	if items, ok := empty["items"].([]any); !ok || len(items) != 0 {
		t.Errorf("empty list = %v", empty["items"])
	}
	path := fmt.Sprintf("/api/admin/donations/%d", donation.ID)
	detail := decodeObject(t, send(p.handler, http.MethodPost, path+"/delete", `{"reason":"Mistake"}`, cookie), http.StatusOK)
	assertKeys(t, detail, append(donationKeys, "events")...)
	assertKeys(t, detail["cat"].(map[string]any), catKeys...)
	assertKeys(t, detail["deleted"].(map[string]any), "reason", "by", "at")
	events := detail["events"].([]any)
	if len(events) != 3 {
		t.Fatalf("events = %v", events)
	}
	assertKeys(t, events[0].(map[string]any), "at", "what", "by", "text")
	if events[0].(map[string]any)["by"] != nil {
		t.Errorf("the giver is named in the events: %v", events[0])
	}
	assertError(t, send(p.handler, http.MethodPost, path+"/delete", `{"reason":"Mistake"}`, cookie), http.StatusConflict, "conflict")
	assertKeys(t, decodeObject(t, send(p.handler, http.MethodGet, "/api/admin/income", "", cookie), http.StatusOK), "this_month", "total", "gifts", "cats")

	catPath := fmt.Sprintf("/api/admin/cats/%d", cat.ID)
	for _, body := range []string{`{}`, `{"hidden":true}`, `{"name":"Leo","ends_at":"tomorrow"}`, `{"name":"Leo","colour":"red"}`} {
		assertError(t, send(p.handler, http.MethodPatch, catPath, body, cookie), http.StatusBadRequest, "invalid")
	}
	assertError(t, send(p.handler, http.MethodPatch, "/api/admin/cats/999999", `{"name":"Leo"}`, cookie), http.StatusNotFound, "not_found")
	for _, body := range []string{`{}`, `{"weekly_price":1500.5}`, `{"weekly_price":"70000"}`, `{"weekly_price":999}`} {
		assertError(t, send(p.handler, http.MethodPut, "/api/admin/cats/prices/lion", body, cookie), http.StatusBadRequest, "invalid")
	}
	assertError(t, send(p.handler, http.MethodPut, "/api/admin/cats/prices/unicorn", `{"weekly_price":70000}`, cookie), http.StatusBadRequest, "invalid")
}

func TestReportCat_Statuses(t *testing.T) {
	p := adminTest(t)
	cat, _ := p.paidCat(t, "Milo")
	path := func(id uint) string { return fmt.Sprintf("/api/cats/%d/reports", id) }
	cookie := userSession(t, p.svc, p.reporter.ID)
	report := func(id uint, cookie *http.Cookie) int {
		return send(p.handler, http.MethodPost, path(id), spamReport, cookie).Code
	}

	assertError(t, send(p.handler, http.MethodPost, path(cat.ID), `{"reason":""}`, cookie), http.StatusBadRequest, "invalid")
	assertError(t, send(p.handler, http.MethodPost, path(cat.ID), spamReport, userSession(t, p.svc, p.writer.ID)), http.StatusForbidden, "not_allowed")
	if got := report(cat.ID, cookie); got != http.StatusCreated {
		t.Fatalf("report = %d; want 201", got)
	}
	assertError(t, send(p.handler, http.MethodPost, path(cat.ID), spamReport, cookie), http.StatusConflict, "conflict")

	hidden, _ := p.paidCat(t, "Hidden")
	gone, _ := p.paidCat(t, "Gone")
	for id, change := range map[uint]map[string]any{
		hidden.ID: {"hidden_reason": "Why"}, gone.ID: {"ends_at": testNow.Add(-time.Hour)},
	} {
		if err := p.svc.DB.Model(&models.Cat{}).Where("id = ?", id).Updates(change).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []uint{hidden.ID, gone.ID, 999_999} {
		if got := report(id, cookie); got != http.StatusNotFound {
			t.Errorf("report about cat %d = %d; want 404", id, got)
		}
	}

	body := decodeObject(t, send(p.handler, http.MethodGet, "/api/admin/reports", "", p.ownerCookie), http.StatusOK)
	found := body["items"].([]any)[0].(map[string]any)
	if found["kind"] != "cat" || found["content"] != nil || found["user"] != nil ||
		found["cat"].(map[string]any)["id"] != float64(cat.ID) || found["open_reports"] != 1.0 {
		t.Errorf("report = %v", found)
	}
	stats := decodeObject(t, send(p.handler, http.MethodGet, "/api/admin/stats", "", p.ownerCookie), http.StatusOK)
	if stats["open_reports"] != 1.0 {
		t.Errorf("stats = %v", stats)
	}
}
