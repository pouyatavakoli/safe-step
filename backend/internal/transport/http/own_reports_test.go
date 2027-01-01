package httpapi

import (
	"net/http"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/service"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
)

// reportedAdmin is an admin with reports about them, about their post, and about
// the post of somebody else.
func reportedAdmin(t *testing.T, p adminPlaces) (cookie *http.Cookie, person, own, other models.Report) {
	t.Helper()
	admin := testutil.Admin(t, p.svc.DB)
	for _, key := range []string{service.PermReportsReview, service.PermStatsView, service.PermUsersBan} {
		testutil.Grant(t, p.svc.DB, admin, testutil.AdminGrantSpec{PermissionKey: key, GrantedByID: p.owner.ID})
	}
	post := scorePost(t, p.svc, admin.ID, p.ashford.ID, "By the admin", 0, 0)
	other = p.reportPost(t, p.ashford.ID, "By somebody else")
	own = p.report(t, &post.ID, nil, "Spam", 0)
	person = p.report(t, nil, &admin.ID, "Unkind", 0)
	return userSession(t, p.svc, admin.ID), person, own, other
}

func TestAdminReports_HidesOwn(t *testing.T) {
	p := adminTest(t)
	cookie, person, own, other := reportedAdmin(t, p)
	assertReports(t, p.handler, "", cookie, other)
	assertReports(t, p.handler, "?kind=user", cookie)
	p.resolve(t, person.ID, false, p.ownerCookie)
	p.resolve(t, own.ID, false, p.ownerCookie)
	assertReports(t, p.handler, "?status=decided", cookie)
}

func TestAdminStats_LeavesOutOwnReports(t *testing.T) {
	p := adminTest(t)
	cookie, _, _, _ := reportedAdmin(t, p)
	assertStats(t, p.handler, cookie, 1, 0, 2, 0)
	assertStats(t, p.handler, p.ownerCookie, 3, 0, 2, 0)
}

func TestResolve_OwnReportNotAllowed(t *testing.T) {
	p := adminTest(t)
	cookie, person, own, other := reportedAdmin(t, p)
	for _, report := range []models.Report{person, own} {
		for _, body := range []string{`{"upheld":false}`, `{"upheld":true}`} {
			assertError(t, send(p.handler, http.MethodPost, resolvePath(report.ID), body, cookie), http.StatusForbidden, "not_allowed")
		}
	}
	p.resolve(t, other.ID, false, cookie)
	assertReports(t, p.handler, "", p.ownerCookie, person, own)
}

func TestAdminReports_OwnerSeesEverything(t *testing.T) {
	p := adminTest(t)
	post := scorePost(t, p.svc, p.owner.ID, p.ashford.ID, "By the owner", 0, 0)
	about := p.report(t, &post.ID, nil, "Spam", 0)
	person := p.report(t, nil, &p.owner.ID, "Unkind", 0)
	assertReports(t, p.handler, "", p.ownerCookie, person, about)
	p.resolve(t, about.ID, false, p.ownerCookie)
	p.resolve(t, person.ID, false, p.ownerCookie)
}
