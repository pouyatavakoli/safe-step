package httpapi

import (
	"net/http"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

var adminDefaultSettings = []struct {
	key   string
	value float64
}{
	{"ban_base_days", 1},
	{"half_life_days", 180},
	{"max_timed_bans", 5},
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
	f := adminTest(t)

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
	f := adminTest(t)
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
	f := adminTest(t)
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
	f := adminTest(t)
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

	f := adminTest(t)
	seedAdminSettings(t, f.svc)
	manager := f.admin(t, nil, service.PermSettingsManage)

	wholeKeys := []string{
		"half_life_days", "min_ratings",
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
	f := adminTest(t)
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
