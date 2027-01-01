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

// accountTest returns the API with sara, who is logged in with testPassword.
func accountTest(t *testing.T) (http.Handler, *service.Service, models.User, *http.Cookie) {
	t.Helper()
	handler, svc := authTest(t)
	user := registerUser(t, svc)
	return handler, svc, user, userSession(t, svc, user.ID)
}

// assertDone checks for a 204 without a body.
func assertDone(t *testing.T, handler http.Handler, method, path, body string, cookie *http.Cookie) {
	t.Helper()
	if rec := send(handler, method, path, body, cookie); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("%s %s = %d, body %q", method, path, rec.Code, rec.Body.String())
	}
}

func assertLoggedIn(t *testing.T, handler http.Handler, cookie *http.Cookie, want bool) {
	t.Helper()
	if got := send(handler, http.MethodGet, "/api/me", "", cookie).Code == http.StatusOK; got != want {
		t.Fatalf("logged in = %v, want %v", got, want)
	}
}

// assertLogin tries to log in and checks the status.
func assertLogin(t *testing.T, handler http.Handler, email, password string, status int) {
	t.Helper()
	if rec := send(handler, http.MethodPost, "/api/auth/login", loginBody(email, password), nil); rec.Code != status {
		t.Fatalf("login of %s = %d, want %d", email, rec.Code, status)
	}
}

func countRows(t *testing.T, svc *service.Service, model any, query string, args ...any) int64 {
	t.Helper()
	var count int64
	if err := svc.DB.Model(model).Where(query, args...).Count(&count).Error; err != nil {
		t.Fatalf("count: %v", err)
	}
	return count
}

func TestAccount_Guest(t *testing.T) {
	handler, _ := authTest(t)
	for _, tc := range [][2]string{
		{http.MethodPatch, "/api/me"},
		{http.MethodPut, "/api/me/email"},
		{http.MethodPut, "/api/me/password"},
		{http.MethodPost, "/api/me/sessions/end-others"},
		{http.MethodPost, "/api/me/delete"},
		{http.MethodPut, "/api/me/cities/1"},
		{http.MethodDelete, "/api/me/cities/1"},
		{http.MethodPost, "/api/me/application"},
	} {
		assertError(t, send(handler, tc[0], tc[1], `{}`, nil), http.StatusUnauthorized, "unauthorized")
	}
}

func TestUpdateProfile_Valid(t *testing.T) {
	handler, _, _, cookie := accountTest(t)
	name, bio := strings.Repeat("س", 60), strings.Repeat("ب", 500)

	me := decodeObject(t, send(handler, http.MethodPatch, "/api/me", `{"display_name":" `+name+` ","bio":"`+bio+`"}`, cookie), http.StatusOK)
	assertKeys(t, me, meKeys...)
	if me["display_name"] != name || me["bio"] != bio {
		t.Fatalf("me = %v", me)
	}
	me = decodeObject(t, send(handler, http.MethodPatch, "/api/me", `{"display_name":"Sara","bio":""}`, cookie), http.StatusOK)
	if me["display_name"] != "Sara" || me["bio"] != "" {
		t.Fatalf("me = %v", me)
	}
}

func TestUpdateProfile_InvalidName(t *testing.T) {
	handler, _, _, cookie := accountTest(t)
	for name, body := range map[string]string{
		"empty":     `{"display_name":" ","bio":""}`,
		"long name": `{"display_name":"` + strings.Repeat("س", 61) + `","bio":""}`,
		"long bio":  `{"display_name":"Sara","bio":"` + strings.Repeat("ب", 501) + `"}`,
		"NUL":       `{"display_name":"Sa\u0000ra","bio":""}`,
		"nothing":   `{}`,
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(handler, http.MethodPatch, "/api/me", body, cookie), http.StatusBadRequest, "invalid")
		})
	}
}

func TestChangeEmail_WrongPassword(t *testing.T) {
	handler, _, user, cookie := accountTest(t)
	assertError(t, send(handler, http.MethodPut, "/api/me/email", loginBody("new@example.test", "wrong-password"), cookie),
		http.StatusForbidden, "not_allowed")
	if me := getMe(t, handler, cookie); me["email"] != user.Email {
		t.Fatalf("email = %v", me["email"])
	}
}

func TestChangeEmail_Taken(t *testing.T) {
	handler, svc, user, cookie := accountTest(t)
	other := testutil.User(t, svc.DB)
	for _, email := range []string{other.Email, strings.ToUpper(other.Email), user.Email} {
		assertError(t, send(handler, http.MethodPut, "/api/me/email", loginBody(email, testPassword), cookie), http.StatusConflict, "conflict")
	}
	assertError(t, send(handler, http.MethodPut, "/api/me/email", loginBody("no-address", testPassword), cookie), http.StatusBadRequest, "invalid")
}

func TestChangeEmail_MarksUnverified(t *testing.T) {
	handler, svc, mailer := authTestWithMailer(t)
	user := registerUser(t, svc)
	cookie := userSession(t, svc, user.ID)
	if err := svc.DB.Model(&user).Update("is_verified", true).Error; err != nil {
		t.Fatalf("verify user: %v", err)
	}
	oldLink, err := svc.CreateToken(user.ID, "email_verify")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	oldReset, err := svc.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	assertDone(t, handler, http.MethodPut, "/api/me/email", loginBody(" New@Example.test ", testPassword), cookie)

	if me := getMe(t, handler, cookie); me["email"] != "new@example.test" || me["is_verified"] != false {
		t.Fatalf("me = %v", me)
	}
	assertLogin(t, handler, "sara@example.test", testPassword, http.StatusUnauthorized)
	assertLogin(t, handler, "new@example.test", testPassword, http.StatusOK)
	// The links that went to the old address are worth nothing now.
	assertError(t, send(handler, http.MethodPost, "/api/auth/email/verify", `{"token":"`+oldLink+`"}`, nil), http.StatusBadRequest, "invalid")
	assertError(t, send(handler, http.MethodPost, "/api/auth/password/reset", `{"token":"`+oldReset+`","password":"another-password"}`, nil),
		http.StatusBadRequest, "invalid")

	messages := mailer.all()
	if len(messages) != 1 || messages[0].To != "new@example.test" {
		t.Fatalf("messages = %+v, want one to the new address", messages)
	}
	assertDone(t, handler, http.MethodPost, "/api/auth/email/verify", `{"token":"`+tokenFromMessage(t, messages[0])+`"}`, nil)
	if me := getMe(t, handler, cookie); me["is_verified"] != true {
		t.Fatal("the new link does not verify the new address")
	}
}

func TestChangePassword_WrongCurrent(t *testing.T) {
	handler, _, user, cookie := accountTest(t)
	assertError(t, send(handler, http.MethodPut, "/api/me/password", `{"current":"wrong-password","password":"another-password"}`, cookie),
		http.StatusForbidden, "not_allowed")
	for _, password := range []string{"7-bytes", strings.Repeat("x", 73), strings.Repeat("س", 37)} {
		assertError(t, send(handler, http.MethodPut, "/api/me/password", `{"current":"`+testPassword+`","password":"`+password+`"}`, cookie),
			http.StatusBadRequest, "invalid")
	}
	assertLogin(t, handler, user.Email, testPassword, http.StatusOK)
}

func TestChangePassword_EndsOtherSessions(t *testing.T) {
	handler, svc, user, cookie := accountTest(t)
	other := userSession(t, svc, user.ID)
	reset, err := svc.CreateToken(user.ID, "password_reset")
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}

	assertDone(t, handler, http.MethodPut, "/api/me/password", `{"current":"`+testPassword+`","password":"another-password"}`, cookie)

	assertLoggedIn(t, handler, cookie, true)
	assertLoggedIn(t, handler, other, false)
	assertLogin(t, handler, user.Email, testPassword, http.StatusUnauthorized)
	assertLogin(t, handler, user.Email, "another-password", http.StatusOK)
	assertError(t, send(handler, http.MethodPost, "/api/auth/password/reset", `{"token":"`+reset+`","password":"third-password"}`, nil),
		http.StatusBadRequest, "invalid")
}

func TestEndOtherSessions(t *testing.T) {
	handler, svc, user, cookie := accountTest(t)
	other := userSession(t, svc, user.ID)
	stranger := userSession(t, svc, testutil.User(t, svc.DB).ID)

	assertDone(t, handler, http.MethodPost, "/api/me/sessions/end-others", "", cookie)

	assertLoggedIn(t, handler, cookie, true)
	assertLoggedIn(t, handler, other, false)
	assertLoggedIn(t, handler, stranger, true)
}

func TestDeleteAccount_Valid(t *testing.T) {
	handler, svc, user, cookie := accountTest(t)
	other := userSession(t, svc, user.ID)
	owner, reader := testutil.Owner(t, svc.DB), testutil.User(t, svc.DB)
	area := userTestPlace(t, svc, "open", "ashford", "market")
	post := scorePost(t, svc, user.ID, area.ID, "Still here", 0, 0)
	rated := rateAs(t, svc, user.ID, area.ID, 4)
	if err := svc.DB.Model(rated).UpdateColumn("is_anonymous", true).Error; err != nil {
		t.Fatalf("make anonymous: %v", err)
	}
	if _, err := svc.SetCityRelationship(user.ID, area.CityID, "resident"); err != nil {
		t.Fatalf("SetCityRelationship: %v", err)
	}
	if err := svc.DB.Create(&models.AdminApplication{UserID: user.ID, Message: "Please", Status: "approved"}).Error; err != nil {
		t.Fatalf("create application: %v", err)
	}
	testutil.Grant(t, svc.DB, user, testutil.AdminGrantSpec{PermissionKey: service.PermStatsView, GrantedByID: owner.ID})
	if err := svc.DB.Create(&models.ModerationAction{ActorID: user.ID, Action: "ban_lifted", TargetUserID: &reader.ID}).Error; err != nil {
		t.Fatalf("create action: %v", err)
	}

	rec := send(handler, http.MethodPost, "/api/me/delete", `{"password":"`+testPassword+`"}`, cookie)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, body %q", rec.Code, rec.Body.String())
	}
	if cleared := responseCookie(t, rec); cleared.Value != "" || cleared.MaxAge >= 0 {
		t.Fatalf("cookie not cleared: %+v", cleared)
	}

	assertLoggedIn(t, handler, cookie, false)
	assertLoggedIn(t, handler, other, false)
	assertLogin(t, handler, user.Email, testPassword, http.StatusUnauthorized)
	assertError(t, send(handler, http.MethodGet, fmt.Sprintf("/api/users/%d", user.ID), "", nil), http.StatusNotFound, "not_found")
	for name, rows := range map[string]int64{
		"users":        countRows(t, svc, &models.User{}, "id = ?", user.ID),
		"sessions":     countRows(t, svc, &models.Session{}, "user_id = ?", user.ID),
		"anonymous":    countRows(t, svc, &models.Content{}, "id = ?", rated.ID),
		"city links":   countRows(t, svc, &models.UserCity{}, "user_id = ?", user.ID),
		"applications": countRows(t, svc, &models.AdminApplication{}, "user_id = ?", user.ID),
		"grants":       countRows(t, svc, &models.AdminGrant{}, "admin_id = ?", user.ID),
	} {
		if rows != 0 {
			t.Errorf("%s left = %d, want 0", name, rows)
		}
	}
	// The row that stays says nothing about the person.
	var left models.User
	if err := svc.DB.Unscoped().First(&left, user.ID).Error; err != nil {
		t.Fatalf("load deleted user: %v", err)
	}
	if left.DisplayName != "" || left.PasswordHash != "" || left.Bio != "" || strings.Contains(left.Email, "@") {
		t.Fatalf("personal data left: %+v", left)
	}
	var score models.NeighborhoodScore
	if err := svc.DB.First(&score, "neighborhood_id = ?", area.ID).Error; err != nil || score.ReviewCount != 0 {
		t.Fatalf("review count = %d, %v; want 0", score.ReviewCount, err)
	}

	row := decodeObject(t, send(handler, http.MethodGet, contentPath(post.ID, ""), "", nil), http.StatusOK)
	if row["title"] != "Still here" || row["author"] != nil {
		t.Fatalf("post = %v, want it without an author", row)
	}
	// Others can still vote on it.
	assertVote(t, handler, userSession(t, svc, reader.ID), post.ID, 1, 1)
	// The address is free again.
	registerUser(t, svc)
}

func TestDeleteAccount_Owner(t *testing.T) {
	handler, svc, user, cookie := accountTest(t)
	if err := svc.DB.Model(&user).Updates(map[string]any{"is_admin": true, "is_owner": true}).Error; err != nil {
		t.Fatalf("make owner: %v", err)
	}
	assertError(t, send(handler, http.MethodPost, "/api/me/delete", `{"password":"`+testPassword+`"}`, cookie), http.StatusConflict, "conflict")
	assertLoggedIn(t, handler, cookie, true)
}

func TestDeleteAccount_WrongPassword(t *testing.T) {
	handler, _, _, cookie := accountTest(t)
	assertError(t, send(handler, http.MethodPost, "/api/me/delete", `{"password":"wrong-password"}`, cookie), http.StatusForbidden, "not_allowed")
	assertLoggedIn(t, handler, cookie, true)
}

func cityPath(id uint) string { return fmt.Sprintf("/api/me/cities/%d", id) }

func assertCities(t *testing.T, handler http.Handler, cookie *http.Cookie, want ...any) {
	t.Helper()
	if got := getMe(t, handler, cookie)["cities"]; fmt.Sprint(got) != fmt.Sprint(any(want)) {
		t.Fatalf("cities = %v, want %v", got, want)
	}
}

func TestLinkCity_Valid(t *testing.T) {
	handler, svc, _, cookie := accountTest(t)
	city := testutil.City(t, svc.DB, "open")
	for _, relationship := range []string{"resident", "frequent_visitor", "tourist"} {
		assertDone(t, handler, http.MethodPut, cityPath(city.ID), `{"relationship":"`+relationship+`"}`, cookie)
		assertCities(t, handler, cookie, map[string]any{"city_id": float64(city.ID), "relationship": relationship})
	}
}

func TestLinkCity_InvalidRelationship(t *testing.T) {
	handler, svc, _, cookie := accountTest(t)
	city := testutil.City(t, svc.DB, "open")
	for _, body := range []string{`{"relationship":"neighbour"}`, `{}`, ``} {
		assertError(t, send(handler, http.MethodPut, cityPath(city.ID), body, cookie), http.StatusBadRequest, "invalid")
	}
	assertError(t, send(handler, http.MethodPut, "/api/me/cities/ashford", `{"relationship":"resident"}`, cookie), http.StatusBadRequest, "invalid")
	assertCities(t, handler, cookie)
}

func TestLinkCity_LockedCity(t *testing.T) {
	handler, svc, _, cookie := accountTest(t)
	locked := testutil.City(t, svc.DB, "locked")
	for _, id := range []uint{locked.ID, 999999} {
		assertError(t, send(handler, http.MethodPut, cityPath(id), `{"relationship":"resident"}`, cookie), http.StatusNotFound, "not_found")
	}
}

func TestUnlinkCity(t *testing.T) {
	handler, svc, user, cookie := accountTest(t)
	city, kept := testutil.City(t, svc.DB, "open"), testutil.City(t, svc.DB, "open")
	for _, id := range []uint{city.ID, kept.ID} {
		assertDone(t, handler, http.MethodPut, cityPath(id), `{"relationship":"resident"}`, cookie)
	}
	// A city that was locked since can still be removed.
	if err := svc.DB.Model(&city).Update("status", "locked").Error; err != nil {
		t.Fatalf("lock city: %v", err)
	}
	// The second time there is no link any more.
	for range 2 {
		assertDone(t, handler, http.MethodDelete, cityPath(city.ID), "", cookie)
	}
	assertCities(t, handler, cookie, map[string]any{"city_id": float64(kept.ID), "relationship": "resident"})

	testutil.Ban(t, svc.DB, user, nil)
	assertError(t, send(handler, http.MethodDelete, cityPath(kept.ID), "", cookie), http.StatusForbidden, "not_allowed")
}

const applicationPath = "/api/me/application"

// applyTest returns the API with sara, who has just enough karma to apply.
func applyTest(t *testing.T) (http.Handler, *service.Service, models.User, *http.Cookie) {
	t.Helper()
	handler, svc, user, cookie := accountTest(t)
	if err := svc.DB.Model(&user).Updates(map[string]any{"post_karma": 60, "comment_karma": 40}).Error; err != nil {
		t.Fatalf("set karma: %v", err)
	}
	return handler, svc, user, cookie
}

func assertNoApplication(t *testing.T, svc *service.Service, userID uint) {
	t.Helper()
	if count := countRows(t, svc, &models.AdminApplication{}, "user_id = ?", userID); count != 0 {
		t.Fatalf("applications = %d, want 0", count)
	}
}

func TestApply_Valid(t *testing.T) {
	handler, svc, user, cookie := applyTest(t)
	for name, message := range map[string]string{
		"empty": " ", "too long": strings.Repeat("س", 1001), "NUL": `\u0000`,
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, send(handler, http.MethodPost, applicationPath, `{"message":"`+message+`"}`, cookie), http.StatusBadRequest, "invalid")
		})
	}
	assertNoApplication(t, svc, user.ID)

	message := strings.Repeat("س", 1000)
	assertCreated(t, handler, applicationPath, `{"message":"`+message+`"}`, cookie)

	var application models.AdminApplication
	if err := svc.DB.First(&application, "user_id = ?", user.ID).Error; err != nil {
		t.Fatalf("find application: %v", err)
	}
	if application.Message != message || application.KarmaAtApply != 100 || application.Status != "pending" {
		t.Fatalf("application = %+v", application)
	}
	if me := getMe(t, handler, cookie); me["application"] != "pending" {
		t.Fatalf("me.application = %v, want pending", me["application"])
	}
}

func TestApply_LowKarma(t *testing.T) {
	handler, svc, user, cookie := applyTest(t)
	if err := svc.DB.Model(&user).Update("comment_karma", 39).Error; err != nil {
		t.Fatalf("set karma: %v", err)
	}
	assertError(t, send(handler, http.MethodPost, applicationPath, `{"message":"Please"}`, cookie), http.StatusForbidden, "not_allowed")
	assertNoApplication(t, svc, user.ID)
}

func TestApply_AlreadyAdmin(t *testing.T) {
	handler, svc, user, cookie := applyTest(t)
	if err := svc.DB.Model(&user).Update("is_admin", true).Error; err != nil {
		t.Fatalf("make admin: %v", err)
	}
	assertError(t, send(handler, http.MethodPost, applicationPath, `{"message":"Please"}`, cookie), http.StatusForbidden, "not_allowed")
	assertNoApplication(t, svc, user.ID)
}

func TestApply_AlreadyPending(t *testing.T) {
	handler, _, _, cookie := applyTest(t)
	assertCreated(t, handler, applicationPath, `{"message":"Please"}`, cookie)
	assertError(t, send(handler, http.MethodPost, applicationPath, `{"message":"Please"}`, cookie), http.StatusConflict, "conflict")
}

func TestApply_Banned(t *testing.T) {
	handler, svc, user, cookie := applyTest(t)
	testutil.Ban(t, svc.DB, user, nil)
	assertError(t, send(handler, http.MethodPost, applicationPath, `{"message":"Please"}`, cookie), http.StatusForbidden, "not_allowed")
	assertNoApplication(t, svc, user.ID)
}
