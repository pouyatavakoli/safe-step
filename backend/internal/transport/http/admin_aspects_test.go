package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

const aspectsPath = "/api/admin/aspects"

func aspectPath(id any) string { return fmt.Sprintf("%s/%v", aspectsPath, id) }

// aspectAdminTest adds the default aspects, and a cookie of a person who may
// only manage them.
func aspectAdminTest(t *testing.T) (adminPlaces, []models.Aspect, *http.Cookie) {
	t.Helper()
	p := adminTest(t)
	aspects := models.DefaultAspects()
	if err := p.svc.DB.Create(&aspects).Error; err != nil {
		t.Fatalf("create aspects: %v", err)
	}
	return p, aspects, p.admin(t, nil, service.PermSafetyManage)
}

func storedAspects(t *testing.T, svc *service.Service) []models.Aspect {
	t.Helper()
	var aspects []models.Aspect
	if err := svc.DB.Order("sort_order, id").Find(&aspects).Error; err != nil {
		t.Fatalf("list aspects: %v", err)
	}
	return aspects
}

func aspectLabels(rows []map[string]any) string {
	labels := make([]string, 0, len(rows))
	for _, row := range rows {
		labels = append(labels, fmt.Sprint(row["label"]))
	}
	return strings.Join(labels, ",")
}

// runPair sends two requests at the same time and returns their status codes.
func runPair(handler http.Handler, method, path, bodyA, bodyB string, cookie *http.Cookie) (int, int) {
	start := make(chan struct{})
	codes := [2]int{}
	var wg sync.WaitGroup
	for i, body := range []string{bodyA, bodyB} {
		wg.Add(1)
		go func(i int, body string) {
			defer wg.Done()
			<-start
			codes[i] = send(handler, method, path, body, cookie).Code
		}(i, body)
	}
	close(start)
	wg.Wait()
	return codes[0], codes[1]
}

func TestAdminAspects_ListsInactiveToo(t *testing.T) {
	p, aspects, cookie := aspectAdminTest(t)
	rows := decodeRows(t, send(p.handler, http.MethodPatch, aspectPath(aspects[2].ID), `{"is_active":false}`, cookie))
	if len(rows) != 8 || rows[2]["key"] != "phone" || rows[2]["is_active"] != false {
		t.Fatalf("answer to PATCH = %v", rows)
	}
	all := decodeRows(t, send(p.handler, http.MethodGet, aspectsPath, "", cookie))
	if len(all) != 8 || all[2]["is_active"] != false {
		t.Fatalf("admin aspects = %v", all)
	}
	assertKeys(t, all[0], "id", "key", "label", "is_active", "sort_order")

	public := decodeRows(t, send(p.handler, http.MethodGet, "/api/aspects", "", nil))
	if got := aspectLabels(public); strings.Contains(got, "Phone") || len(public) != 7 {
		t.Fatalf("public aspects = %s", got)
	}
	assertKeys(t, public[0], "id", "key", "label", "is_active", "sort_order")
}

func TestAddAspect_Valid(t *testing.T) {
	p, _, cookie := aspectAdminTest(t)
	rec := send(p.handler, http.MethodPost, aspectsPath, `{"label":"  Stray dogs  "}`, cookie)
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d %q; want 201", rec.Code, rec.Body.String())
	}
	stored := storedAspects(t, p.svc)
	last := stored[len(stored)-1]
	if len(stored) != 9 || last.Label != "Stray dogs" || last.Key != "aspect_9" || last.SortOrder != 9 || !last.IsActive {
		t.Fatalf("aspects = %+v", stored)
	}
	if !strings.Contains(rec.Body.String(), "Stray dogs") || !strings.Contains(rec.Body.String(), "Daytime safety") {
		t.Fatalf("answer = %s; want the full list", rec.Body.String())
	}
}

func TestAspects_DuplicateLabel(t *testing.T) {
	p, aspects, cookie := aspectAdminTest(t)
	assertError(t, send(p.handler, http.MethodPost, aspectsPath, `{"label":" night SAFETY "}`, cookie), http.StatusConflict, "conflict")
	assertError(t, send(p.handler, http.MethodPatch, aspectPath(aspects[0].ID), `{"label":"Night safety"}`, cookie), http.StatusConflict, "conflict")
	// Its own label is no duplicate, also in another case.
	rows := decodeRows(t, send(p.handler, http.MethodPatch, aspectPath(aspects[1].ID), `{"label":"NIGHT safety"}`, cookie))
	if rows[1]["label"] != "NIGHT safety" || rows[1]["key"] != "night" || rows[1]["is_active"] != true {
		t.Fatalf("aspect after a new label = %v", rows[1])
	}
}

func TestAspects_Simultaneous(t *testing.T) {
	p, aspects, cookie := aspectAdminTest(t)
	for round := range 10 {
		body := fmt.Sprintf(`{"label":"Same %d"}`, round)
		a, b := runPair(p.handler, http.MethodPost, aspectsPath, body, body, cookie)
		if a+b != http.StatusCreated+http.StatusConflict {
			t.Fatalf("round %d statuses = %d and %d; want 201 and 409", round, a, b)
		}
		a, b = runPair(p.handler, http.MethodPost, aspectsPath,
			fmt.Sprintf(`{"label":"One %d"}`, round), fmt.Sprintf(`{"label":"Two %d"}`, round), cookie)
		if a != http.StatusCreated || b != http.StatusCreated {
			t.Fatalf("round %d statuses = %d and %d; want 201 twice", round, a, b)
		}
		a, b = runPair(p.handler, http.MethodPatch, aspectPath(aspects[0].ID),
			fmt.Sprintf(`{"label":"Day %d"}`, round), fmt.Sprintf(`{"is_active":%t}`, round%2 == 1), cookie)
		stored := storedAspects(t, p.svc)[0]
		if a != http.StatusOK || b != http.StatusOK || stored.Label != fmt.Sprintf("Day %d", round) || stored.IsActive != (round%2 == 1) {
			t.Fatalf("round %d lost a change: %d, %d, %+v", round, a, b, stored)
		}
	}
	seen := map[int]bool{}
	for _, aspect := range storedAspects(t, p.svc) {
		if seen[aspect.SortOrder] {
			t.Fatalf("two aspects have position %d", aspect.SortOrder)
		}
		seen[aspect.SortOrder] = true
	}
}

func TestAspects_Authorization(t *testing.T) {
	p, aspects, _ := aspectAdminTest(t)
	banned := testutil.Admin(t, p.svc.DB, testutil.AdminGrantSpec{PermissionKey: service.PermSafetyManage, GrantedByID: p.owner.ID})
	testutil.Ban(t, p.svc.DB, banned, nil)
	cookies := map[string]*http.Cookie{
		"ordinary person":  userSession(t, p.svc, p.writer.ID),
		"other permission": p.admin(t, nil, service.PermSettingsManage),
		// safety.manage works only everywhere, not for one city.
		"one city": p.admin(t, &p.ashford.CityID, service.PermSafetyManage),
		"banned":   userSession(t, p.svc, banned.ID),
	}
	for _, request := range []struct{ method, path, body string }{
		{http.MethodGet, aspectsPath, ""},
		{http.MethodPost, aspectsPath, `{"label":"New"}`},
		{http.MethodPatch, aspectPath(aspects[0].ID), `{"label":"New"}`},
	} {
		assertError(t, send(p.handler, request.method, request.path, request.body, nil), http.StatusUnauthorized, "unauthorized")
		for name, cookie := range cookies {
			t.Log(request.method, name)
			assertError(t, send(p.handler, request.method, request.path, request.body, cookie), http.StatusForbidden, "not_allowed")
		}
	}
	if got := storedAspects(t, p.svc); len(got) != 8 || got[0] != aspects[0] {
		t.Fatalf("refused requests changed the aspects: %+v", got)
	}
}

func TestAspects_Invalid(t *testing.T) {
	p, aspects, cookie := aspectAdminTest(t)
	bad := []string{
		`{"label":""}`, `{"label":"   "}`, `{"label":7}`, `{"label":null}`, `{"label":"a\u0000b"}`,
		`{"label":"` + strings.Repeat("x", 61) + `"}`, `{"label":"A","key":"a"}`, `not json`, `{"label":"A"}{"label":"B"}`,
	}
	for _, body := range append([]string{`{}`}, bad...) {
		t.Log("POST", body)
		assertError(t, send(p.handler, http.MethodPost, aspectsPath, body, cookie), http.StatusBadRequest, "invalid")
	}
	for _, body := range append([]string{`{"is_active":"no"}`}, bad...) {
		t.Log("PATCH", body)
		assertError(t, send(p.handler, http.MethodPatch, aspectPath(aspects[0].ID), body, cookie), http.StatusBadRequest, "invalid")
	}
	assertError(t, send(p.handler, http.MethodPatch, aspectPath("abc"), `{}`, cookie), http.StatusBadRequest, "invalid")
	assertError(t, send(p.handler, http.MethodPatch, aspectPath(0), `{}`, cookie), http.StatusNotFound, "not_found")
	assertError(t, send(p.handler, http.MethodPatch, aspectPath(999999), `{}`, cookie), http.StatusNotFound, "not_found")
	if got := storedAspects(t, p.svc); len(got) != 8 || got[0] != aspects[0] {
		t.Fatalf("invalid requests changed the aspects: %+v", got)
	}
}
