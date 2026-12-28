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

type safetyAdminFixture struct {
	adminPlaces
	dimension        models.SafetyDimension
	option1, option2 models.SafetyOption
}

func safetyAdminTest(t *testing.T) safetyAdminFixture {
	t.Helper()
	p := adminTest(t)

	dimension := models.SafetyDimension{
		Key: "what", Label: "What is the problem?", IsRequired: true, IsActive: true, SortOrder: 1,
	}
	if err := p.svc.DB.Create(&dimension).Error; err != nil {
		t.Fatalf("create dimension: %v", err)
	}
	option1 := models.SafetyOption{
		DimensionID: dimension.ID, Key: "theft", Label: "Theft or pickpocketing", IsActive: true, SortOrder: 1,
	}
	option2 := models.SafetyOption{
		DimensionID: dimension.ID, Key: "robbery", Label: "Robbery or threats", IsActive: true, SortOrder: 2,
	}
	for _, option := range []*models.SafetyOption{&option1, &option2} {
		if err := p.svc.DB.Create(option).Error; err != nil {
			t.Fatalf("create option: %v", err)
		}
	}
	return safetyAdminFixture{adminPlaces: p, dimension: dimension, option1: option1, option2: option2}
}

func safetyDimensionPath(id uint) string { return fmt.Sprintf("/api/admin/safety/dimensions/%d", id) }
func safetyOptionsPath(id uint) string {
	return fmt.Sprintf("/api/admin/safety/dimensions/%d/options", id)
}
func safetyOptionPath(id uint) string { return fmt.Sprintf("/api/admin/safety/options/%d", id) }

func safetyGetDimension(t *testing.T, svc *service.Service, id uint) models.SafetyDimension {
	t.Helper()
	var dimension models.SafetyDimension
	if err := svc.DB.First(&dimension, id).Error; err != nil {
		t.Fatalf("find dimension %d: %v", id, err)
	}
	return dimension
}

func safetyGetOption(t *testing.T, svc *service.Service, id uint) models.SafetyOption {
	t.Helper()
	var option models.SafetyOption
	if err := svc.DB.First(&option, id).Error; err != nil {
		t.Fatalf("find option %d: %v", id, err)
	}
	return option
}

func safetyManagerCookie(t *testing.T, f safetyAdminFixture) *http.Cookie {
	t.Helper()
	return f.admin(t, nil, service.PermSafetyManage)
}

func TestUpdateDimension_Valid(t *testing.T) {
	f := safetyAdminTest(t)
	cookie := safetyManagerCookie(t, f)

	assertDone(t, f.handler, http.MethodPatch, safetyDimensionPath(f.dimension.ID),
		`{"label":"  What kind of trouble?  ","is_active":false,"is_required":false}`, cookie)

	dim := safetyGetDimension(t, f.svc, f.dimension.ID)
	if dim.Label != "What kind of trouble?" || dim.IsActive || dim.IsRequired ||
		dim.Key != f.dimension.Key || dim.SortOrder != f.dimension.SortOrder {
		t.Fatalf("updated dimension = %+v", dim)
	}
	// The public dimensions list carries the active flag so the UI can hide it.
	public := decodeRows(t, send(f.handler, http.MethodGet, "/api/safety/dimensions", "", nil))
	if len(public) != 1 || public[0]["is_active"] != false || public[0]["label"] != "What kind of trouble?" {
		t.Fatalf("public dimensions after deactivating = %v", public)
	}

	// Partial bodies leave the other fields alone.
	assertDone(t, f.handler, http.MethodPatch, safetyDimensionPath(f.dimension.ID), `{"is_active":true}`, cookie)
	dim = safetyGetDimension(t, f.svc, f.dimension.ID)
	if dim.Label != "What kind of trouble?" || !dim.IsActive || dim.IsRequired {
		t.Fatalf("dimension after partial update = %+v", dim)
	}
	assertDone(t, f.handler, http.MethodPatch, safetyDimensionPath(f.dimension.ID), `{"is_required":true}`, cookie)
	dim = safetyGetDimension(t, f.svc, f.dimension.ID)
	if !dim.IsRequired || !dim.IsActive {
		t.Fatalf("dimension after is_required update = %+v", dim)
	}
	assertDone(t, f.handler, http.MethodPatch, safetyDimensionPath(f.dimension.ID), `{}`, cookie)
	if got := safetyGetDimension(t, f.svc, f.dimension.ID); got != dim {
		t.Fatalf("empty PATCH changed dimension: %+v -> %+v", dim, got)
	}
	if rows := decodeRows(t, send(f.handler, http.MethodGet, "/api/safety/dimensions", "", nil)); len(rows) != 1 || rows[0]["label"] != "What kind of trouble?" {
		t.Fatalf("public dimensions after reactivation = %v", rows)
	}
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

func TestUpdateDimension_Simultaneous(t *testing.T) {
	f := safetyAdminTest(t)
	cookie := safetyManagerCookie(t, f)
	path := safetyDimensionPath(f.dimension.ID)

	for round := 0; round < 20; round++ {
		// Reset to a known baseline so each round races a label change against a flag change.
		if err := f.svc.DB.Model(&models.SafetyDimension{}).Where("id = ?", f.dimension.ID).
			Updates(map[string]any{"label": "Old label", "is_active": true}).Error; err != nil {
			t.Fatalf("reset dimension in round %d: %v", round, err)
		}

		codeA, codeB := runPair(f.handler, http.MethodPatch, path, `{"label":"New"}`, `{"is_active":false}`, cookie)
		if codeA != http.StatusNoContent || codeB != http.StatusNoContent {
			t.Fatalf("round %d statuses = %d and %d, want 204 and 204", round, codeA, codeB)
		}
		dim := safetyGetDimension(t, f.svc, f.dimension.ID)
		if dim.Label != "New" || dim.IsActive {
			t.Fatalf("round %d lost an update: label = %q, is_active = %v, want %q and false", round, dim.Label, dim.IsActive, "New")
		}
	}
}

func TestAddOption_Simultaneous(t *testing.T) {
	f := safetyAdminTest(t)
	cookie := safetyManagerCookie(t, f)
	path := safetyOptionsPath(f.dimension.ID)

	for round := 0; round < 20; round++ {
		bodyA := fmt.Sprintf(`{"label":"Simultaneous A %d"}`, round)
		bodyB := fmt.Sprintf(`{"label":"Simultaneous B %d"}`, round)
		codeA, codeB := runPair(f.handler, http.MethodPost, path, bodyA, bodyB, cookie)
		if codeA != http.StatusCreated || codeB != http.StatusCreated {
			t.Fatalf("round %d statuses = %d and %d, want 201 and 201", round, codeA, codeB)
		}
	}

	var options []models.SafetyOption
	if err := f.svc.DB.Where("dimension_id = ?", f.dimension.ID).Find(&options).Error; err != nil {
		t.Fatalf("list options: %v", err)
	}
	// The fixture's two options plus 2 new options per round.
	if len(options) != 2+2*20 {
		t.Fatalf("options count = %d, want %d", len(options), 2+2*20)
	}
	sortOrders := make(map[int]bool, len(options))
	keys := make(map[string]bool, len(options))
	labels := make(map[string]int, len(options))
	for _, opt := range options {
		if sortOrders[opt.SortOrder] {
			t.Fatalf("duplicate sort_order %d among options", opt.SortOrder)
		}
		sortOrders[opt.SortOrder] = true
		if keys[opt.Key] {
			t.Fatalf("duplicate key %q among options", opt.Key)
		}
		keys[opt.Key] = true
		labels[opt.Label]++
	}
	for round := 0; round < 20; round++ {
		for _, label := range []string{
			fmt.Sprintf("Simultaneous A %d", round),
			fmt.Sprintf("Simultaneous B %d", round),
		} {
			if labels[label] != 1 {
				t.Fatalf("label %q count = %d, want 1", label, labels[label])
			}
		}
	}
}

func TestAddOption_SimultaneousDuplicate(t *testing.T) {
	f := safetyAdminTest(t)
	cookie := safetyManagerCookie(t, f)
	path := safetyOptionsPath(f.dimension.ID)

	for round := 0; round < 10; round++ {
		label := fmt.Sprintf("Duplicate race %d", round)
		body := fmt.Sprintf(`{"label":%q}`, label)
		codeA, codeB := runPair(f.handler, http.MethodPost, path, body, body, cookie)
		if (codeA != http.StatusCreated || codeB != http.StatusConflict) &&
			(codeA != http.StatusConflict || codeB != http.StatusCreated) {
			t.Fatalf("round %d statuses = %d and %d, want one 201 and one 409", round, codeA, codeB)
		}
		var count int64
		if err := f.svc.DB.Model(&models.SafetyOption{}).
			Where("dimension_id = ? AND label = ?", f.dimension.ID, label).Count(&count).Error; err != nil || count != 1 {
			t.Fatalf("round %d rows with label %q = %d, err %v; want 1", round, label, count, err)
		}
	}
}

func TestUpdateDimension_AuthorizationAndValidation(t *testing.T) {
	f := safetyAdminTest(t)
	path := safetyDimensionPath(f.dimension.ID)
	body := `{"label":"Relabelled"}`

	assertError(t, send(f.handler, http.MethodPatch, path, body, nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(f.handler, http.MethodPatch, path, body, userSession(t, f.svc, f.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodPatch, path, body, f.admin(t, nil, service.PermSettingsManage)), http.StatusForbidden, "not_allowed")
	// safety.manage is global-only, not city-scoped.
	assertError(t, send(f.handler, http.MethodPatch, path, body, f.admin(t, &f.ashford.CityID, service.PermSafetyManage)), http.StatusForbidden, "not_allowed")

	banned := testutil.Admin(t, f.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermSafetyManage, GrantedByID: f.owner.ID,
	})
	testutil.Ban(t, f.svc.DB, banned, nil)
	assertError(t, send(f.handler, http.MethodPatch, path, body, userSession(t, f.svc, banned.ID)), http.StatusForbidden, "not_allowed")

	assertError(t, send(f.handler, http.MethodPatch, safetyDimensionPath(999999), body, f.ownerCookie), http.StatusNotFound, "not_found")
	assertError(t, send(f.handler, http.MethodPatch, "/api/admin/safety/dimensions/abc", body, f.ownerCookie), http.StatusBadRequest, "invalid")
	assertError(t, send(f.handler, http.MethodPatch, "/api/admin/safety/dimensions/0", body, f.ownerCookie), http.StatusNotFound, "not_found")

	tooLong := `{"label":"` + strings.Repeat("x", 61) + `"}`
	for _, tc := range []struct {
		body string
		name string
	}{
		{`{"label":""}`, "empty"},
		{`{"label":"   "}`, "blank"},
		{`{"label":123}`, "number"},
		{`{"label":null}`, "null"},
		{`{"is_active":"false"}`, "string boolean"},
		{`{"is_required":1}`, "number boolean"},
		{`{"extra":true}`, "unknown field"},
		{`not json`, "malformed"},
		{`{"label":"A"}{"label":"B"}`, "two values"},
		{tooLong, "too long"},
		{`{"label":"a\u0000b"}`, "NUL"},
	} {
		assertError(t, send(f.handler, http.MethodPatch, path, tc.body, f.ownerCookie), http.StatusBadRequest, "invalid")
	}
	if got := safetyGetDimension(t, f.svc, f.dimension.ID); got != f.dimension {
		t.Fatalf("invalid requests changed dimension: %+v", got)
	}
}

func TestAddOption_Valid(t *testing.T) {
	f := safetyAdminTest(t)
	cookie := safetyManagerCookie(t, f)

	created := decodeObject(t, send(f.handler, http.MethodPost, safetyOptionsPath(f.dimension.ID), `{"label":"  Poor lighting  "}`, cookie), http.StatusCreated)
	if len(created) != 0 {
		t.Fatalf("add option body = %v, want {}", created)
	}

	var added models.SafetyOption
	if err := f.svc.DB.Where("dimension_id = ? AND label = ?", f.dimension.ID, "Poor lighting").First(&added).Error; err != nil {
		t.Fatalf("find added option: %v", err)
	}
	if added.SortOrder != 3 || !added.IsActive || added.Key == "" || added.Key == f.option1.Key || added.Key == f.option2.Key {
		t.Fatalf("added option = %+v, want active sort_order 3 and a fresh key", added)
	}

	// A second option continues the sort order.
	decodeObject(t, send(f.handler, http.MethodPost, safetyOptionsPath(f.dimension.ID), `{"label":"Flickering"}`, cookie), http.StatusCreated)
	next := safetyGetOption(t, f.svc, added.ID+1)
	if next.SortOrder != 4 || !next.IsActive || next.Key == added.Key {
		t.Fatalf("second added option = %+v", next)
	}

	public := decodeRows(t, send(f.handler, http.MethodGet, "/api/safety/dimensions", "", nil))
	if len(public) != 1 {
		t.Fatalf("public dimensions = %v", public)
	}
	options := public[0]["options"].([]any)
	if len(options) != 4 {
		t.Fatalf("public options = %v, want 4", options)
	}
	last := options[3].(map[string]any)
	if last["label"] != "Flickering" || last["sort_order"] != float64(4) || last["is_active"] != true {
		t.Fatalf("last public option = %v", last)
	}

	// An inactive option with a higher sort order still pushes the next one after it.
	inactive := models.SafetyOption{DimensionID: f.dimension.ID, Key: "legacy", Label: "Legacy", IsActive: false, SortOrder: 10}
	if err := f.svc.DB.Create(&inactive).Error; err != nil {
		t.Fatalf("create inactive option: %v", err)
	}
	decodeObject(t, send(f.handler, http.MethodPost, safetyOptionsPath(f.dimension.ID), `{"label":"After legacy"}`, cookie), http.StatusCreated)
	var afterLegacy models.SafetyOption
	if err := f.svc.DB.Where("dimension_id = ? AND label = ?", f.dimension.ID, "After legacy").First(&afterLegacy).Error; err != nil {
		t.Fatalf("find option after legacy: %v", err)
	}
	if afterLegacy.SortOrder != 11 {
		t.Fatalf("sort_order after inactive option = %d, want 11", afterLegacy.SortOrder)
	}
}

func TestAddOption_DuplicateLabel(t *testing.T) {
	f := safetyAdminTest(t)
	cookie := safetyManagerCookie(t, f)

	assertError(t, send(f.handler, http.MethodPost, safetyOptionsPath(f.dimension.ID), `{"label":"Theft or pickpocketing"}`, cookie), http.StatusConflict, "conflict")
	assertError(t, send(f.handler, http.MethodPost, safetyOptionsPath(f.dimension.ID), `{"label":"  Robbery or threats "}`, cookie), http.StatusConflict, "conflict")

	// The same label in another dimension is fine.
	other := models.SafetyDimension{Key: "when", Label: "When does it happen?", IsActive: true, SortOrder: 2}
	if err := f.svc.DB.Create(&other).Error; err != nil {
		t.Fatalf("create other dimension: %v", err)
	}
	decodeObject(t, send(f.handler, http.MethodPost, safetyOptionsPath(other.ID), `{"label":"Theft or pickpocketing"}`, cookie), http.StatusCreated)

	// Inactive options still block duplicate labels.
	assertDone(t, f.handler, http.MethodPatch, safetyOptionPath(f.option1.ID), `{"is_active":false}`, cookie)
	assertError(t, send(f.handler, http.MethodPost, safetyOptionsPath(f.dimension.ID), `{"label":"Theft or pickpocketing"}`, cookie), http.StatusConflict, "conflict")

	var count int64
	if err := f.svc.DB.Model(&models.SafetyOption{}).Where("dimension_id = ?", f.dimension.ID).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("options in dimension after duplicate conflicts = %d, err %v; want 2", count, err)
	}
}

func TestAddOption_AuthorizationAndValidation(t *testing.T) {
	f := safetyAdminTest(t)
	path := safetyOptionsPath(f.dimension.ID)
	body := `{"label":"New choice"}`

	assertError(t, send(f.handler, http.MethodPost, path, body, nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(f.handler, http.MethodPost, path, body, userSession(t, f.svc, f.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodPost, path, body, f.admin(t, &f.ashford.CityID, service.PermSafetyManage)), http.StatusForbidden, "not_allowed")

	assertError(t, send(f.handler, http.MethodPost, safetyOptionsPath(999999), body, f.ownerCookie), http.StatusNotFound, "not_found")
	assertError(t, send(f.handler, http.MethodPost, "/api/admin/safety/dimensions/abc/options", body, f.ownerCookie), http.StatusBadRequest, "invalid")
	assertError(t, send(f.handler, http.MethodPost, "/api/admin/safety/dimensions/0/options", body, f.ownerCookie), http.StatusNotFound, "not_found")

	tooLong := `{"label":"` + strings.Repeat("x", 61) + `"}`
	for _, tc := range []struct {
		body string
		name string
	}{
		{`{}`, "missing label"},
		{`{"label":""}`, "empty label"},
		{`{"label":"   "}`, "blank label"},
		{`{"label":7}`, "number label"},
		{`{"label":null}`, "null label"},
		{`{"label":"Valid","is_active":false}`, "unknown field"},
		{`not json`, "malformed"},
		{tooLong, "too long"},
		{`{"label":"a\u0000b"}`, "NUL"},
	} {
		assertError(t, send(f.handler, http.MethodPost, path, tc.body, f.ownerCookie), http.StatusBadRequest, "invalid")
	}

	var count int64
	if err := f.svc.DB.Model(&models.SafetyOption{}).Count(&count).Error; err != nil || count != 2 {
		t.Fatalf("options after invalid requests = %d, err %v; want 2", count, err)
	}
}

func TestUpdateOption_Valid(t *testing.T) {
	f := safetyAdminTest(t)
	cookie := safetyManagerCookie(t, f)

	assertDone(t, f.handler, http.MethodPatch, safetyOptionPath(f.option1.ID),
		`{"label":"  Pickpocketing  ","is_active":false}`, cookie)

	option := safetyGetOption(t, f.svc, f.option1.ID)
	if option.Label != "Pickpocketing" || option.IsActive ||
		option.Key != f.option1.Key || option.DimensionID != f.dimension.ID || option.SortOrder != f.option1.SortOrder {
		t.Fatalf("updated option = %+v", option)
	}
	// The public dimensions list carries the option's active flag too.
	public := decodeRows(t, send(f.handler, http.MethodGet, "/api/safety/dimensions", "", nil))
	if len(public) != 1 || len(public[0]["options"].([]any)) != 2 {
		t.Fatalf("public options = %v", public)
	}
	inactive := public[0]["options"].([]any)[0].(map[string]any)
	if inactive["label"] != "Pickpocketing" || inactive["is_active"] != false {
		t.Fatalf("inactive public option = %v", inactive)
	}

	assertDone(t, f.handler, http.MethodPatch, safetyOptionPath(f.option1.ID), `{"is_active":true}`, cookie)
	option = safetyGetOption(t, f.svc, f.option1.ID)
	if option.Label != "Pickpocketing" || !option.IsActive {
		t.Fatalf("option after partial update = %+v", option)
	}
	assertDone(t, f.handler, http.MethodPatch, safetyOptionPath(f.option1.ID), `{}`, cookie)
	if got := safetyGetOption(t, f.svc, f.option1.ID); got != option {
		t.Fatalf("empty PATCH changed option: %+v -> %+v", option, got)
	}
}

func TestUpdateOption_AuthorizationAndValidation(t *testing.T) {
	f := safetyAdminTest(t)
	path := safetyOptionPath(f.option1.ID)
	body := `{"label":"Relabelled"}`

	assertError(t, send(f.handler, http.MethodPatch, path, body, nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(f.handler, http.MethodPatch, path, body, userSession(t, f.svc, f.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodPatch, path, body, f.admin(t, nil, service.PermStatsView)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodPatch, path, body, f.admin(t, &f.ashford.CityID, service.PermSafetyManage)), http.StatusForbidden, "not_allowed")

	assertError(t, send(f.handler, http.MethodPatch, safetyOptionPath(999999), body, f.ownerCookie), http.StatusNotFound, "not_found")
	assertError(t, send(f.handler, http.MethodPatch, "/api/admin/safety/options/abc", body, f.ownerCookie), http.StatusBadRequest, "invalid")
	assertError(t, send(f.handler, http.MethodPatch, "/api/admin/safety/options/0", body, f.ownerCookie), http.StatusNotFound, "not_found")

	tooLong := `{"label":"` + strings.Repeat("x", 61) + `"}`
	for _, tc := range []struct {
		body string
		name string
	}{
		{`{"label":""}`, "empty"},
		{`{"label":"  "}`, "blank"},
		{`{"label":true}`, "boolean"},
		{`{"label":null}`, "null"},
		{`{"is_active":"yes"}`, "string boolean"},
		{`{"dimension_id":2}`, "unknown field"},
		{`not json`, "malformed"},
		{tooLong, "too long"},
		{`{"label":"a\u0000b"}`, "NUL"},
	} {
		assertError(t, send(f.handler, http.MethodPatch, path, tc.body, f.ownerCookie), http.StatusBadRequest, "invalid")
	}
	if got := safetyGetOption(t, f.svc, f.option1.ID); got != f.option1 {
		t.Fatalf("invalid requests changed option: %+v", got)
	}
}

func TestUpdateOption_Simultaneous(t *testing.T) {
	f := safetyAdminTest(t)
	cookie := safetyManagerCookie(t, f)
	path := safetyOptionPath(f.option1.ID)

	for round := 0; round < 20; round++ {
		if err := f.svc.DB.Model(&models.SafetyOption{}).Where("id = ?", f.option1.ID).
			Updates(map[string]any{"label": "Old option", "is_active": true}).Error; err != nil {
			t.Fatalf("reset option in round %d: %v", round, err)
		}

		codeA, codeB := runPair(f.handler, http.MethodPatch, path, `{"label":"New option"}`, `{"is_active":false}`, cookie)
		if codeA != http.StatusNoContent || codeB != http.StatusNoContent {
			t.Fatalf("round %d statuses = %d and %d, want 204 and 204", round, codeA, codeB)
		}
		opt := safetyGetOption(t, f.svc, f.option1.ID)
		if opt.Label != "New option" || opt.IsActive {
			t.Fatalf("round %d lost an update: label = %q, is_active = %v, want %q and false", round, opt.Label, opt.IsActive, "New option")
		}
	}
}

var adminDefaultSettings = []struct {
	key   string
	value float64
}{
	{"ban_base_days", 1},
	{"half_life_days", 180},
	{"max_timed_bans", 5},
	{"min_confirmations", 3},
	{"min_karma_to_apply", 100},
	{"min_ratings", 3},
	{"trust_max", 3},
}

func seedAdminSettings(t *testing.T, svc *service.Service) {
	t.Helper()
	for _, s := range adminDefaultSettings {
		setting := models.ScoringSetting{Key: s.key, Value: s.value, Description: "Test setting", UpdatedAt: testNow}
		if err := svc.DB.Create(&setting).Error; err != nil {
			t.Fatalf("create setting %q: %v", s.key, err)
		}
	}
}

func adminSettingPath(key string) string { return "/api/admin/settings/" + key }

func adminGetSetting(t *testing.T, svc *service.Service, key string) float64 {
	t.Helper()
	var setting models.ScoringSetting
	if err := svc.DB.Where("key = ?", key).First(&setting).Error; err != nil {
		t.Fatalf("find setting %q: %v", key, err)
	}
	return setting.Value
}

func TestGetSettings_Valid(t *testing.T) {
	f := safetyAdminTest(t)

	empty := send(f.handler, http.MethodGet, "/api/admin/settings", "", f.ownerCookie)
	if empty.Code != http.StatusOK || empty.Body.String() != "[]\n" {
		t.Fatalf("empty settings = %d %q, want 200 []", empty.Code, empty.Body.String())
	}

	seedAdminSettings(t, f.svc)
	rows := decodeRows(t, send(f.handler, http.MethodGet, "/api/admin/settings", "", f.ownerCookie))
	if len(rows) != len(adminDefaultSettings) {
		t.Fatalf("settings = %d, want %d: %v", len(rows), len(adminDefaultSettings), rows)
	}
	for i, row := range rows {
		assertKeys(t, row, "key", "value")
		if row["key"] != adminDefaultSettings[i].key || row["value"] != adminDefaultSettings[i].value {
			t.Fatalf("setting %d = %v, want %v", i, row, adminDefaultSettings[i])
		}
	}

	assertError(t, send(f.handler, http.MethodGet, "/api/admin/settings", "", nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(f.handler, http.MethodGet, "/api/admin/settings", "", userSession(t, f.svc, f.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodGet, "/api/admin/settings", "", f.admin(t, nil, service.PermSafetyManage)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodGet, "/api/admin/settings", "", f.admin(t, &f.ashford.CityID, service.PermSettingsManage)), http.StatusForbidden, "not_allowed")

	banned := testutil.Admin(t, f.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermSettingsManage, GrantedByID: f.owner.ID,
	})
	testutil.Ban(t, f.svc.DB, banned, nil)
	assertError(t, send(f.handler, http.MethodGet, "/api/admin/settings", "", userSession(t, f.svc, banned.ID)), http.StatusForbidden, "not_allowed")

	manager := f.admin(t, nil, service.PermSettingsManage)
	if got := decodeRows(t, send(f.handler, http.MethodGet, "/api/admin/settings", "", manager)); len(got) != len(adminDefaultSettings) {
		t.Fatalf("settings for settings.manage admin = %v", got)
	}
}

func TestUpdateSetting_Valid(t *testing.T) {
	f := safetyAdminTest(t)
	seedAdminSettings(t, f.svc)
	manager := testutil.Admin(t, f.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermSettingsManage, GrantedByID: f.owner.ID,
	})
	managerCookie := userSession(t, f.svc, manager.ID)

	assertDone(t, f.handler, http.MethodPut, adminSettingPath("trust_max"), `{"value":2.5}`, managerCookie)
	if got := adminGetSetting(t, f.svc, "trust_max"); got != 2.5 {
		t.Fatalf("trust_max = %v, want 2.5", got)
	}
	assertDone(t, f.handler, http.MethodPut, adminSettingPath("min_ratings"), `{"value":5}`, f.ownerCookie)
	if got := adminGetSetting(t, f.svc, "min_ratings"); got != 5 {
		t.Fatalf("min_ratings = %v, want 5", got)
	}

	settings := decodeRows(t, send(f.handler, http.MethodGet, "/api/admin/settings", "", f.ownerCookie))
	got := map[string]float64{}
	for _, row := range settings {
		got[row["key"].(string)] = row["value"].(float64)
	}
	if got["trust_max"] != 2.5 || got["min_ratings"] != 5 || got["half_life_days"] != 180 {
		t.Fatalf("settings after updates = %v", got)
	}

	var updates int64
	if err := f.svc.DB.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND action = ?", manager.ID, "setting_updated").Count(&updates).Error; err != nil || updates != 1 {
		t.Fatalf("setting_updated log entries for manager = %d, err %v; want 1", updates, err)
	}
}

func TestUpdateSetting_InvalidValue(t *testing.T) {
	f := safetyAdminTest(t)
	seedAdminSettings(t, f.svc)

	for _, tc := range []struct {
		key  string
		body string
	}{
		{"trust_max", `{}`},
		{"trust_max", `{"value":null}`},
		{"trust_max", `"3"`},
		{"trust_max", `{"value":"3"}`},
		{"trust_max", `{"value":true}`},
		{"trust_max", `{"value":0.24}`},
		{"trust_max", `{"value":0}`},
		{"trust_max", `{"value":-1}`},
		{"half_life_days", `{"value":0.5}`},
		{"half_life_days", `{"value":1.5}`}, // service requires a whole number
		{"min_ratings", `{"value":0}`},
		{"min_ratings", `{"value":2.5}`},
		{"min_confirmations", `{"value":0}`},
		{"min_confirmations", `{"value":0.5}`},
		{"ban_base_days", `{"value":0}`},
		{"max_timed_bans", `{"value":0}`}, // service requires a positive value
		{"max_timed_bans", `{"value":1.5}`},
		{"min_karma_to_apply", `{"value":0}`}, // service requires a positive value
		{"min_karma_to_apply", `{"value":-5}`},
		{"min_ratings", `{"value":100000000000}`},
		{"trust_max", `{"value":1e309}`},
		{"trust_max", `{"value":3,"extra":1}`},
		{"trust_max", `not json`},
		{"trust_max", `{"value":2}{"value":3}`},
	} {
		rec := send(f.handler, http.MethodPut, adminSettingPath(tc.key), tc.body, f.ownerCookie)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("case %q body %s = %d %q, want 400", tc.key, tc.body, rec.Code, rec.Body.String())
		}
		assertError(t, rec, http.StatusBadRequest, "invalid")
	}
	for _, s := range adminDefaultSettings {
		if got := adminGetSetting(t, f.svc, s.key); got != s.value {
			t.Fatalf("setting %q = %v after invalid attempts, want %v", s.key, got, s.value)
		}
	}
}

func TestUpdateSetting_UnknownKey(t *testing.T) {
	f := safetyAdminTest(t)
	seedAdminSettings(t, f.svc)

	for _, tc := range []struct {
		key  string
		body string
	}{
		{"unknown.setting", `{"value":3}`},
		{"donations.manage", `{"value":3}`},
		{"TRUST_MAX", `{"value":3}`},
		{"unknown.setting", `{}`},
		{"unknown.setting", `not json`},
	} {
		assertError(t, send(f.handler, http.MethodPut, adminSettingPath(tc.key), tc.body, f.ownerCookie), http.StatusNotFound, "not_found")
	}
	assertError(t, send(f.handler, http.MethodPut, "/api/admin/settings/a/b", `{"value":3}`, f.ownerCookie), http.StatusNotFound, "not_found")
	assertError(t, send(f.handler, http.MethodPut, adminSettingPath("unknown.setting"), `{"value":3}`, nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(f.handler, http.MethodPut, adminSettingPath("unknown.setting"), `{"value":3}`, userSession(t, f.svc, f.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodPut, adminSettingPath("unknown.setting"), `{"value":3}`, f.admin(t, nil, service.PermSafetyManage)), http.StatusForbidden, "not_allowed")
}

func TestUpdateSetting_Boundaries(t *testing.T) {
	// adminSettingRules must match frontend/src/lib/settings.ts settingRules from
	// PR #238: trust_max >= 0.25 (fractions allowed); every other setting an
	// integer >= 1. Checked directly because service.SaveSetting would otherwise
	// mask stale HTTP rules with the same 400 status.
	wantRules := map[string]adminSettingRule{
		"trust_max":          {min: 0.25},
		"half_life_days":     {min: 1, whole: true},
		"min_ratings":        {min: 1, whole: true},
		"min_confirmations":  {min: 1, whole: true},
		"ban_base_days":      {min: 1, whole: true},
		"max_timed_bans":     {min: 1, whole: true},
		"min_karma_to_apply": {min: 1, whole: true},
	}
	if len(adminSettingRules) != len(wantRules) {
		t.Fatalf("adminSettingRules has %d entries, want %d: %v", len(adminSettingRules), len(wantRules), adminSettingRules)
	}
	for key, want := range wantRules {
		got, ok := adminSettingRules[key]
		if !ok || got != want {
			t.Fatalf("adminSettingRules[%q] = %+v (present=%v), want %+v", key, got, ok, want)
		}
	}

	f := safetyAdminTest(t)
	seedAdminSettings(t, f.svc)
	manager := f.admin(t, nil, service.PermSettingsManage)

	wholeKeys := []string{
		"half_life_days", "min_ratings", "min_confirmations",
		"ban_base_days", "max_timed_bans", "min_karma_to_apply",
	}
	for _, cookie := range []*http.Cookie{f.ownerCookie, manager} {
		// Minimum values (1 for whole settings, 0.25 for trust_max) are accepted.
		assertDone(t, f.handler, http.MethodPut, adminSettingPath("trust_max"), `{"value":0.25}`, cookie)
		if got := adminGetSetting(t, f.svc, "trust_max"); got != 0.25 {
			t.Fatalf("trust_max minimum = %v, want 0.25", got)
		}
		for _, key := range wholeKeys {
			assertDone(t, f.handler, http.MethodPut, adminSettingPath(key), `{"value":1}`, cookie)
			if got := adminGetSetting(t, f.svc, key); got != 1 {
				t.Fatalf("%s minimum = %v, want 1", key, got)
			}
			// Whole values written with .0 are integers in JSON and JS.
			assertDone(t, f.handler, http.MethodPut, adminSettingPath(key), `{"value":2.0}`, cookie)
			if got := adminGetSetting(t, f.svc, key); got != 2 {
				t.Fatalf("%s value 2.0 = %v, want 2", key, got)
			}
		}
	}
	for _, key := range wholeKeys {
		assertDone(t, f.handler, http.MethodPut, adminSettingPath(key), `{"value":1}`, f.ownerCookie)
	}

	// Fractions above the minimum are valid for trust_max only.
	for _, body := range []string{`{"value":0.3}`, `{"value":0.5}`, `{"value":1.75}`, `{"value":3}`} {
		assertDone(t, f.handler, http.MethodPut, adminSettingPath("trust_max"), body, f.ownerCookie)
	}
	// Typical valid values for whole settings are accepted and stored.
	validWhole := map[string]string{
		"half_life_days":     "365",
		"min_ratings":        "5",
		"min_confirmations":  "4",
		"ban_base_days":      "2",
		"max_timed_bans":     "6",
		"min_karma_to_apply": "250",
	}
	for key, val := range validWhole {
		assertDone(t, f.handler, http.MethodPut, adminSettingPath(key), `{"value":`+val+`}`, f.ownerCookie)
	}

	// Values below minimum and fractional values for whole settings give 400.
	invalid := map[string][]string{
		"trust_max": {`{"value":0.24}`, `{"value":0.2499}`, `{"value":0}`, `{"value":-0.25}`},
	}
	for _, key := range wholeKeys {
		invalid[key] = []string{
			`{"value":0}`, `{"value":-1}`, `{"value":0.5}`, `{"value":1.5}`, `{"value":1.0001}`,
		}
	}
	before := map[string]float64{}
	for _, s := range adminDefaultSettings {
		before[s.key] = adminGetSetting(t, f.svc, s.key)
	}
	for key, bodies := range invalid {
		for _, body := range bodies {
			assertError(t, send(f.handler, http.MethodPut, adminSettingPath(key), body, f.ownerCookie), http.StatusBadRequest, "invalid")
		}
	}

	// Unknown keys give 404 regardless of value validity, and are not in the rules map.
	for _, key := range []string{"trust_min", "ban_base_day", "max_timed_ban", "half_life_day", "safety.manage", "settings.manage", "TRUST_MAX"} {
		if _, ok := adminSettingRules[key]; ok {
			t.Fatalf("unexpected unknown key %q in adminSettingRules", key)
		}
		for _, body := range []string{`{"value":1}`, `{"value":0}`, `{"value":1.5}`} {
			assertError(t, send(f.handler, http.MethodPut, adminSettingPath(key), body, f.ownerCookie), http.StatusNotFound, "not_found")
		}
	}

	// Failed requests never changed any stored value.
	for key, want := range before {
		if got := adminGetSetting(t, f.svc, key); got != want {
			t.Fatalf("setting %q = %v after invalid attempts, want %v", key, got, want)
		}
	}
}

func TestUpdateSetting_Authorization(t *testing.T) {
	f := safetyAdminTest(t)
	seedAdminSettings(t, f.svc)
	body := `{"value":4}`

	assertError(t, send(f.handler, http.MethodPut, adminSettingPath("min_ratings"), body, nil), http.StatusUnauthorized, "unauthorized")
	assertError(t, send(f.handler, http.MethodPut, adminSettingPath("min_ratings"), body, userSession(t, f.svc, f.writer.ID)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodPut, adminSettingPath("min_ratings"), body, f.admin(t, nil, service.PermStatsView)), http.StatusForbidden, "not_allowed")
	assertError(t, send(f.handler, http.MethodPut, adminSettingPath("min_ratings"), body, f.admin(t, &f.ashford.CityID, service.PermSettingsManage)), http.StatusForbidden, "not_allowed")

	banned := testutil.Admin(t, f.svc.DB, testutil.AdminGrantSpec{
		PermissionKey: service.PermSettingsManage, GrantedByID: f.owner.ID,
	})
	testutil.Ban(t, f.svc.DB, banned, nil)
	assertError(t, send(f.handler, http.MethodPut, adminSettingPath("min_ratings"), body, userSession(t, f.svc, banned.ID)), http.StatusForbidden, "not_allowed")

	assertDone(t, f.handler, http.MethodPut, adminSettingPath("min_ratings"), body, f.admin(t, nil, service.PermSettingsManage))
	if got := adminGetSetting(t, f.svc, "min_ratings"); got != 4 {
		t.Fatalf("min_ratings = %v, want 4", got)
	}
}
