package service

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

// publishAnonymous makes a review as the migration made them from ratings.
func publishAnonymous(t *testing.T, s *Service, authorID, neighborhoodID uint, values ...int) *models.Content {
	t.Helper()
	review := publish(t, s, authorID, neighborhoodID, values...)
	requireNoError(t, s.DB.Model(review).UpdateColumn("is_anonymous", true).Error)
	return review
}

// Nobody but the author may learn who wrote an anonymous review, admins included.
func TestAnonymousReview_HidesAuthor(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, place := contentPlace(t, tx, "open")
	reader := testutil.User(t, tx)
	requireNoError(t, tx.Model(&author).Update("display_name", "Secret Writer").Error)
	named, err := s.CreateReview(author.ID, place.ID, ReviewDraft{Body: "With a name"})
	requireNoError(t, err)
	review := publishAnonymous(t, s, author.ID, place.ID, 4)
	_, err = s.Reply(reader.ID, review.ID, "reply")
	requireNoError(t, err)
	requireNoError(t, s.Report(reader.ID, review.ID, "Spam", ""))

	// Every path that shows a review, as this person sees it.
	paths := func(viewerID uint) map[string]ContentItem {
		t.Helper()
		found := map[string]ContentItem{}
		pick := func(name string, items []ContentItem, err error) {
			t.Helper()
			requireNoError(t, err)
			for _, item := range items {
				if item.Content.ID == review.ID {
					found[name] = item
				}
			}
		}
		items, _, err := s.ListContent(place.ID, viewerID, ContentQuery{})
		pick("list", items, err)
		items, _, err = s.ListContent(place.ID, viewerID, ContentQuery{Aspect: "day"})
		pick("aspect", items, err)
		item, err := s.Content(review.ID, viewerID)
		pick("one", []ContentItem{item}, err)
		if viewerID == owner.ID {
			items, _, err = s.AdminContents(viewerID, AdminContentQuery{})
			pick("admin list", items, err)
			item, err = s.AdminContent(viewerID, review.ID)
			pick("admin one", []ContentItem{item}, err)
			reports, _, err := s.Reports(viewerID, ReportQuery{})
			requireNoError(t, err)
			pick("report", []ContentItem{*reports[0].Content}, nil)
		}
		return found
	}
	for viewerID, want := range map[uint]int{0: 3, reader.ID: 3, owner.ID: 6} {
		found := paths(viewerID)
		if len(found) != want {
			t.Fatalf("viewer %d found the review on %d paths; want %d", viewerID, len(found), want)
		}
		for path, item := range found {
			if item.Content.AuthorID != 0 || item.AuthorName != "" || !item.Content.IsAnonymous {
				t.Errorf("viewer %d, %s: %+v shows the author", viewerID, path, item)
			}
		}
	}
	for path, item := range paths(author.ID) {
		if item.Content.AuthorID != author.ID || item.AuthorName != "Secret Writer" || !item.Content.IsAnonymous {
			t.Errorf("author, %s: %+v does not show their own review", path, item)
		}
	}

	// A search by name finds only the review that has the name on it.
	for _, viewerID := range []uint{0, owner.ID, author.ID} {
		items, total, err := s.ListContent(place.ID, viewerID, ContentQuery{Search: "secret"})
		requireNoError(t, err)
		if total != 1 || !slices.Equal(contentIDs(items), []uint{named.ID}) {
			t.Errorf("viewer %d: search found %v", viewerID, contentIDs(items))
		}
	}
	items, total, err := s.AdminContents(owner.ID, AdminContentQuery{Search: "secret"})
	requireNoError(t, err)
	if total != 1 || !slices.Equal(contentIDs(items), []uint{named.ID}) {
		t.Errorf("admin search found %v", contentIDs(items))
	}
	reports, total, err := s.Reports(owner.ID, ReportQuery{Search: "secret"})
	requireNoError(t, err)
	if total != 0 || len(reports) != 0 {
		t.Errorf("report search found %d reports", total)
	}

	// The profile lists and counts it only for the author.
	for viewerID, want := range map[uint][]uint{0: {named.ID}, owner.ID: {named.ID}, author.ID: {review.ID, named.ID}} {
		items, total, err := s.ContentByUser(author.ID, viewerID, "posts", 0, 0)
		requireNoError(t, err)
		if total != len(want) || !slices.Equal(contentIDs(items), want) {
			t.Errorf("viewer %d: profile shows %v of %d; want %v", viewerID, contentIDs(items), total, want)
		}
	}
	count, err := s.ContributionCount(author.ID)
	requireNoError(t, err)
	admin, err := s.AdminUser(author.ID)
	requireNoError(t, err)
	if count != 1 || admin.ContributionCount != 1 {
		t.Errorf("contribution counts = %d, %d; want 1", count, admin.ContributionCount)
	}

	// The log names the place. The author still gets to see their own removal.
	requireNoError(t, s.SetRemoved(owner.ID, review.ID, true, "Spam"))
	activity, err := s.Activity(owner.ID)
	requireNoError(t, err)
	if len(activity) != 1 || activity[0].Target != place.Name || strings.Contains(fmt.Sprintf("%+v", activity[0]), "Secret") {
		t.Errorf("activity = %+v; want the name of the place", activity)
	}
	item, err := s.AdminContent(owner.ID, review.ID)
	requireNoError(t, err)
	if item.Content.AuthorID != 0 || len(item.Aspects) != 1 {
		t.Errorf("removed review = %+v; want the stars without the author", item)
	}
}

// An admin still cannot see or decide reports about their own anonymous review.
func TestAnonymousReview_HiddenFromItsOwnAdmin(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	_, place := contentPlace(t, tx, "open")
	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{PermissionKey: PermReportsReview, GrantedByID: owner.ID})
	review := publishAnonymous(t, s, admin.ID, place.ID, 4)
	requireNoError(t, s.Report(testutil.User(t, tx).ID, review.ID, "Spam", ""))

	_, total, err := s.Reports(admin.ID, ReportQuery{})
	requireNoError(t, err)
	if total != 0 {
		t.Fatalf("the author sees %d reports about their review", total)
	}
	var report models.Report
	requireNoError(t, tx.First(&report).Error)
	requireErrorIs(t, s.Resolve(admin.ID, report.ID, false), ErrNotAllowed)
}

func TestDeleteAccount_DeletesAnonymousReviews(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, place := contentPlace(t, tx, "open")
	_, elsewhere := contentPlace(t, tx, "open")
	setPassword(t, tx, author.ID)
	reader := testutil.User(t, tx)

	named := publish(t, s, author.ID, place.ID, 2)
	image := waitingImage(t, tx, author.ID)
	requireNoError(t, s.EditReview(author.ID, named.ID, ReviewDraft{Aspects: stars(testAspects(t, tx), 2), ImageIDs: []uint{image}}))
	gone := publishAnonymous(t, s, author.ID, place.ID, 5)
	requireNoError(t, s.Vote(reader.ID, gone.ID, 1))
	requireNoError(t, s.Report(reader.ID, gone.ID, "Spam", ""))
	answered := publishAnonymous(t, s, author.ID, elsewhere.ID, 5)
	reply, err := s.Reply(reader.ID, answered.ID, "reply")
	requireNoError(t, err)
	logged := publishAnonymous(t, s, author.ID, elsewhere.ID, 1)
	requireNoError(t, s.SetRemoved(owner.ID, logged.ID, true, "Spam"))
	waitingImage(t, tx, author.ID)
	kept := waitingImage(t, tx, reader.ID)

	requireNoError(t, s.DeleteAccount(author.ID, accountPassword))

	if err := tx.First(&models.Content{}, gone.ID).Error; err != gorm.ErrRecordNotFound {
		t.Fatalf("anonymous review: error = %v; want it gone", err)
	}
	// The replies and the moderation log still need these rows.
	for _, id := range []uint{answered.ID, logged.ID} {
		var row models.Content
		requireNoError(t, tx.First(&row, id).Error)
		if row.Status != models.ContentStatusDeleted || row.Body != "" {
			t.Fatalf("row = %+v; want a deleted one", row)
		}
	}
	thread, err := s.Thread(answered.ID, 0)
	requireNoError(t, err)
	if len(thread) != 1 || thread[0].Content.ID != reply.ID {
		t.Fatalf("thread = %+v; want the reply", thread)
	}
	var left int64
	requireNoError(t, tx.Model(&models.ReviewAspect{}).Count(&left).Error)
	if left != 1 {
		t.Fatalf("star ratings = %d; want only the one with a name", left)
	}
	var images []uint
	requireNoError(t, tx.Model(&models.Image{}).Order("id").Pluck("id", &images).Error)
	if !slices.Equal(images, []uint{image, kept}) {
		t.Fatalf("images = %v; want %v", images, []uint{image, kept})
	}

	requireScores(t, tx, place.ID, 1, 2, 2)
	requireScores(t, tx, elsewhere.ID, 0, 0)
	item, err := s.Content(named.ID, 0)
	requireNoError(t, err)
	if item.Content.AuthorID != 0 || item.Content.IsAnonymous {
		t.Fatalf("named review = %+v; want it without an author", item)
	}
}

func TestReports_OpenReports(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, place := contentPlace(t, tx, "open")
	popular, other := publish(t, s, author.ID, place.ID, 1), publish(t, s, author.ID, place.ID, 2)
	for i := range 3 {
		s.Now = func() time.Time { return testNow.Add(time.Duration(i) * time.Minute) }
		reporter := testutil.User(t, tx)
		requireNoError(t, s.Report(reporter.ID, popular.ID, "Spam", ""))
		if i == 0 {
			requireNoError(t, s.Report(reporter.ID, other.ID, "Spam", ""))
		} else {
			requireNoError(t, s.ReportUser(reporter.ID, author.ID, "Spam", ""))
		}
	}
	var first models.Report
	requireNoError(t, tx.Order("id").First(&first).Error)
	requireNoError(t, s.Resolve(owner.ID, first.ID, false))

	check := func(query ReportQuery, wantTotal int) {
		t.Helper()
		items, total, err := s.Reports(owner.ID, query)
		requireNoError(t, err)
		if total != wantTotal || len(items) == 0 {
			t.Fatalf("%+v: reports = %d of %d; want %d", query, len(items), total, wantTotal)
		}
		for _, item := range items {
			want := 2
			if item.Report.ContentID != nil && *item.Report.ContentID == other.ID {
				want = 1
			}
			if item.OpenReports != want {
				t.Errorf("report %d: open reports = %d; want %d", item.Report.ID, item.OpenReports, want)
			}
		}
	}
	check(ReportQuery{}, 5)
	check(ReportQuery{Kind: "post", Limit: 1}, 3)
	check(ReportQuery{Kind: "user"}, 2)
	// A decided report counts the ones that are still open.
	check(ReportQuery{Status: "decided"}, 1)
}

func TestAdminContents_KindAndAspect(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, place := contentPlace(t, tx, "open")
	day, night := publish(t, s, author.ID, place.ID, 1), publish(t, s, author.ID, place.ID, 0, 2)
	comment, err := s.Reply(author.ID, day.ID, "comment")
	requireNoError(t, err)
	requireNoError(t, s.SetRemoved(owner.ID, night.ID, true, "Spam"))

	for _, tc := range []struct {
		query AdminContentQuery
		want  []uint
	}{
		{AdminContentQuery{Kind: models.ContentKindComment}, []uint{comment.ID}},
		{AdminContentQuery{Kind: models.ContentKindReview}, []uint{night.ID, day.ID}},
		{AdminContentQuery{Aspect: "day"}, []uint{day.ID}},
		{AdminContentQuery{Aspect: "night", Status: models.ContentStatusRemoved}, []uint{night.ID}},
		{AdminContentQuery{Aspect: "night", Status: models.ContentStatusVisible}, []uint{}},
		{AdminContentQuery{Aspect: "unknown"}, []uint{}},
	} {
		items, total, err := s.AdminContents(owner.ID, tc.query)
		requireNoError(t, err)
		if got := contentIDs(items); !slices.Equal(got, tc.want) || total != len(tc.want) {
			t.Errorf("%+v: contents = %v of %d; want %v", tc.query, got, total, tc.want)
		}
	}
	for _, kind := range []string{"post", "note", "photo", "tip"} {
		_, _, err := s.AdminContents(owner.ID, AdminContentQuery{Kind: kind})
		requireErrorIs(t, err, ErrInvalid)
	}
}
