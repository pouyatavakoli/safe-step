package httpapi

import (
	"fmt"
	"net/http"
	"strings"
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
	} {
		assertError(t, send(f.handler, http.MethodPatch, path, tc.body, f.ownerCookie), http.StatusBadRequest, "invalid")
	}
	if got := safetyGetOption(t, f.svc, f.option1.ID); got != f.option1 {
		t.Fatalf("invalid requests changed option: %+v", got)
	}
}
