package service

import (
	"context"
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func TestReport_Duplicate(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Test post",
		Body:           "Content for reporting",
	}

	requireNoError(t, createReview(s, author.ID, &content))

	requireNoError(t, s.Report(
		reporter.ID,
		content.ID,
		"Inappropriate content",
		"This post violates the rules",
	))

	var reports []models.Report
	requireNoError(t, tx.
		Where("reporter_id = ? AND content_id = ?", reporter.ID, content.ID).
		Find(&reports).Error)

	if len(reports) != 1 {
		t.Fatalf("reports = %d; want 1", len(reports))
	}

	report := reports[0]

	if report.Status != "open" {
		t.Fatalf("status = %q; want open", report.Status)
	}

	if report.Reason != "Inappropriate content" {
		t.Fatalf("unexpected reason: %q", report.Reason)
	}

	if report.Details != "This post violates the rules" {
		t.Fatalf("unexpected details: %q", report.Details)
	}

	if report.CreatedAt.IsZero() {
		t.Fatal("created_at was not set")
	}

	requireErrorIs(t, s.Report(
		reporter.ID,
		content.ID,
		"Another reason",
		"Duplicate report",
	), ErrConflict)

	var count int64
	requireNoError(t, tx.Model(&models.Report{}).
		Where("reporter_id = ? AND content_id = ? AND status = ?",
			reporter.ID, content.ID, "open").
		Count(&count).Error)

	if count != 1 {
		t.Fatalf("open reports = %d; want 1", count)
	}
}

func TestReport_BannedUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Test post",
		Body:           "Content for reporting",
	}

	requireNoError(t, createReview(s, author.ID, &content))
	testutil.Ban(t, tx, reporter, nil)

	requireErrorIs(t, s.Report(
		reporter.ID,
		content.ID,
		"Inappropriate content",
		"Report from banned user",
	), ErrNotAllowed)

	var count int64
	requireNoError(t, tx.Model(&models.Report{}).
		Where("reporter_id = ?", reporter.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("reports = %d; want 0", count)
	}
}

func TestReport_LockedCity(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "locked")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		AuthorID:       author.ID,
		NeighborhoodID: neighborhood.ID,
		Title:          "Locked city post",
		Body:           "Content in locked city",
		Status:         models.ContentStatusVisible,
		CreatedAt:      s.Now(),
		UpdatedAt:      s.Now(),
	}

	requireNoError(t, tx.Create(&content).Error)

	requireErrorIs(t, s.Report(
		reporter.ID,
		content.ID,
		"Inappropriate content",
		"Report in locked city",
	), ErrNotAllowed)

	var count int64
	requireNoError(t, tx.Model(&models.Report{}).
		Where("content_id = ?", content.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("reports = %d; want 0", count)
	}
}

func TestReport_PersianTextLimits(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Test post",
		Body:           "Content for reporting",
	}

	requireNoError(t, createReview(s, author.ID, &content))

	requireErrorIs(t, s.Report(
		reporter.ID,
		content.ID,
		strings.Repeat("ا", 101),
		"Valid details",
	), ErrInvalid)

	requireErrorIs(t, s.Report(
		reporter.ID,
		content.ID,
		"Valid reason",
		strings.Repeat("ا", 501),
	), ErrInvalid)

	reason := strings.Repeat("ا", 100)
	details := strings.Repeat("ب", 500)

	requireNoError(t, s.Report(
		reporter.ID,
		content.ID,
		reason,
		details,
	))

	var report models.Report
	requireNoError(t, tx.
		Where("reporter_id = ? AND content_id = ?", reporter.ID, content.ID).
		First(&report).Error)

	if report.Reason != reason || report.Details != details {
		t.Fatal("Persian text was not stored correctly")
	}

	var count int64
	requireNoError(t, tx.Model(&models.Report{}).
		Where("reporter_id = ? AND content_id = ?", reporter.ID, content.ID).
		Count(&count).Error)

	if count != 1 {
		t.Fatalf("reports = %d; want 1", count)
	}
}

func TestReport_ConcurrentDuplicate(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)

	city := testutil.City(t, db, "open")
	neighborhood := testutil.Neighborhood(t, db, city)
	author := testutil.User(t, db)
	reporter := testutil.User(t, db)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Concurrent report test",
		Body:           "Content for concurrent reporting",
	}

	requireNoError(t, createReview(s, author.ID, &content))

	t.Cleanup(func() {
		requireNoError(t, db.Where("content_id = ?", content.ID).
			Delete(&models.Report{}).Error)
		requireNoError(t, db.Delete(&models.Content{}, content.ID).Error)
		requireNoError(t, db.Delete(&models.Neighborhood{}, neighborhood.ID).Error)
		requireNoError(t, db.Delete(&models.User{}, reporter.ID).Error)
		requireNoError(t, db.Delete(&models.User{}, author.ID).Error)
		requireNoError(t, db.Delete(&models.City{}, city.ID).Error)
	})

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	concurrentService := testService(db.WithContext(ctx))
	start := make(chan struct{})
	results := make(chan error, 2)

	for i := 0; i < 2; i++ {
		go func() {
			<-start
			results <- concurrentService.Report(
				reporter.ID,
				content.ID,
				"Inappropriate content",
				"Concurrent duplicate report",
			)
		}()
	}

	close(start)

	successCount := 0
	conflictCount := 0

	for i := 0; i < 2; i++ {
		select {
		case err := <-results:
			switch {
			case err == nil:
				successCount++
			case errors.Is(err, ErrConflict):
				conflictCount++
			default:
				t.Fatalf("unexpected report error: %v", err)
			}
		case <-ctx.Done():
			t.Fatalf("concurrent reports timed out: %v", ctx.Err())
		}
	}

	if successCount != 1 || conflictCount != 1 {
		t.Fatalf(
			"success = %d, conflicts = %d; want 1 each",
			successCount,
			conflictCount,
		)
	}

	var count int64
	requireNoError(t, db.Model(&models.Report{}).
		Where(
			"reporter_id = ? AND content_id = ? AND status = ?",
			reporter.ID,
			content.ID,
			"open",
		).
		Count(&count).Error)

	if count != 1 {
		t.Fatalf("open reports = %d; want 1", count)
	}
}

func TestOpenReports_CityScope(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	neighborhoodA := testutil.Neighborhood(t, tx, cityA)
	neighborhoodB := testutil.Neighborhood(t, tx, cityB)

	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermReportsReview,
		GrantedByID:   owner.ID,
		CityID:        &cityA.ID,
	})
	adminWithoutGrant := testutil.Admin(t, tx)
	ordinary := testutil.User(t, tx)
	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	contentA := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhoodA.ID,
		Title:          "City A content",
		Body:           "Content in city A",
	}
	contentB := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhoodB.ID,
		Title:          "City B content",
		Body:           "Content in city B",
	}

	requireNoError(t, createReview(s, author.ID, &contentA))
	requireNoError(t, createReview(s, author.ID, &contentB))

	requireNoError(t, s.Report(reporter.ID, contentA.ID, "Reason A", "Details A"))
	requireNoError(t, s.Report(reporter.ID, contentB.ID, "Reason B", "Details B"))

	reports, err := s.OpenReports(owner.ID, cityA.ID)
	requireNoError(t, err)

	if len(reports) != 1 || *reports[0].ContentID != contentA.ID {
		t.Fatalf("owner city A reports = %+v; want content A only", reports)
	}

	reports, err = s.OpenReports(owner.ID, cityB.ID)
	requireNoError(t, err)

	if len(reports) != 1 || *reports[0].ContentID != contentB.ID {
		t.Fatalf("owner city B reports = %+v; want content B only", reports)
	}

	reports, err = s.OpenReports(admin.ID, cityA.ID)
	requireNoError(t, err)

	if len(reports) != 1 || *reports[0].ContentID != contentA.ID {
		t.Fatalf("admin city A reports = %+v; want content A only", reports)
	}

	_, err = s.OpenReports(admin.ID, cityB.ID)
	requireErrorIs(t, err, ErrNotAllowed)

	_, err = s.OpenReports(adminWithoutGrant.ID, cityA.ID)
	requireErrorIs(t, err, ErrNotAllowed)

	_, err = s.OpenReports(ordinary.ID, cityA.ID)
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestResolve_Upheld(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Reported post",
		Body:           "Content under review",
	}

	requireNoError(t, createReview(s, author.ID, &content))
	requireNoError(t, s.Report(reporter.ID, content.ID, "Spam", "Unwanted content"))

	var report models.Report
	requireNoError(t, tx.
		Where("reporter_id = ? AND content_id = ?", reporter.ID, content.ID).
		First(&report).Error)

	requireNoError(t, s.Resolve(owner.ID, report.ID, true))

	var updated models.Report
	requireNoError(t, tx.First(&updated, report.ID).Error)

	if updated.Status != "upheld" {
		t.Fatalf("status = %q; want upheld", updated.Status)
	}

	if updated.ResolvedByID == nil || *updated.ResolvedByID != owner.ID {
		t.Fatalf("resolved_by_id = %v; want %d", updated.ResolvedByID, owner.ID)
	}

	if updated.ResolvedAt == nil {
		t.Fatal("resolved_at is nil")
	}

	var removed models.Content
	requireNoError(t, tx.First(&removed, content.ID).Error)

	if removed.Status != models.ContentStatusRemoved {
		t.Fatalf("content status = %q; want removed", removed.Status)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND content_id = ?", owner.ID, content.ID).
		Find(&actions).Error)

	if len(actions) != 1 || actions[0].Action != "report_upheld" {
		t.Fatalf("moderation actions = %+v; want one report_upheld", actions)
	}

	requireErrorIs(t, s.Resolve(owner.ID, report.ID, true), ErrConflict)

	// Taking the decision back shows the content again.
	requireNoError(t, s.Resolve(owner.ID, report.ID, false))
	requireNoError(t, tx.First(&removed, content.ID).Error)
	if removed.Status != models.ContentStatusVisible {
		t.Fatalf("content status = %q; want visible", removed.Status)
	}
}

func TestResolve_CityScopeAndDismiss(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	neighborhoodA := testutil.Neighborhood(t, tx, cityA)
	neighborhoodB := testutil.Neighborhood(t, tx, cityB)

	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermReportsReview,
		GrantedByID:   owner.ID,
		CityID:        &cityA.ID,
	})

	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	contentA := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhoodA.ID,
		Title:          "City A post",
		Body:           "Content in city A",
	}
	contentB := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhoodB.ID,
		Title:          "City B post",
		Body:           "Content in city B",
	}

	requireNoError(t, createReview(s, author.ID, &contentA))
	requireNoError(t, createReview(s, author.ID, &contentB))

	requireNoError(t, s.Report(reporter.ID, contentA.ID, "Spam A", "Details A"))
	requireNoError(t, s.Report(reporter.ID, contentB.ID, "Spam B", "Details B"))

	var reportA, reportB models.Report
	requireNoError(t, tx.Where("content_id = ?", contentA.ID).First(&reportA).Error)
	requireNoError(t, tx.Where("content_id = ?", contentB.ID).First(&reportB).Error)

	requireErrorIs(t, s.Resolve(admin.ID, reportB.ID, false), ErrNotAllowed)

	requireNoError(t, s.Resolve(admin.ID, reportA.ID, false))

	var updatedA, updatedB models.Report
	requireNoError(t, tx.First(&updatedA, reportA.ID).Error)
	requireNoError(t, tx.First(&updatedB, reportB.ID).Error)

	if updatedA.Status != "dismissed" {
		t.Fatalf("report A status = %q; want dismissed", updatedA.Status)
	}

	if updatedB.Status != "open" {
		t.Fatalf("report B status = %q; want open", updatedB.Status)
	}

	if updatedA.ResolvedByID == nil || *updatedA.ResolvedByID != admin.ID {
		t.Fatalf("report A resolved_by_id = %v; want %d", updatedA.ResolvedByID, admin.ID)
	}

	var content models.Content
	requireNoError(t, tx.First(&content, contentA.ID).Error)

	if content.Status != models.ContentStatusVisible {
		t.Fatalf("content status = %q; want visible", content.Status)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.Where("actor_id = ?", admin.ID).Find(&actions).Error)

	if len(actions) != 1 || actions[0].Action != "report_dismissed" {
		t.Fatalf("moderation actions = %+v; want one report_dismissed", actions)
	}

	requireErrorIs(t, s.Resolve(admin.ID, reportA.ID, false), ErrConflict)
}

func TestResolve_RollbackOnLogFailure(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Rollback test",
		Body:           "Content must remain unchanged",
	}

	requireNoError(t, createReview(s, author.ID, &content))
	requireNoError(t, s.Report(reporter.ID, content.ID, "Spam", "Rollback test"))

	var report models.Report
	requireNoError(t, tx.Where("content_id = ?", content.ID).First(&report).Error)

	requireNoError(t, tx.Exec(`
		CREATE FUNCTION reject_report_upheld_action()
		RETURNS trigger AS $$
		BEGIN
			IF NEW.action = 'report_upheld' THEN
				RAISE EXCEPTION 'forced moderation action failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`).Error)

	requireNoError(t, tx.Exec(`
		CREATE TRIGGER reject_report_upheld_action_trigger
		BEFORE INSERT ON moderation_actions
		FOR EACH ROW
		EXECUTE FUNCTION reject_report_upheld_action()
	`).Error)

	err := s.Resolve(owner.ID, report.ID, true)
	if err == nil {
		t.Fatal("expected Resolve to fail when moderation action logging fails")
	}

	var updated models.Report
	requireNoError(t, tx.First(&updated, report.ID).Error)

	if updated.Status != "open" {
		t.Fatalf("report status = %q; want open after rollback", updated.Status)
	}

	if updated.ResolvedByID != nil || updated.ResolvedAt != nil {
		t.Fatal("resolution fields changed despite rollback")
	}

	var count int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND content_id = ?", owner.ID, content.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("moderation actions = %d; want 0", count)
	}
}

func TestRemoveRestore(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Moderation test",
		Body:           "Content to remove and restore",
	}

	requireNoError(t, createReview(s, author.ID, &content))

	requireNoError(t, s.SetRemoved(owner.ID, content.ID, true, "Violates content rules"))

	var updated models.Content
	requireNoError(t, tx.First(&updated, content.ID).Error)

	if updated.Status != models.ContentStatusRemoved {
		t.Fatalf("status = %q; want removed", updated.Status)
	}

	if updated.Title != content.Title || updated.Body != content.Body {
		t.Fatal("moderation removal changed content fields")
	}

	requireErrorIs(t,
		s.SetRemoved(owner.ID, content.ID, true, "Duplicate removal"),
		ErrConflict,
	)

	requireNoError(t, s.SetRemoved(owner.ID, content.ID, false, "Restoration approved"))

	requireNoError(t, tx.First(&updated, content.ID).Error)
	if updated.Status != models.ContentStatusVisible {
		t.Fatalf("status = %q; want visible", updated.Status)
	}

	requireErrorIs(t,
		s.SetRemoved(owner.ID, content.ID, false, "Duplicate restoration"),
		ErrConflict,
	)

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND content_id = ?", owner.ID, content.ID).
		Order("id ASC").
		Find(&actions).Error)

	if len(actions) != 2 {
		t.Fatalf("moderation actions = %d; want 2", len(actions))
	}

	if actions[0].Action != "content_removed" ||
		actions[1].Action != "content_restored" {
		t.Fatalf("unexpected moderation actions: %+v", actions)
	}

	if actions[0].Reason != "Violates content rules" ||
		actions[1].Reason != "Restoration approved" {
		t.Fatal("moderation reasons were not stored correctly")
	}

	if actions[0].CreatedAt.IsZero() || actions[1].CreatedAt.IsZero() {
		t.Fatal("moderation action timestamp is missing")
	}
}

func TestRemoveRestore_AuthorDeleted(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Author deleted post",
		Body:           "Content deleted by its author",
	}

	requireNoError(t, createReview(s, author.ID, &content))
	requireNoError(t, s.Delete(author.ID, content.ID))

	var deleted models.Content
	requireNoError(t, tx.First(&deleted, content.ID).Error)

	if deleted.Status != models.ContentStatusDeleted {
		t.Fatalf("status = %q; want deleted", deleted.Status)
	}

	requireErrorIs(t,
		s.SetRemoved(owner.ID, content.ID, false, "Attempted restoration"),
		ErrConflict,
	)

	requireErrorIs(t,
		s.SetRemoved(owner.ID, content.ID, true, "Attempted removal"),
		ErrConflict,
	)

	var unchanged models.Content
	requireNoError(t, tx.First(&unchanged, content.ID).Error)

	if unchanged.Status != models.ContentStatusDeleted {
		t.Fatalf("status = %q; want deleted", unchanged.Status)
	}

	var count int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("content_id = ?", content.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("moderation actions = %d; want 0", count)
	}
}

func TestRemoveRestore_CityScope(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	neighborhoodA := testutil.Neighborhood(t, tx, cityA)
	neighborhoodB := testutil.Neighborhood(t, tx, cityB)

	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermContentModerate,
		GrantedByID:   owner.ID,
		CityID:        &cityA.ID,
	})

	author := testutil.User(t, tx)

	contentA := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhoodA.ID,
		Title:          "City A content",
		Body:           "Content in city A",
	}
	contentB := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhoodB.ID,
		Title:          "City B content",
		Body:           "Content in city B",
	}

	requireNoError(t, createReview(s, author.ID, &contentA))
	requireNoError(t, createReview(s, author.ID, &contentB))

	requireNoError(t, s.SetRemoved(admin.ID, contentA.ID, true, "Valid city A removal"))

	requireErrorIs(t,
		s.SetRemoved(admin.ID, contentB.ID, true, "Unauthorized city B removal"),
		ErrNotAllowed,
	)

	var updatedA, updatedB models.Content
	requireNoError(t, tx.First(&updatedA, contentA.ID).Error)
	requireNoError(t, tx.First(&updatedB, contentB.ID).Error)

	if updatedA.Status != models.ContentStatusRemoved {
		t.Fatalf("city A status = %q; want removed", updatedA.Status)
	}

	if updatedB.Status != models.ContentStatusVisible {
		t.Fatalf("city B status = %q; want visible", updatedB.Status)
	}

	requireNoError(t, s.SetRemoved(admin.ID, contentA.ID, false, "Valid city A restoration"))

	requireNoError(t, tx.First(&updatedA, contentA.ID).Error)
	if updatedA.Status != models.ContentStatusVisible {
		t.Fatalf("city A status = %q; want visible", updatedA.Status)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ?", admin.ID).
		Order("id ASC").
		Find(&actions).Error)

	if len(actions) != 2 {
		t.Fatalf("moderation actions = %d; want 2", len(actions))
	}

	for _, action := range actions {
		if action.ContentID == nil || *action.ContentID != contentA.ID {
			t.Fatalf("unexpected action outside city A: %+v", action)
		}
	}
}

func TestRemoveRestore_RollbackOnLogFailure(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Rollback test",
		Body:           "Content must remain visible",
	}

	requireNoError(t, createReview(s, author.ID, &content))

	requireNoError(t, tx.Exec(`
		CREATE FUNCTION reject_content_removed_action()
		RETURNS trigger AS $$
		BEGIN
			IF NEW.action = 'content_removed' THEN
				RAISE EXCEPTION 'forced moderation action failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`).Error)

	requireNoError(t, tx.Exec(`
		CREATE TRIGGER reject_content_removed_action_trigger
		BEFORE INSERT ON moderation_actions
		FOR EACH ROW
		EXECUTE FUNCTION reject_content_removed_action()
	`).Error)

	err := s.SetRemoved(owner.ID, content.ID, true, "Forced rollback test")
	if err == nil {
		t.Fatal("expected SetRemoved to fail when moderation action logging fails")
	}

	var unchanged models.Content
	requireNoError(t, tx.First(&unchanged, content.ID).Error)

	if unchanged.Status != models.ContentStatusVisible {
		t.Fatalf("status = %q; want visible after rollback", unchanged.Status)
	}

	var count int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).
		Where("actor_id = ? AND content_id = ?", owner.ID, content.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("moderation actions = %d; want 0", count)
	}
}

func TestBan_Doubles(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	firstUser := testutil.User(t, tx)
	secondUser := testutil.User(t, tx)

	firstBan, err := s.Ban(owner.ID, firstUser.ID, "First violation")
	requireNoError(t, err)

	if firstBan.EndsAt == nil {
		t.Fatal("first ban must be temporary")
	}

	if duration := firstBan.EndsAt.Sub(firstBan.StartsAt); duration != 24*time.Hour {
		t.Fatalf("first ban duration = %v; want 24h", duration)
	}

	now := s.Now()
	expiredAt := now.Add(-24 * time.Hour)

	previous := models.Ban{
		UserID:     secondUser.ID,
		IssuedByID: owner.ID,
		Reason:     "Previous violation",
		StartsAt:   now.Add(-48 * time.Hour),
		EndsAt:     &expiredAt,
	}

	requireNoError(t, tx.Create(&previous).Error)

	secondBan, err := s.Ban(owner.ID, secondUser.ID, "Second violation")
	requireNoError(t, err)

	if secondBan.EndsAt == nil {
		t.Fatal("second ban must be temporary")
	}

	if duration := secondBan.EndsAt.Sub(secondBan.StartsAt); duration != 48*time.Hour {
		t.Fatalf("second ban duration = %v; want 48h", duration)
	}

	var count int64
	requireNoError(t, tx.Model(&models.Ban{}).
		Where("user_id = ?", secondUser.ID).
		Count(&count).Error)

	if count != 2 {
		t.Fatalf("ban count = %d; want 2", count)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND action = ?", owner.ID, "user_banned").
		Find(&actions).Error)

	if len(actions) != 2 {
		t.Fatalf("ban actions = %d; want 2", len(actions))
	}
}

func TestBan_SixthIsPermanent(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	user := testutil.User(t, tx)
	now := s.Now()

	for i := 0; i < 5; i++ {
		start := now.Add(-time.Duration(20+i) * 24 * time.Hour)
		end := start.Add(24 * time.Hour)

		previous := models.Ban{
			UserID:     user.ID,
			IssuedByID: owner.ID,
			Reason:     "Previous violation",
			StartsAt:   start,
			EndsAt:     &end,
		}

		requireNoError(t, tx.Create(&previous).Error)
	}

	ban, err := s.Ban(owner.ID, user.ID, "Sixth violation")
	requireNoError(t, err)

	if ban.EndsAt != nil {
		t.Fatalf("sixth ban ends at %v; want permanent ban", *ban.EndsAt)
	}

	if ban.LiftedAt != nil {
		t.Fatal("new permanent ban must not be lifted")
	}

	var count int64
	requireNoError(t, tx.Model(&models.Ban{}).
		Where("user_id = ? AND lifted_at IS NULL", user.ID).
		Count(&count).Error)

	if count != 6 {
		t.Fatalf("unlifted bans = %d; want 6", count)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND target_user_id = ? AND action = ?",
			owner.ID, user.ID, "user_banned").
		Find(&actions).Error)

	if len(actions) != 1 {
		t.Fatalf("ban actions = %d; want 1", len(actions))
	}
}

func TestBan_Protected(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermUsersBan,
		GrantedByID:   owner.ID,
	})
	targetAdmin := testutil.Admin(t, tx)
	ordinary := testutil.User(t, tx)

	_, err := s.Ban(owner.ID, owner.ID, "Self ban")
	requireErrorIs(t, err, ErrNotAllowed)

	_, err = s.Ban(admin.ID, admin.ID, "Self ban")
	requireErrorIs(t, err, ErrNotAllowed)

	_, err = s.Ban(admin.ID, owner.ID, "Ban owner")
	requireErrorIs(t, err, ErrNotAllowed)

	_, err = s.Ban(admin.ID, targetAdmin.ID, "Ban another admin")
	requireErrorIs(t, err, ErrNotAllowed)

	ban, err := s.Ban(owner.ID, targetAdmin.ID, "Admin violation")
	requireNoError(t, err)

	if ban == nil || ban.UserID != targetAdmin.ID {
		t.Fatalf("unexpected admin ban: %+v", ban)
	}

	ordinaryBan, err := s.Ban(admin.ID, ordinary.ID, "User violation")
	requireNoError(t, err)

	if ordinaryBan == nil || ordinaryBan.UserID != ordinary.ID {
		t.Fatalf("unexpected user ban: %+v", ordinaryBan)
	}

	var count int64
	requireNoError(t, tx.Model(&models.Ban{}).
		Count(&count).Error)

	if count != 2 {
		t.Fatalf("ban count = %d; want 2", count)
	}
}

func TestBan_LiftedNotCounted(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	user := testutil.User(t, tx)
	now := s.Now()

	expiredStart := now.Add(-72 * time.Hour)
	expiredEnd := now.Add(-48 * time.Hour)
	liftedAt := now.Add(-24 * time.Hour)

	liftedBan := models.Ban{
		UserID:     user.ID,
		IssuedByID: owner.ID,
		Reason:     "Lifted previous ban",
		StartsAt:   expiredStart,
		EndsAt:     &expiredEnd,
		LiftedAt:   &liftedAt,
	}
	requireNoError(t, tx.Create(&liftedBan).Error)

	activeHistoryStart := now.Add(-48 * time.Hour)
	activeHistoryEnd := now.Add(-24 * time.Hour)

	unliftedBan := models.Ban{
		UserID:     user.ID,
		IssuedByID: owner.ID,
		Reason:     "Expired but not lifted",
		StartsAt:   activeHistoryStart,
		EndsAt:     &activeHistoryEnd,
	}
	requireNoError(t, tx.Create(&unliftedBan).Error)

	ban, err := s.Ban(owner.ID, user.ID, "New violation")
	requireNoError(t, err)

	if ban.EndsAt == nil {
		t.Fatal("expected temporary ban")
	}

	duration := ban.EndsAt.Sub(ban.StartsAt)
	if duration != 48*time.Hour {
		t.Fatalf("ban duration = %v; want 48h", duration)
	}

	var count int64
	requireNoError(t, tx.Model(&models.Ban{}).
		Where("user_id = ? AND lifted_at IS NULL", user.ID).
		Count(&count).Error)

	if count != 2 {
		t.Fatalf("unlifted bans = %d; want 2", count)
	}
}

func TestLiftBan(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	user := testutil.User(t, tx)

	ban, err := s.Ban(owner.ID, user.ID, "First violation")
	requireNoError(t, err)

	if ban.LiftedAt != nil {
		t.Fatal("new ban must not be lifted")
	}

	requireNoError(t, s.LiftBan(owner.ID, ban.ID))

	var updated models.Ban
	requireNoError(t, tx.First(&updated, ban.ID).Error)

	if updated.LiftedAt == nil {
		t.Fatal("lifted_at is nil after LiftBan")
	}

	if updated.UserID != user.ID {
		t.Fatalf("ban user_id = %d; want %d", updated.UserID, user.ID)
	}

	requireErrorIs(t, s.LiftBan(owner.ID, ban.ID), ErrConflict)

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("actor_id = ? AND target_user_id = ?", owner.ID, user.ID).
		Order("id ASC").
		Find(&actions).Error)

	if len(actions) != 2 {
		t.Fatalf("moderation actions = %d; want 2", len(actions))
	}

	if actions[0].Action != "user_banned" {
		t.Fatalf("first action = %q; want user_banned", actions[0].Action)
	}

	if actions[1].Action != "ban_lifted" {
		t.Fatalf("second action = %q; want ban_lifted", actions[1].Action)
	}

	var count int64
	requireNoError(t, tx.Model(&models.Ban{}).
		Where("user_id = ? AND lifted_at IS NULL", user.ID).
		Count(&count).Error)

	if count != 0 {
		t.Fatalf("unlifted bans = %d; want 0", count)
	}
}

func TestBan_UpdatesScores(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)

	users := make([]models.User, 4)

	for i := range users {
		users[i] = testutil.User(t, tx)

		score := 5
		if i == 0 {
			score = 1
		}

		requireNoError(t, rate(s, users[i].ID, neighborhood.ID, score))
	}

	var before models.NeighborhoodScore
	requireNoError(t, tx.First(&before, "neighborhood_id = ?", neighborhood.ID).Error)

	if before.ReviewCount != 4 || before.Overall == nil {
		t.Fatalf("before ban: count = %d, overall = %v", before.ReviewCount, before.Overall)
	}

	beforeOverall := *before.Overall

	ban, err := s.Ban(owner.ID, users[0].ID, "Repeated violations")
	requireNoError(t, err)

	var during models.NeighborhoodScore
	requireNoError(t, tx.First(&during, "neighborhood_id = ?", neighborhood.ID).Error)

	if during.ReviewCount != 3 {
		t.Fatalf("during ban: rating count = %d; want 3", during.ReviewCount)
	}

	if during.Overall == nil {
		t.Fatal("overall score is nil during ban")
	}

	if *during.Overall <= beforeOverall {
		t.Fatalf("overall did not increase after ban: before = %f, during = %f",
			beforeOverall, *during.Overall)
	}

	requireNoError(t, s.LiftBan(owner.ID, ban.ID))

	var after models.NeighborhoodScore
	requireNoError(t, tx.First(&after, "neighborhood_id = ?", neighborhood.ID).Error)

	if after.ReviewCount != 4 {
		t.Fatalf("after lift: rating count = %d; want 4", after.ReviewCount)
	}

	if after.Overall == nil {
		t.Fatal("overall score is nil after lift")
	}

	if math.Abs(*after.Overall-beforeOverall) > 1e-9 {
		t.Fatalf("overall not restored: before = %f, after = %f",
			beforeOverall, *after.Overall)
	}
}

func TestBan_ConcurrentReview(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	city := testutil.City(t, db, "open")
	neighborhood := testutil.Neighborhood(t, db, city)

	users := make([]models.User, 4)

	for i := range users {
		users[i] = testutil.User(t, db)

		requireNoError(t, rate(s, users[i].ID, neighborhood.ID, 5))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	concurrentService := testService(db.WithContext(ctx))

	start := make(chan struct{})
	banResult := make(chan error, 1)
	ratingResult := make(chan error, 1)

	go func() {
		<-start
		_, err := concurrentService.Ban(owner.ID, users[0].ID, "Concurrent test")
		banResult <- err
	}()

	go func() {
		<-start
		ratingResult <- rate(concurrentService, users[0].ID, neighborhood.ID, 1)
	}()

	close(start)

	select {
	case err := <-banResult:
		requireNoError(t, err)
	case <-ctx.Done():
		t.Fatalf("Ban timed out: %v", ctx.Err())
	}

	select {
	case err := <-ratingResult:
		if err != nil && !errors.Is(err, ErrNotAllowed) {
			t.Fatalf("unexpected CreateReview error: %v", err)
		}
	case <-ctx.Done():
		t.Fatalf("CreateReview timed out: %v", ctx.Err())
	}

	var score models.NeighborhoodScore
	requireNoError(t, db.First(
		&score,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error)

	if score.ReviewCount != 3 {
		t.Fatalf("rating count = %d; want 3", score.ReviewCount)
	}

	if score.Overall == nil || math.Abs(*score.Overall-5) > 1e-9 {
		t.Fatalf("overall = %v; want 5", score.Overall)
	}
}

func TestSearchUsers_Permission(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	admin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermUsersView,
		GrantedByID:   owner.ID,
	})
	withoutGrant := testutil.Admin(t, tx)
	ordinary := testutil.User(t, tx)

	_, err := s.SearchUsers(owner.ID, "", 10, 0)
	requireNoError(t, err)

	_, err = s.SearchUsers(admin.ID, "", 10, 0)
	requireNoError(t, err)

	_, err = s.SearchUsers(withoutGrant.ID, "", 10, 0)
	requireErrorIs(t, err, ErrNotAllowed)

	_, err = s.SearchUsers(ordinary.ID, "", 10, 0)
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestSearchUsers_Matching(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	user := testutil.User(t, tx)

	requireNoError(t, tx.Model(&user).Updates(map[string]any{
		"display_name": "UniqueSearch%Name",
		"email":        "unique-search@example.test",
	}).Error)

	for _, query := range []string{
		"  UNIQUESEARCH  ",
		"UNIQUE-SEARCH@",
		"UniqueSearch%",
	} {
		users, err := s.SearchUsers(owner.ID, query, 10, 0)
		requireNoError(t, err)

		if len(users) != 1 || users[0].ID != user.ID {
			t.Fatalf("unexpected search results for %q", query)
		}

		if users[0].PasswordHash != "" {
			t.Fatal("password hash must not be returned")
		}
	}

	users, err := s.SearchUsers(owner.ID, "UniqueSearch_", 10, 0)
	requireNoError(t, err)

	if len(users) != 0 {
		t.Fatal("underscore must be matched literally")
	}

	users, err = s.SearchUsers(owner.ID, "no-matching-user", 10, 0)
	requireNoError(t, err)

	if users == nil || len(users) != 0 {
		t.Fatal("expected an empty non-nil slice")
	}
}

func TestSearchUsers_Pagination(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)

	first := testutil.User(t, tx)
	second := testutil.User(t, tx)
	third := testutil.User(t, tx)

	for _, user := range []models.User{first, second, third} {
		requireNoError(t, tx.Model(&user).
			Update("display_name", "PaginationTarget").Error)
	}

	users, err := s.SearchUsers(owner.ID, "PaginationTarget", 2, 0)
	requireNoError(t, err)

	if len(users) != 2 ||
		users[0].ID != first.ID ||
		users[1].ID != second.ID {
		t.Fatal("unexpected first page")
	}

	users, err = s.SearchUsers(owner.ID, "PaginationTarget", 2, 2)
	requireNoError(t, err)

	if len(users) != 1 || users[0].ID != third.ID {
		t.Fatal("unexpected second page")
	}
}

func TestSearchUsers_Invalid(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)

	_, err := s.SearchUsers(0, "", 10, 0)
	requireErrorIs(t, err, ErrInvalid)

	_, err = s.SearchUsers(owner.ID, "", 10, -1)
	requireErrorIs(t, err, ErrInvalid)

	_, err = s.SearchUsers(owner.ID, "", -1, 0)
	requireErrorIs(t, err, ErrInvalid)

	_, err = s.SearchUsers(owner.ID, string([]byte{0xff}), 10, 0)
	requireErrorIs(t, err, ErrInvalid)

	_, err = s.SearchUsers(owner.ID, "invalid\x00query", 10, 0)
	requireErrorIs(t, err, ErrInvalid)
}

func TestStats_City(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")

	neighA1 := testutil.Neighborhood(t, tx, cityA)
	neighA2 := testutil.Neighborhood(t, tx, cityA)
	neighB := testutil.Neighborhood(t, tx, cityB)

	rateAll := func(neighborhoodID uint, overall int) []models.User {
		users := make([]models.User, 3)

		for i := range users {
			users[i] = testutil.User(t, tx)
			requireNoError(t, rate(s, users[i].ID, neighborhoodID, overall))
		}

		return users
	}

	ratersA1 := rateAll(neighA1.ID, 2)
	ratersA2 := rateAll(neighA2.ID, 4)
	ratersB := rateAll(neighB.ID, 5)

	authorA := testutil.User(t, tx)
	contentA := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighA1.ID,
		Title:          "City A review",
		Body:           "Review in city A",
	}
	requireNoError(t, createReview(s, authorA.ID, &contentA))

	authorB := testutil.User(t, tx)
	contentB := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighB.ID,
		Title:          "City B post",
		Body:           "Post in city B",
	}
	requireNoError(t, createReview(s, authorB.ID, &contentB))

	requireNoError(t, s.Report(authorB.ID, contentA.ID, "Spam A", "Report in city A"))
	requireNoError(t, s.Report(authorA.ID, contentB.ID, "Spam B", "Report in city B"))

	ordinary := testutil.User(t, tx)
	scopedAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermStatsView,
		GrantedByID:   owner.ID,
		CityID:        &cityA.ID,
	})

	assertStats := func(stats *Stats, users, ratings, reviews, reports int64,
		distribution map[int]int64,
	) {
		t.Helper()

		if stats == nil {
			t.Fatal("stats is nil")
		}
		if stats.Users != users {
			t.Fatalf("users = %d; want %d", stats.Users, users)
		}
		if stats.RatedReviews != ratings {
			t.Fatalf("ratings = %d; want %d", stats.RatedReviews, ratings)
		}
		if stats.Reviews != reviews {
			t.Fatalf("reviews = %d; want %d", stats.Reviews, reviews)
		}
		if stats.OpenReports != reports {
			t.Fatalf("open reports = %d; want %d", stats.OpenReports, reports)
		}
		if len(stats.ScoreDistribution) != len(distribution) {
			t.Fatalf("score distribution = %v; want %v",
				stats.ScoreDistribution, distribution)
		}
		for score, want := range distribution {
			if stats.ScoreDistribution[score] != want {
				t.Fatalf("score distribution = %v; want %v",
					stats.ScoreDistribution, distribution)
			}
		}
	}

	statsA, err := s.Stats(owner.ID, &cityA.ID)
	requireNoError(t, err)
	assertStats(statsA,
		int64(len(ratersA1)+len(ratersA2)+1),
		6, 7, 1,
		map[int]int64{2: 1, 4: 1},
	)

	statsB, err := s.Stats(owner.ID, &cityB.ID)
	requireNoError(t, err)
	assertStats(statsB,
		int64(len(ratersB)+1),
		3, 4, 1,
		map[int]int64{5: 1},
	)

	statsAll, err := s.Stats(owner.ID, nil)
	requireNoError(t, err)
	assertStats(statsAll,
		1+int64(len(ratersA1)+len(ratersA2)+len(ratersB)+2+2),
		9, 11, 2,
		map[int]int64{2: 1, 4: 1, 5: 1},
	)

	statsScoped, err := s.Stats(scopedAdmin.ID, &cityA.ID)
	requireNoError(t, err)
	assertStats(statsScoped,
		int64(len(ratersA1)+len(ratersA2)+1),
		6, 7, 1,
		map[int]int64{2: 1, 4: 1},
	)

	_, err = s.Stats(scopedAdmin.ID, &cityB.ID)
	requireErrorIs(t, err, ErrNotAllowed)

	_, err = s.Stats(scopedAdmin.ID, nil)
	requireErrorIs(t, err, ErrNotAllowed)

	_, err = s.Stats(ordinary.ID, &cityA.ID)
	requireErrorIs(t, err, ErrNotAllowed)

	missingCity := uint(999999)
	_, err = s.Stats(owner.ID, &missingCity)
	requireErrorIs(t, err, ErrNotFound)

	zeroCity := uint(0)
	_, err = s.Stats(owner.ID, &zeroCity)
	requireErrorIs(t, err, ErrInvalid)

	_, err = s.Stats(0, nil)
	requireErrorIs(t, err, ErrInvalid)
}

func TestSaveSetting_Invalid(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	adminWithoutSetting := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermUsersView,
		GrantedByID:   owner.ID,
	})
	ordinary := testutil.User(t, tx)

	invalid := []struct {
		key   string
		value float64
	}{
		{"unknown.key", 1},
		{"", 1},
		{"trust_max", 0},
		{"trust_max", -1},
		{"trust_max", 0.1},
		{"trust_max", 0.24},
		{"trust_max", 0.249999},
		{"trust_max", math.NaN()},
		{"trust_max", math.Inf(1)},
		{"half_life_days", 1.5},
		{"min_ratings", 2.5},
		{"ban_base_days", 1.5},
		{"max_timed_bans", 5.5},
		{"min_karma_to_apply", 10.25},
		{"min_ratings", 0},
		{"min_ratings", float64(math.MaxInt32) + 1},
		{"min_ratings", 1e308},
		{"min_ratings", math.MaxFloat64},
		{"half_life_days", float64(math.MaxInt32) + 1},
		{"half_life_days", 1e308},
		{"ban_base_days", float64(math.MaxInt32) + 1},
		{"ban_base_days", 1e308},
		{"max_timed_bans", math.MaxFloat64},
		{"min_karma_to_apply", 1e308},
	}

	for _, tc := range invalid {
		requireErrorIs(t, s.SaveSetting(owner.ID, tc.key, tc.value), ErrInvalid)
	}

	requireErrorIs(t, s.SaveSetting(0, "trust_max", 2), ErrInvalid)
	requireErrorIs(t, s.SaveSetting(adminWithoutSetting.ID, "trust_max", 2), ErrNotAllowed)
	requireErrorIs(t, s.SaveSetting(ordinary.ID, "trust_max", 2), ErrNotAllowed)

	var actionCount int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).Count(&actionCount).Error)
	if actionCount != 0 {
		t.Fatalf("moderation actions = %d; want 0 for invalid updates", actionCount)
	}

	var settingCount int64
	requireNoError(t, tx.Model(&models.ScoringSetting{}).Count(&settingCount).Error)
	if settingCount != 0 {
		t.Fatalf("scoring settings = %d; want 0 for invalid updates", settingCount)
	}

	requireNoError(t, s.SaveSetting(owner.ID, "trust_max", 2.5))

	var setting models.ScoringSetting
	requireNoError(t, tx.First(&setting, "key = ?", "trust_max").Error)
	if setting.Value != 2.5 || setting.UpdatedAt.IsZero() {
		t.Fatalf("unexpected stored setting: %+v", setting)
	}

	requireNoError(t, s.SaveSetting(owner.ID, "min_ratings", float64(math.MaxInt32)))

	var boundarySetting models.ScoringSetting
	requireNoError(t, tx.First(&boundarySetting, "key = ?", "min_ratings").Error)
	if boundarySetting.Value != float64(math.MaxInt32) {
		t.Fatalf("boundary setting = %v; want %v",
			boundarySetting.Value, float64(math.MaxInt32))
	}
}

func TestSaveSetting_RecalculatesScores(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")
	neighA := testutil.Neighborhood(t, tx, cityA)
	neighB := testutil.Neighborhood(t, tx, cityB)

	rateAll := func(neighborhoodID uint) {
		for i := 0; i < 3; i++ {
			user := testutil.User(t, tx)
			requireNoError(t, rate(s, user.ID, neighborhoodID, 3))
		}
	}

	rateAll(neighA.ID)
	rateAll(neighB.ID)

	var beforeA, beforeB models.NeighborhoodScore
	requireNoError(t, tx.First(&beforeA, "neighborhood_id = ?", neighA.ID).Error)
	requireNoError(t, tx.First(&beforeB, "neighborhood_id = ?", neighB.ID).Error)
	if beforeA.Overall == nil || math.Abs(*beforeA.Overall-3) > 1e-9 {
		t.Fatalf("neighborhood A overall = %v; want 3", beforeA.Overall)
	}
	if beforeB.Overall == nil || math.Abs(*beforeB.Overall-3) > 1e-9 {
		t.Fatalf("neighborhood B overall = %v; want 3", beforeB.Overall)
	}

	// Three reviews of new accounts weigh 3 times their trust, and 1.5 when it
	// can be at most a half.
	requireFloatClose(t, beforeA.Confidence, 3*oneReviewTrust/(3*oneReviewTrust+10))
	requireNoError(t, s.SaveSetting(owner.ID, "trust_max", 0.5))
	for _, id := range []uint{neighA.ID, neighB.ID} {
		requireFloatClose(t, storedScore(t, tx, id).Confidence, 1.5/11.5)
	}

	// How many reviews are enough changes no stored score.
	requireNoError(t, s.SaveSetting(owner.ID, "min_ratings", 4))
	detail, err := s.NeighborhoodDetail(neighA.ID)
	requireNoError(t, err)
	if detail.Score.Enough || detail.Score.ReviewCount != 3 || detail.Score.Aspects[0].Enough {
		t.Fatalf("score with 3 of 4 reviews = %+v; want not enough", detail.Score)
	}
	requireNoError(t, s.SaveSetting(owner.ID, "min_ratings", 3))
	detail, err = s.NeighborhoodDetail(neighA.ID)
	requireNoError(t, err)
	if !detail.Score.Enough || !detail.Score.Aspects[0].Enough {
		t.Fatalf("score with 3 of 3 reviews = %+v; want enough", detail.Score)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("action = ?", "setting_updated").
		Order("id ASC").
		Find(&actions).Error)

	if len(actions) != 3 {
		t.Fatalf("setting actions = %d; want 3", len(actions))
	}

	for i, action := range actions {
		if action.ActorID != owner.ID ||
			!strings.Contains(action.Reason, []string{"trust_max", "min_ratings", "min_ratings"}[i]) ||
			action.CreatedAt.IsZero() {
			t.Fatalf("unexpected setting action: %+v", action)
		}
	}
}

func TestSaveSetting_RollbackOnLogFailure(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)

	for i := 0; i < 3; i++ {
		user := testutil.User(t, tx)
		requireNoError(t, rate(s, user.ID, neighborhood.ID, 3))
	}

	requireNoError(t, tx.Exec(`
		CREATE FUNCTION reject_setting_updated_action()
		RETURNS trigger AS $$
		BEGIN
			IF NEW.action = 'setting_updated' THEN
				RAISE EXCEPTION 'forced moderation action failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`).Error)

	requireNoError(t, tx.Exec(`
		CREATE TRIGGER reject_setting_updated_action_trigger
		BEFORE INSERT ON moderation_actions
		FOR EACH ROW
		EXECUTE FUNCTION reject_setting_updated_action()
	`).Error)

	err := s.SaveSetting(owner.ID, "trust_max", 0.5)
	if err == nil {
		t.Fatal("expected SaveSetting to fail when moderation action logging fails")
	}

	var settingCount int64
	requireNoError(t, tx.Model(&models.ScoringSetting{}).
		Where("key = ?", "trust_max").
		Count(&settingCount).Error)
	if settingCount != 0 {
		t.Fatalf("scoring settings = %d; want 0 after rollback", settingCount)
	}

	var score models.NeighborhoodScore
	requireNoError(t, tx.First(&score, "neighborhood_id = ?", neighborhood.ID).Error)
	requireFloatClose(t, score.Confidence, 3*oneReviewTrust/(3*oneReviewTrust+10))
	if score.Overall == nil || math.Abs(*score.Overall-3) > 1e-9 {
		t.Fatalf("overall = %v; want 3 after rollback", score.Overall)
	}
}

func requireStats(t *testing.T, stats *Stats, users, ratings, reviews, reports int64,
	distribution map[int]int64,
) {
	t.Helper()

	if stats == nil {
		t.Fatal("stats is nil")
	}
	if stats.Users != users {
		t.Fatalf("users = %d; want %d", stats.Users, users)
	}
	if stats.RatedReviews != ratings {
		t.Fatalf("ratings = %d; want %d", stats.RatedReviews, ratings)
	}
	if stats.Reviews != reviews {
		t.Fatalf("reviews = %d; want %d", stats.Reviews, reviews)
	}
	if stats.OpenReports != reports {
		t.Fatalf("open reports = %d; want %d", stats.OpenReports, reports)
	}
	if stats.ScoreDistribution == nil {
		t.Fatal("score distribution is nil")
	}
	if len(stats.ScoreDistribution) != len(distribution) {
		t.Fatalf("score distribution = %v; want %v",
			stats.ScoreDistribution, distribution)
	}
	for score, want := range distribution {
		if stats.ScoreDistribution[score] != want {
			t.Fatalf("score distribution = %v; want %v",
				stats.ScoreDistribution, distribution)
		}
	}
}

func TestModerationInput_NULCharacters(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)
	reporter := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "NUL validation post",
		Body:           "Content for NUL validation",
	}
	requireNoError(t, createReview(s, author.ID, &content))

	requireErrorIs(t, s.Report(
		reporter.ID, content.ID, "bad\x00reason", "details",
	), ErrInvalid)
	requireErrorIs(t, s.Report(
		reporter.ID, content.ID, "reason", "bad\x00details",
	), ErrInvalid)
	requireErrorIs(t, s.SetRemoved(
		owner.ID, content.ID, true, "bad\x00reason",
	), ErrInvalid)
	_, err := s.Ban(owner.ID, reporter.ID, "bad\x00reason")
	requireErrorIs(t, err, ErrInvalid)
	_, err = s.Ban(owner.ID, reporter.ID, string([]byte{0xff}))
	requireErrorIs(t, err, ErrInvalid)

	var reportCount, banCount, actionCount int64
	requireNoError(t, tx.Model(&models.Report{}).Count(&reportCount).Error)
	requireNoError(t, tx.Model(&models.Ban{}).Count(&banCount).Error)
	requireNoError(t, tx.Model(&models.ModerationAction{}).Count(&actionCount).Error)
	if reportCount != 0 || banCount != 0 || actionCount != 0 {
		t.Fatalf("NUL input wrote rows: reports=%d bans=%d actions=%d",
			reportCount, banCount, actionCount)
	}

	var unchanged models.Content
	requireNoError(t, tx.First(&unchanged, content.ID).Error)
	if unchanged.Status != models.ContentStatusVisible {
		t.Fatalf("content status = %q; want visible", unchanged.Status)
	}
}

func TestSaveSetting_RejectedLeavesStoredSettingUnchanged(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)

	requireNoError(t, s.SaveSetting(owner.ID, "min_ratings", 7))
	requireNoError(t, s.SaveSetting(owner.ID, "ban_base_days", 3))

	for _, key := range []string{"min_ratings", "ban_base_days", "max_timed_bans"} {
		for _, value := range []float64{
			float64(math.MaxInt32) + 1,
			1e308,
			math.MaxFloat64,
		} {
			requireErrorIs(t, s.SaveSetting(owner.ID, key, value), ErrInvalid)
		}
	}

	var minRatings, baseDays models.ScoringSetting
	requireNoError(t, tx.First(&minRatings, "key = ?", "min_ratings").Error)
	requireNoError(t, tx.First(&baseDays, "key = ?", "ban_base_days").Error)
	if minRatings.Value != 7 || baseDays.Value != 3 {
		t.Fatalf("stored settings changed after rejected updates: min_ratings=%v ban_base_days=%v",
			minRatings.Value, baseDays.Value)
	}

	var actionCount int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).Count(&actionCount).Error)
	if actionCount != 2 {
		t.Fatalf("moderation actions = %d; want 2 successful updates only", actionCount)
	}
}

func TestStats_DistinctUsersAcrossNeighborhoods(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	cityA := testutil.City(t, tx, "open")
	cityB := testutil.City(t, tx, "open")
	neighA1 := testutil.Neighborhood(t, tx, cityA)
	neighA2 := testutil.Neighborhood(t, tx, cityA)
	neighB := testutil.Neighborhood(t, tx, cityB)

	shared := testutil.User(t, tx)
	raterOnly := testutil.User(t, tx)
	authorOnly := testutil.User(t, tx)
	outside := testutil.User(t, tx)
	// This user has no content and must not be counted in city stats.
	testutil.User(t, tx)

	rateAll := func(user models.User, neighborhood models.Neighborhood) {
		t.Helper()
		requireNoError(t, rate(s, user.ID, neighborhood.ID, 5))
	}
	create := func(author models.User, neighborhood models.Neighborhood,
		kind, title string,
	) {
		t.Helper()
		content := models.Content{
			Kind:           kind,
			NeighborhoodID: neighborhood.ID,
			Title:          title,
			Body:           "Body for " + title,
		}
		requireNoError(t, createReview(s, author.ID, &content))
	}

	rateAll(shared, neighA1)
	rateAll(shared, neighA2)
	rateAll(raterOnly, neighA1)
	rateAll(outside, neighB)

	create(shared, neighA1, models.ContentKindReview, "Shared review A1")
	create(shared, neighA2, models.ContentKindReview, "Shared post A2")
	create(authorOnly, neighA2, models.ContentKindReview, "Author review A2")
	create(outside, neighB, models.ContentKindReview, "Outside post B")

	statsA, err := s.Stats(owner.ID, &cityA.ID)
	requireNoError(t, err)
	requireStats(t, statsA, 3, 3, 6, 0, map[int]int64{5: 2})

	statsB, err := s.Stats(owner.ID, &cityB.ID)
	requireNoError(t, err)
	requireStats(t, statsB, 1, 1, 2, 0, map[int]int64{5: 1})

	statsAll, err := s.Stats(owner.ID, nil)
	requireNoError(t, err)
	requireStats(t, statsAll, 6, 4, 8, 0, map[int]int64{5: 3})
}

func TestStats_ScoreRoundingAndNullScores(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	emptyCity := testutil.City(t, tx, "open")

	neigh45 := testutil.Neighborhood(t, tx, city)
	neigh34 := testutil.Neighborhood(t, tx, city)
	neigh25 := testutil.Neighborhood(t, tx, city)
	neighNull := testutil.Neighborhood(t, tx, city)
	neighNoRow := testutil.Neighborhood(t, tx, emptyCity)

	scores := []struct {
		neighborhoodID uint
		overall        *float64
	}{
		{neigh45.ID, func() *float64 { v := 4.5; return &v }()},
		{neigh34.ID, func() *float64 { v := 3.4; return &v }()},
		{neigh25.ID, func() *float64 { v := 2.5; return &v }()},
		{neighNull.ID, nil},
	}
	for _, entry := range scores {
		requireNoError(t, tx.Create(&models.NeighborhoodScore{
			NeighborhoodID: entry.neighborhoodID,
			Overall:        entry.overall,
			ReviewCount:    3,
			ComputedAt:     s.Now(),
		}).Error)
	}

	// 4.5 rounds to 5, 3.4 and 2.5 round to 3; NULL and missing rows are skipped.
	want := map[int]int64{5: 1, 3: 2}

	statsCity, err := s.Stats(owner.ID, &city.ID)
	requireNoError(t, err)
	requireStats(t, statsCity, 0, 0, 0, 0, want)

	statsAll, err := s.Stats(owner.ID, nil)
	requireNoError(t, err)
	requireStats(t, statsAll, 1, 0, 0, 0, want)

	statsEmpty, err := s.Stats(owner.ID, &emptyCity.ID)
	requireNoError(t, err)
	requireStats(t, statsEmpty, 0, 0, 0, 0, map[int]int64{})

	var noRow models.NeighborhoodScore
	if err := tx.First(&noRow, "neighborhood_id = ?", neighNoRow.ID).Error; err == nil {
		t.Fatal("unexpected neighborhood score row for empty city")
	}
}

func TestOpenReports_ExcludesClosed(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)
	author := testutil.User(t, tx)
	reporterA := testutil.User(t, tx)
	reporterB := testutil.User(t, tx)

	content := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: neighborhood.ID,
		Title:          "Reported post",
		Body:           "Content with closed reports",
	}
	requireNoError(t, createReview(s, author.ID, &content))
	requireNoError(t, s.Report(reporterA.ID, content.ID, "Spam A", "Details A"))
	requireNoError(t, s.Report(reporterB.ID, content.ID, "Spam B", "Details B"))

	var reportA, reportB models.Report
	requireNoError(t, tx.
		Where("reporter_id = ? AND content_id = ?", reporterA.ID, content.ID).
		First(&reportA).Error)
	requireNoError(t, tx.
		Where("reporter_id = ? AND content_id = ?", reporterB.ID, content.ID).
		First(&reportB).Error)

	open, err := s.OpenReports(owner.ID, city.ID)
	requireNoError(t, err)
	if len(open) != 2 {
		t.Fatalf("open reports = %d; want 2", len(open))
	}

	requireNoError(t, s.Resolve(owner.ID, reportA.ID, true))
	requireNoError(t, s.Resolve(owner.ID, reportB.ID, false))

	open, err = s.OpenReports(owner.ID, city.ID)
	requireNoError(t, err)
	if open == nil || len(open) != 0 {
		t.Fatalf("open reports after resolution = %+v; want empty non-nil slice", open)
	}

	stats, err := s.Stats(owner.ID, &city.ID)
	requireNoError(t, err)
	requireStats(t, stats, 1, 0, 1, 0, map[int]int64{})

	// The same reporter cannot report it again, but somebody else can.
	requireErrorIs(t, s.Report(reporterA.ID, content.ID, "Follow-up", "Same reporter"), ErrConflict)
	reporterC := testutil.User(t, tx)
	requireNoError(t, s.Report(reporterC.ID, content.ID, "Follow-up", "New open report"))
	open, err = s.OpenReports(owner.ID, city.ID)
	requireNoError(t, err)
	if len(open) != 1 || open[0].Status != "open" {
		t.Fatalf("open reports after follow-up = %+v; want one open report", open)
	}
}

func TestStats_EmptyCityAndPermissions(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	emptyCity := testutil.City(t, tx, "open")
	otherCity := testutil.City(t, tx, "open")
	neighOther := testutil.Neighborhood(t, tx, otherCity)
	activityUser := testutil.User(t, tx)

	requireNoError(t, rate(s, activityUser.ID, neighOther.ID, 5))

	globalAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermStatsView,
		GrantedByID:   owner.ID,
	})
	scopedAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermStatsView,
		GrantedByID:   owner.ID,
		CityID:        &emptyCity.ID,
	})
	adminWithoutGrant := testutil.Admin(t, tx)
	ordinary := testutil.User(t, tx)

	empty := map[int]int64{}

	stats, err := s.Stats(owner.ID, &emptyCity.ID)
	requireNoError(t, err)
	requireStats(t, stats, 0, 0, 0, 0, empty)

	open, err := s.OpenReports(owner.ID, emptyCity.ID)
	requireNoError(t, err)
	if open == nil || len(open) != 0 {
		t.Fatalf("empty city open reports = %+v; want empty non-nil slice", open)
	}

	stats, err = s.Stats(globalAdmin.ID, nil)
	requireNoError(t, err)
	requireStats(t, stats, 6, 1, 1, 0, map[int]int64{5: 1})

	stats, err = s.Stats(globalAdmin.ID, &emptyCity.ID)
	requireNoError(t, err)
	requireStats(t, stats, 0, 0, 0, 0, empty)

	stats, err = s.Stats(scopedAdmin.ID, &emptyCity.ID)
	requireNoError(t, err)
	requireStats(t, stats, 0, 0, 0, 0, empty)

	_, err = s.Stats(scopedAdmin.ID, nil)
	requireErrorIs(t, err, ErrNotAllowed)
	_, err = s.Stats(scopedAdmin.ID, &otherCity.ID)
	requireErrorIs(t, err, ErrNotAllowed)
	_, err = s.Stats(adminWithoutGrant.ID, &emptyCity.ID)
	requireErrorIs(t, err, ErrNotAllowed)
	_, err = s.Stats(ordinary.ID, &emptyCity.ID)
	requireErrorIs(t, err, ErrNotAllowed)
}

func TestSaveSetting_TrustMaxBoundary(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)

	for _, value := range []float64{0.1, 0.24, 0.249999} {
		requireErrorIs(t, s.SaveSetting(owner.ID, "trust_max", value), ErrInvalid)
	}

	var count int64
	requireNoError(t, tx.Model(&models.ScoringSetting{}).Count(&count).Error)
	if count != 0 {
		t.Fatalf("scoring settings = %d; want 0 below trust_max 0.25", count)
	}

	requireNoError(t, s.SaveSetting(owner.ID, "trust_max", 0.25))

	var setting models.ScoringSetting
	requireNoError(t, tx.First(&setting, "key = ?", "trust_max").Error)
	if setting.Value != 0.25 {
		t.Fatalf("trust_max = %v; want 0.25", setting.Value)
	}

	requireErrorIs(t, s.SaveSetting(owner.ID, "trust_max", 0.249), ErrInvalid)
	requireNoError(t, tx.First(&setting, "key = ?", "trust_max").Error)
	if setting.Value != 0.25 {
		t.Fatalf("trust_max = %v; want unchanged 0.25 after rejection", setting.Value)
	}

	requireNoError(t, s.SaveSetting(owner.ID, "trust_max", 0.26))
	requireNoError(t, tx.First(&setting, "key = ?", "trust_max").Error)
	if setting.Value != 0.26 {
		t.Fatalf("trust_max = %v; want 0.26", setting.Value)
	}
}

// waitForAdvisoryLock waits until a backend holds or waits for the user
// moderation advisory lock used by repository.LockUserModeration.
func waitForAdvisoryLock(
	t *testing.T, db *gorm.DB, userID uint, granted bool, ctx context.Context,
) {
	t.Helper()

	for {
		var found int64
		err := db.Raw(`
			SELECT 1 FROM pg_locks
			WHERE locktype = 'advisory'
			  AND classid::bigint = ? AND objid::bigint = ? AND objsubid = 1
			  AND granted = ?
			LIMIT 1
		`, int64(150015), int64(userID), granted).Scan(&found).Error
		requireNoError(t, err)
		if found == 1 {
			return
		}

		select {
		case <-ctx.Done():
			t.Fatalf("advisory lock (granted=%v) for user %d not observed: %v",
				granted, userID, ctx.Err())
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// waitForRowLockWait waits until a backend is blocked on a row lock held by a
// gate transaction.
func waitForRowLockWait(t *testing.T, db *gorm.DB, ctx context.Context) {
	t.Helper()

	for {
		var found int64
		err := db.Raw(`
			SELECT 1 FROM pg_locks
			WHERE locktype IN ('transactionid', 'tuple') AND NOT granted
			LIMIT 1
		`).Scan(&found).Error
		requireNoError(t, err)
		if found == 1 {
			return
		}

		select {
		case <-ctx.Done():
			t.Fatalf("row lock wait not observed: %v", ctx.Err())
		case <-time.After(5 * time.Millisecond):
		}
	}
}

// TestBan_ConcurrentFirstReviewInNewNeighborhood verifies that N's cached score
// excludes U's review after U is banned, with overlapping reviews and Ban
// operations in both execution orders. Expected invariant: with U banned, N's
// cached score excludes U's review.
func TestBan_ConcurrentFirstReviewInNewNeighborhood(t *testing.T) {
	type fixture struct {
		db           *gorm.DB
		s            *Service
		owner        models.User
		user         models.User
		neighborhood models.Neighborhood
	}

	setup := func(t *testing.T) fixture {
		t.Helper()

		db := testutil.NewDB(t)
		s := testService(db)
		owner := testutil.Owner(t, db)
		city := testutil.City(t, db, "open")
		neighborhood := testutil.Neighborhood(t, db, city)
		user := testutil.User(t, db)

		for i := 0; i < 3; i++ {
			other := testutil.User(t, db)
			requireNoError(t, rate(s, other.ID, neighborhood.ID, 5))
		}

		return fixture{db, s, owner, user, neighborhood}
	}

	starsOfUser := func(f fixture) int64 {
		var count int64
		requireNoError(t, f.db.Table("review_aspects").
			Joins("JOIN contents ON contents.id = review_aspects.content_id").
			Where("contents.author_id = ?", f.user.ID).Count(&count).Error)
		return count
	}

	assertBanned := func(t *testing.T, f fixture) {
		t.Helper()

		var banCount int64
		requireNoError(t, f.db.Model(&models.Ban{}).
			Where("user_id = ?", f.user.ID).Count(&banCount).Error)
		if banCount != 1 {
			t.Fatalf("bans = %d; want 1", banCount)
		}

		var score models.NeighborhoodScore
		requireNoError(t, f.db.First(
			&score, "neighborhood_id = ?", f.neighborhood.ID,
		).Error)
		if score.ReviewCount != 3 {
			t.Fatalf("rating count with banned user = %d; want 3", score.ReviewCount)
		}
		if score.Overall == nil || math.Abs(*score.Overall-5) > 1e-9 {
			t.Fatalf("overall with banned user = %v; want 5", score.Overall)
		}
	}

	t.Run("ReviewFirst", func(t *testing.T) {
		f := setup(t)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		// Gate holds N's cached score row so the review pauses after
		// inserting U's uncommitted stars, while holding U's advisory lock.
		gate := f.db.Begin()
		requireNoError(t, gate.Error)
		t.Cleanup(func() { _ = gate.Rollback().Error })
		requireNoError(t, gate.Exec(`
			SELECT neighborhood_id FROM neighborhood_scores
			WHERE neighborhood_id = ? FOR UPDATE
		`, f.neighborhood.ID).Error)

		saveResult := make(chan error, 1)
		go func() {
			saveResult <- rate(testService(f.db.WithContext(ctx)), f.user.ID, f.neighborhood.ID, 1)
		}()

		waitForAdvisoryLock(t, f.db, f.user.ID, true, ctx)
		waitForRowLockWait(t, f.db, ctx)

		banResult := make(chan error, 1)
		go func() {
			_, err := testService(f.db.WithContext(ctx)).Ban(
				f.owner.ID, f.user.ID, "Concurrent first review",
			)
			banResult <- err
		}()

		waitForAdvisoryLock(t, f.db, f.user.ID, false, ctx)

		var banCount int64
		ratingCount := starsOfUser(f)
		requireNoError(t, f.db.Model(&models.Ban{}).
			Where("user_id = ?", f.user.ID).Count(&banCount).Error)
		if ratingCount != 0 || banCount != 0 {
			t.Fatalf("uncommitted overlap: ratings = %d, bans = %d; want 0, 0",
				ratingCount, banCount)
		}

		requireNoError(t, gate.Rollback().Error)

		select {
		case err := <-saveResult:
			requireNoError(t, err)
		case <-ctx.Done():
			t.Fatalf("CreateReview timed out: %v", ctx.Err())
		}

		select {
		case err := <-banResult:
			requireNoError(t, err)
		case <-ctx.Done():
			t.Fatalf("Ban timed out: %v", ctx.Err())
		}

		assertBanned(t, f)
	})

	t.Run("BanFirst", func(t *testing.T) {
		f := setup(t)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		// Gate holds U's user row so Ban pauses at the FK check of the new ban
		// while holding U's advisory lock.
		gate := f.db.Begin()
		requireNoError(t, gate.Error)
		t.Cleanup(func() { _ = gate.Rollback().Error })
		requireNoError(t, gate.Exec(
			"SELECT id FROM users WHERE id = ? FOR UPDATE", f.user.ID,
		).Error)

		banResult := make(chan error, 1)
		go func() {
			_, err := testService(f.db.WithContext(ctx)).Ban(
				f.owner.ID, f.user.ID, "Concurrent first review",
			)
			banResult <- err
		}()
		waitForAdvisoryLock(t, f.db, f.user.ID, true, ctx)

		saveResult := make(chan error, 1)
		go func() {
			saveResult <- rate(testService(f.db.WithContext(ctx)), f.user.ID, f.neighborhood.ID, 1)
		}()
		waitForAdvisoryLock(t, f.db, f.user.ID, false, ctx)

		requireNoError(t, gate.Rollback().Error)

		select {
		case err := <-banResult:
			requireNoError(t, err)
		case <-ctx.Done():
			t.Fatalf("Ban timed out: %v", ctx.Err())
		}

		select {
		case err := <-saveResult:
			requireErrorIs(t, err, ErrNotAllowed)
		case <-ctx.Done():
			t.Fatalf("CreateReview timed out: %v", ctx.Err())
		}

		assertBanned(t, f)
	})

	t.Run("BanFirstDelete", func(t *testing.T) {
		f := setup(t)
		requireNoError(t, rate(f.s, f.user.ID, f.neighborhood.ID, 1))
		var review models.Content
		requireNoError(t, f.db.First(&review, "author_id = ?", f.user.ID).Error)
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()

		gate := f.db.Begin()
		requireNoError(t, gate.Error)
		t.Cleanup(func() { _ = gate.Rollback().Error })
		requireNoError(t, gate.Exec(
			"SELECT id FROM users WHERE id = ? FOR UPDATE", f.user.ID,
		).Error)

		banResult := make(chan error, 1)
		go func() {
			_, err := testService(f.db.WithContext(ctx)).Ban(
				f.owner.ID, f.user.ID, "Concurrent first review",
			)
			banResult <- err
		}()
		waitForAdvisoryLock(t, f.db, f.user.ID, true, ctx)

		deleteResult := make(chan error, 1)
		go func() {
			deleteResult <- testService(f.db.WithContext(ctx)).Delete(f.user.ID, review.ID)
		}()
		waitForAdvisoryLock(t, f.db, f.user.ID, false, ctx)

		requireNoError(t, gate.Rollback().Error)

		select {
		case err := <-banResult:
			requireNoError(t, err)
		case <-ctx.Done():
			t.Fatalf("Ban timed out: %v", ctx.Err())
		}

		select {
		case err := <-deleteResult:
			requireErrorIs(t, err, ErrNotAllowed)
		case <-ctx.Done():
			t.Fatalf("Delete timed out: %v", ctx.Err())
		}

		if count := starsOfUser(f); count != 2 {
			t.Fatalf("stars remaining = %d; want 2", count)
		}
		assertBanned(t, f)
	})
}

func TestSaveSetting_BanLengthLimit(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)

	requireNoError(t, s.SaveSetting(owner.ID, "ban_base_days", 6671))

	var baseDays models.ScoringSetting
	requireNoError(t, tx.First(&baseDays, "key = ?", "ban_base_days").Error)
	if baseDays.Value != 6671 {
		t.Fatalf("ban_base_days = %v; want 6671", baseDays.Value)
	}

	requireErrorIs(t, s.SaveSetting(owner.ID, "ban_base_days", 6672), ErrInvalid)
	requireNoError(t, tx.First(&baseDays, "key = ?", "ban_base_days").Error)
	if baseDays.Value != 6671 {
		t.Fatalf("ban_base_days = %v; want unchanged 6671", baseDays.Value)
	}

	requireErrorIs(t, s.SaveSetting(owner.ID, "max_timed_bans", 6), ErrInvalid)

	var maxTimed models.ScoringSetting
	err := tx.First(&maxTimed, "key = ?", "max_timed_bans").Error
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("max_timed_bans lookup = %v; want record not found", err)
	}

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("action = ?", "setting_updated").
		Find(&actions).Error)
	if len(actions) != 1 || !strings.Contains(actions[0].Reason, "ban_base_days") {
		t.Fatalf("setting actions = %+v; want 1 ban_base_days update", actions)
	}
}

func TestLiftBan_Expired(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	user := testutil.User(t, tx)
	now := s.Now()
	start := now.Add(-48 * time.Hour)
	end := now.Add(-24 * time.Hour)

	expired := models.Ban{
		UserID:     user.ID,
		IssuedByID: owner.ID,
		Reason:     "Expired violation",
		StartsAt:   start,
		EndsAt:     &end,
	}
	requireNoError(t, tx.Create(&expired).Error)

	requireErrorIs(t, s.LiftBan(owner.ID, expired.ID), ErrConflict)

	var stored models.Ban
	requireNoError(t, tx.First(&stored, expired.ID).Error)
	if stored.LiftedAt != nil {
		t.Fatalf("expired ban lifted_at = %v; want null", stored.LiftedAt)
	}

	var actionCount int64
	requireNoError(t, tx.Model(&models.ModerationAction{}).Count(&actionCount).Error)
	if actionCount != 0 {
		t.Fatalf("moderation actions = %d; want 0", actionCount)
	}

	ban, err := s.Ban(owner.ID, user.ID, "New violation")
	requireNoError(t, err)
	if ban.EndsAt == nil {
		t.Fatal("expected temporary ban")
	}
	if duration := ban.EndsAt.Sub(ban.StartsAt); duration != 48*time.Hour {
		t.Fatalf("new ban duration = %v; want 48h", duration)
	}
}

func TestLiftBan_AdminProtected(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	adminA := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermUsersBan,
		GrantedByID:   owner.ID,
	})
	adminB := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermUsersBan,
		GrantedByID:   owner.ID,
	})
	ordinary := testutil.User(t, tx)

	ban, err := s.Ban(owner.ID, adminA.ID, "Admin violation")
	requireNoError(t, err)

	requireErrorIs(t, s.LiftBan(adminB.ID, ban.ID), ErrNotAllowed)

	var stored models.Ban
	requireNoError(t, tx.First(&stored, ban.ID).Error)
	if stored.LiftedAt != nil {
		t.Fatalf("admin ban lifted_at = %v; want null after unauthorized lift", stored.LiftedAt)
	}

	requireNoError(t, s.LiftBan(owner.ID, ban.ID))
	requireNoError(t, tx.First(&stored, ban.ID).Error)
	if stored.LiftedAt == nil {
		t.Fatal("owner could not lift admin ban")
	}

	ordinaryBan, err := s.Ban(owner.ID, ordinary.ID, "User violation")
	requireNoError(t, err)
	requireNoError(t, s.LiftBan(adminB.ID, ordinaryBan.ID))

	var ordinaryStored models.Ban
	requireNoError(t, tx.First(&ordinaryStored, ordinaryBan.ID).Error)
	if ordinaryStored.LiftedAt == nil {
		t.Fatal("admin with users.ban could not lift ordinary user's ban")
	}
}

func TestStats_VisibleReviewsOnly(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	neighborhood := testutil.Neighborhood(t, tx, city)

	createReview := func(authorID uint, title string) models.Content {
		t.Helper()
		content := models.Content{
			Kind:           models.ContentKindReview,
			NeighborhoodID: neighborhood.ID,
			Title:          title,
			Body:           "Review body",
		}
		requireNoError(t, createReview(s, authorID, &content))
		return content
	}

	visibleAuthor := testutil.User(t, tx)
	removedAuthor := testutil.User(t, tx)
	deletedAuthor := testutil.User(t, tx)

	createReview(visibleAuthor.ID, "Visible review")
	removed := createReview(removedAuthor.ID, "Removed review")
	deleted := createReview(deletedAuthor.ID, "Deleted review")

	requireNoError(t, s.SetRemoved(owner.ID, removed.ID, true, "Spam"))
	requireNoError(t, s.Delete(deletedAuthor.ID, deleted.ID))

	statsCity, err := s.Stats(owner.ID, &city.ID)
	requireNoError(t, err)
	requireStats(t, statsCity, 3, 0, 1, 0, map[int]int64{})

	statsAll, err := s.Stats(owner.ID, nil)
	requireNoError(t, err)
	requireStats(t, statsAll, 4, 0, 1, 0, map[int]int64{})
}

func TestBan_Permission(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)
	ordinary := testutil.User(t, tx)
	target := testutil.User(t, tx)
	viewerAdmin := testutil.Admin(t, tx, testutil.AdminGrantSpec{
		PermissionKey: PermUsersView,
		GrantedByID:   owner.ID,
	})

	for _, actorID := range []uint{ordinary.ID, viewerAdmin.ID} {
		_, err := s.Ban(actorID, target.ID, "Not allowed")
		requireErrorIs(t, err, ErrNotAllowed)
	}

	var count int64
	requireNoError(t, tx.Model(&models.Ban{}).Count(&count).Error)
	if count != 0 {
		t.Fatalf("bans = %d; want 0 after unauthorized ban attempts", count)
	}

	ban, err := s.Ban(owner.ID, target.ID, "Owner ban")
	requireNoError(t, err)

	for _, actorID := range []uint{ordinary.ID, viewerAdmin.ID} {
		requireErrorIs(t, s.LiftBan(actorID, ban.ID), ErrNotAllowed)
	}

	var stored models.Ban
	requireNoError(t, tx.First(&stored, ban.ID).Error)
	if stored.LiftedAt != nil {
		t.Fatalf("ban lifted_at = %v; want null after unauthorized lift attempts", stored.LiftedAt)
	}
}

func TestSaveSetting_LogsValues(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	owner := testutil.Owner(t, tx)

	requireNoError(t, s.SaveSetting(owner.ID, "trust_max", 2.5))

	var actions []models.ModerationAction
	requireNoError(t, tx.
		Where("action = ?", "setting_updated").
		Find(&actions).Error)
	if len(actions) != 1 {
		t.Fatalf("setting actions = %d; want 1", len(actions))
	}
	if want := "Updated setting trust_max from 3 to 2.5"; actions[0].Reason != want {
		t.Fatalf("setting log reason = %q; want %q", actions[0].Reason, want)
	}
}

func TestReport_OwnAndDecided(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, neighborhood := contentPlace(t, tx, "open")
	reporter := testutil.User(t, tx)
	post := models.Content{Kind: models.ContentKindReview, NeighborhoodID: neighborhood.ID, Title: "post"}
	requireNoError(t, createReview(s, author.ID, &post))

	requireErrorIs(t, s.Report(author.ID, post.ID, "Spam", ""), ErrNotAllowed)
	requireNoError(t, s.Report(reporter.ID, post.ID, "Spam", ""))
	var report models.Report
	requireNoError(t, tx.Where("reporter_id = ?", reporter.ID).First(&report).Error)
	requireNoError(t, s.Resolve(owner.ID, report.ID, false))
	// A decision does not open the way for a second report.
	requireErrorIs(t, s.Report(reporter.ID, post.ID, "Spam", ""), ErrConflict)
}

func TestReportUser_Resolve(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	city := testutil.City(t, tx, "open")
	target, reporter := testutil.User(t, tx), testutil.User(t, tx)
	requireNoError(t, s.ReportUser(reporter.ID, target.ID, " Spam ", ""))

	var report models.Report
	requireNoError(t, tx.Where("target_user_id = ?", target.ID).First(&report).Error)
	if report.ContentID != nil || report.ReporterID != reporter.ID || report.Reason != "Spam" || report.Status != "open" {
		t.Fatalf("report = %+v", report)
	}

	cityOnly := testutil.Admin(t, tx, testutil.AdminGrantSpec{PermissionKey: PermReportsReview, GrantedByID: owner.ID, CityID: &city.ID})
	requireErrorIs(t, s.Resolve(cityOnly.ID, report.ID, false), ErrNotAllowed)
	everywhere := testutil.Admin(t, tx, testutil.AdminGrantSpec{PermissionKey: PermReportsReview, GrantedByID: owner.ID})
	requireErrorIs(t, s.Resolve(everywhere.ID, report.ID, true), ErrNotAllowed)
	requireNoError(t, s.Resolve(everywhere.ID, report.ID, false))

	var action models.ModerationAction
	requireNoError(t, tx.Where("actor_id = ?", everywhere.ID).First(&action).Error)
	if action.Action != "report_dismissed" || action.ContentID != nil || action.TargetUserID == nil || *action.TargetUserID != target.ID {
		t.Fatalf("action = %+v", action)
	}
}

func TestResolve_AnswersOtherReports(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, neighborhood := contentPlace(t, tx, "open")
	first, second := testutil.User(t, tx), testutil.User(t, tx)
	post := models.Content{Kind: models.ContentKindReview, NeighborhoodID: neighborhood.ID, Title: "post"}
	other := post
	requireNoError(t, createReview(s, author.ID, &post))
	requireNoError(t, createReview(s, author.ID, &other))
	requireNoError(t, s.Report(first.ID, post.ID, "Spam", ""))
	requireNoError(t, s.Report(second.ID, post.ID, "Rude", ""))
	requireNoError(t, s.Report(first.ID, other.ID, "Spam", ""))
	requireNoError(t, s.ReportUser(first.ID, author.ID, "Spam", ""))

	var reports []models.Report
	requireNoError(t, tx.Order("id").Find(&reports).Error)
	statuses := func() string {
		var list []string
		requireNoError(t, tx.Model(&models.Report{}).Order("id").Pluck("status", &list).Error)
		return strings.Join(list, " ")
	}
	requireNoError(t, s.Resolve(owner.ID, reports[0].ID, true))
	if got := statuses(); got != "upheld upheld open open" {
		t.Fatalf("statuses = %s", got)
	}
	// A new decision changes only its own report.
	requireNoError(t, s.Resolve(owner.ID, reports[1].ID, false))
	if got := statuses(); got != "upheld dismissed open open" {
		t.Fatalf("statuses = %s", got)
	}
}

func TestResolve_DeletedContentStaysDeleted(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	author, neighborhood := contentPlace(t, tx, "open")
	post := models.Content{Kind: models.ContentKindReview, NeighborhoodID: neighborhood.ID, Title: "post"}
	requireNoError(t, createReview(s, author.ID, &post))
	requireNoError(t, s.Report(testutil.User(t, tx).ID, post.ID, "Spam", ""))
	requireNoError(t, s.Delete(author.ID, post.ID))
	var report models.Report
	requireNoError(t, tx.First(&report).Error)
	for _, upheld := range []bool{true, false} {
		requireNoError(t, s.Resolve(owner.ID, report.ID, upheld))
		requireNoError(t, tx.First(&post, post.ID).Error)
		if post.Status != models.ContentStatusDeleted {
			t.Fatalf("content status = %q; want deleted", post.Status)
		}
	}
}

// Two admins uphold two reports about the same post at the same time. Both
// decisions touch both reports, so they must not wait for each other.
func TestResolve_ConcurrentSameTarget(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	owner := testutil.Owner(t, db)
	author, neighborhood := contentPlace(t, db, "open")
	post := models.Content{Kind: models.ContentKindReview, NeighborhoodID: neighborhood.ID, Title: "post"}
	requireNoError(t, createReview(s, author.ID, &post))
	for range 2 {
		requireNoError(t, s.Report(testutil.User(t, db).ID, post.ID, "Spam", ""))
	}
	var reports []models.Report
	requireNoError(t, db.Order("id").Find(&reports).Error)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	concurrent := testService(db.WithContext(ctx))
	start, results := make(chan struct{}), make(chan error, 2)
	for _, report := range reports {
		go func() {
			<-start
			results <- concurrent.Resolve(owner.ID, report.ID, true)
		}()
	}
	close(start)
	var succeeded, conflicts int
	for range reports {
		switch err := <-results; {
		case err == nil:
			succeeded++
		case errors.Is(err, ErrConflict):
			conflicts++
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	// The second one finds its report already answered.
	if succeeded != 1 || conflicts != 1 {
		t.Fatalf("succeeded = %d, conflicts = %d; want 1 each", succeeded, conflicts)
	}
}

func TestSetRemoved_NotifiesWriter(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	author := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	area := testutil.Neighborhood(t, db, city)

	post := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: area.ID,
		Title:          "Reported post",
		Body:           "Post body",
	}
	requireNoError(t, createReview(s, author.ID, &post))

	reason := "Violates content rules"
	requireNoError(t, s.SetRemoved(owner.ID, post.ID, true, reason))

	var notifications []models.Notification
	requireNoError(t, db.Where("user_id = ?", author.ID).Find(&notifications).Error)

	if len(notifications) != 1 {
		t.Fatalf("notifications = %d, want 1", len(notifications))
	}

	n := notifications[0]
	if n.Kind != "post_removed" ||
		n.Text != reason ||
		n.ActorID != nil ||
		n.ContentID == nil ||
		*n.ContentID != post.ID ||
		n.NeighborhoodID == nil ||
		*n.NeighborhoodID != area.ID {
		t.Fatalf("invalid notification: %+v", n)
	}

	requireErrorIs(t,
		s.SetRemoved(owner.ID, post.ID, true, "Duplicate removal"),
		ErrConflict,
	)

	requireNoError(t, s.SetRemoved(owner.ID, post.ID, false, "Restored"))

	var count int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", author.ID).
		Count(&count).Error)

	if count != 1 {
		t.Fatalf("notifications after restore = %d, want 1", count)
	}
}

func TestSetRemoved_NotificationFailureRollsBack(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	author := testutil.User(t, db)
	city := testutil.City(t, db, "open")
	area := testutil.Neighborhood(t, db, city)

	post := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: area.ID,
		Title:          "Test post",
		Body:           "Test body",
	}
	requireNoError(t, createReview(s, author.ID, &post))

	requireNoError(t, db.Exec(`
		CREATE FUNCTION reject_removed_notification() RETURNS trigger AS $$
		BEGIN
			IF NEW.kind = 'post_removed' THEN
				RAISE EXCEPTION 'notification insert rejected';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`).Error)

	requireNoError(t, db.Exec(`
		CREATE TRIGGER reject_removed_notification
		BEFORE INSERT ON notifications
		FOR EACH ROW
		EXECUTE FUNCTION reject_removed_notification()
	`).Error)

	err := s.SetRemoved(owner.ID, post.ID, true, "Test reason")
	if err == nil {
		t.Fatal("SetRemoved succeeded despite notification failure")
	}

	var updated models.Content
	requireNoError(t, db.First(&updated, post.ID).Error)

	if updated.Status != models.ContentStatusVisible {
		t.Fatalf("content status = %q, want visible", updated.Status)
	}

	var actions int64
	requireNoError(t, db.Model(&models.ModerationAction{}).
		Where("content_id = ? AND action = ?", post.ID, "content_removed").
		Count(&actions).Error)

	if actions != 0 {
		t.Fatalf("moderation actions = %d, want 0", actions)
	}
}

func TestResolve_NotifiesEveryReporter(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	author, area := contentPlace(t, db, "open")
	first := testutil.User(t, db)
	second := testutil.User(t, db)
	unrelated := testutil.User(t, db)

	post := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: area.ID,
		Title:          "Reported post",
		Body:           "Body",
	}
	otherPost := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: area.ID,
		Title:          "Other post",
		Body:           "Body",
	}

	requireNoError(t, createReview(s, author.ID, &post))
	requireNoError(t, createReview(s, author.ID, &otherPost))

	requireNoError(t, s.Report(first.ID, post.ID, "Spam", ""))
	requireNoError(t, s.Report(second.ID, post.ID, "Rude", ""))
	requireNoError(t, s.Report(unrelated.ID, otherPost.ID, "Spam", ""))

	var reports []models.Report
	requireNoError(t, db.Where("content_id = ?", post.ID).
		Order("id").Find(&reports).Error)

	if len(reports) != 2 {
		t.Fatalf("reports = %d, want 2", len(reports))
	}

	requireNoError(t, s.Resolve(owner.ID, reports[0].ID, true))

	for _, user := range []models.User{first, second} {
		var notifications []models.Notification
		requireNoError(t, db.Where("user_id = ?", user.ID).
			Find(&notifications).Error)

		if len(notifications) != 1 {
			t.Fatalf("user %d notifications = %d, want 1", user.ID, len(notifications))
		}

		n := notifications[0]
		if n.Kind != "report_upheld" ||
			n.UserID != user.ID ||
			n.ActorID != nil ||
			n.ContentID != nil ||
			n.Text != post.Title ||
			n.NeighborhoodID == nil ||
			*n.NeighborhoodID != area.ID ||
			n.IsRead {
			t.Fatalf("user %d notification = %+v", user.ID, n)
		}
	}

	var unrelatedCount int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", unrelated.ID).
		Count(&unrelatedCount).Error)

	if unrelatedCount != 0 {
		t.Fatalf("unrelated notifications = %d, want 0", unrelatedCount)
	}

	requireNoError(t, s.Resolve(owner.ID, reports[0].ID, false))

	var firstNotifications []models.Notification
	requireNoError(t, db.Where("user_id = ?", first.ID).
		Order("id").Find(&firstNotifications).Error)

	if len(firstNotifications) != 2 {
		t.Fatalf("first reporter notifications = %+v", firstNotifications)
	}

	dismissed := firstNotifications[1]
	if dismissed.Kind != "report_dismissed" ||
		dismissed.ActorID != nil ||
		dismissed.ContentID != nil ||
		dismissed.Text != post.Title ||
		dismissed.NeighborhoodID == nil ||
		*dismissed.NeighborhoodID != area.ID {
		t.Fatalf("dismissed notification = %+v", dismissed)
	}

	var secondCount int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", second.ID).
		Count(&secondCount).Error)

	if secondCount != 1 {
		t.Fatalf("second reporter notifications = %d, want 1", secondCount)
	}

	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ?", unrelated.ID).
		Count(&unrelatedCount).Error)

	if unrelatedCount != 0 {
		t.Fatalf("unrelated notifications after dismissal = %d, want 0", unrelatedCount)
	}
}

func TestResolve_NotificationFailureRollsBack(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	author, area := contentPlace(t, db, "open")
	reporter := testutil.User(t, db)

	post := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: area.ID,
		Title:          "Reported post",
		Body:           "Body",
	}

	requireNoError(t, createReview(s, author.ID, &post))
	requireNoError(t, s.Report(reporter.ID, post.ID, "Spam", ""))

	var report models.Report
	requireNoError(t, db.Where("content_id = ?", post.ID).First(&report).Error)

	requireNoError(t, db.Exec(`
		CREATE FUNCTION reject_report_notification() RETURNS trigger AS $$
		BEGIN
			IF NEW.kind IN ('report_upheld', 'report_dismissed') THEN
				RAISE EXCEPTION 'notification insert rejected';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql
	`).Error)

	requireNoError(t, db.Exec(`
		CREATE TRIGGER reject_report_notification
		BEFORE INSERT ON notifications
		FOR EACH ROW
		EXECUTE FUNCTION reject_report_notification()
	`).Error)

	err := s.Resolve(owner.ID, report.ID, true)
	if err == nil {
		t.Fatal("Resolve succeeded despite notification failure")
	}

	var updatedReport models.Report
	requireNoError(t, db.First(&updatedReport, report.ID).Error)

	if updatedReport.Status != "open" {
		t.Fatalf("report status = %q, want open", updatedReport.Status)
	}

	var updatedPost models.Content
	requireNoError(t, db.First(&updatedPost, post.ID).Error)

	if updatedPost.Status != models.ContentStatusVisible {
		t.Fatalf("post status = %q, want visible", updatedPost.Status)
	}

	var actions int64
	requireNoError(t, db.Model(&models.ModerationAction{}).
		Where("action = ? AND content_id = ?", "report_upheld", post.ID).
		Count(&actions).Error)

	if actions != 0 {
		t.Fatalf("moderation actions = %d, want 0", actions)
	}
}

func TestResolve_DoesNotNotifyPreviouslyClosedReports(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	author, area := contentPlace(t, db, "open")
	first := testutil.User(t, db)
	second := testutil.User(t, db)

	post := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: area.ID,
		Title:          "Reported post",
		Body:           "Body",
	}
	requireNoError(t, createReview(s, author.ID, &post))

	requireNoError(t, s.Report(first.ID, post.ID, "Spam", ""))
	requireNoError(t, s.Report(second.ID, post.ID, "Rude", ""))

	var reports []models.Report
	requireNoError(t, db.Where("content_id = ?", post.ID).
		Order("id").Find(&reports).Error)

	if len(reports) != 2 {
		t.Fatalf("reports = %d, want 2", len(reports))
	}

	requireNoError(t, s.Resolve(owner.ID, reports[0].ID, false))
	requireNoError(t, s.Resolve(owner.ID, reports[1].ID, true))

	var firstNotifications []models.Notification
	requireNoError(t, db.Where("user_id = ?", first.ID).
		Find(&firstNotifications).Error)

	if len(firstNotifications) != 1 || firstNotifications[0].Kind != "report_dismissed" {
		t.Fatalf("first reporter notifications = %+v", firstNotifications)
	}

	var secondNotifications []models.Notification
	requireNoError(t, db.Where("user_id = ?", second.ID).
		Find(&secondNotifications).Error)

	if len(secondNotifications) != 1 || secondNotifications[0].Kind != "report_upheld" {
		t.Fatalf("second reporter notifications = %+v", secondNotifications)
	}
}

func TestResolve_NotifiesWriterOnRemoval(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	author, area := contentPlace(t, db, "open")
	reporter := testutil.User(t, db)

	post := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: area.ID,
		Title:          "Reported post",
		Body:           "Body",
	}
	requireNoError(t, createReview(s, author.ID, &post))
	requireNoError(t, s.Report(reporter.ID, post.ID, "Spam", ""))

	var report models.Report
	requireNoError(t, db.Where("content_id = ?", post.ID).First(&report).Error)

	requireNoError(t, s.Resolve(owner.ID, report.ID, true))

	var notifications []models.Notification
	requireNoError(t, db.Where("user_id = ?", author.ID).
		Find(&notifications).Error)

	if len(notifications) != 1 {
		t.Fatalf("writer notifications = %d, want 1", len(notifications))
	}

	n := notifications[0]
	if n.Kind != "post_removed" ||
		n.Text != report.Reason ||
		n.ActorID != nil ||
		n.ContentID == nil ||
		*n.ContentID != post.ID ||
		n.NeighborhoodID == nil ||
		*n.NeighborhoodID != area.ID {
		t.Fatalf("invalid removal notification: %+v", n)
	}

	requireNoError(t, s.Resolve(owner.ID, report.ID, false))
	requireNoError(t, s.Resolve(owner.ID, report.ID, true))

	var count int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ? AND kind = ?", author.ID, "post_removed").
		Count(&count).Error)

	if count != 2 {
		t.Fatalf("removal notifications = %d, want 2", count)
	}
}

func TestResolve_NoRemovalNotificationForHiddenPost(t *testing.T) {
	for _, status := range []string{
		models.ContentStatusRemoved,
		models.ContentStatusDeleted,
	} {
		t.Run(status, func(t *testing.T) {
			db := testDB(t)
			s := testService(db)

			owner := testutil.Owner(t, db)
			author, area := contentPlace(t, db, "open")
			reporter := testutil.User(t, db)

			post := models.Content{
				Kind:           models.ContentKindReview,
				NeighborhoodID: area.ID,
				Title:          "Reported post",
				Body:           "Body",
			}
			requireNoError(t, createReview(s, author.ID, &post))
			requireNoError(t, s.Report(reporter.ID, post.ID, "Spam", ""))

			if status == models.ContentStatusRemoved {
				requireNoError(t, s.SetRemoved(owner.ID, post.ID, true, "Initial removal"))
			} else {
				requireNoError(t, s.Delete(author.ID, post.ID))
			}

			var before int64
			requireNoError(t, db.Model(&models.Notification{}).
				Where("user_id = ? AND kind = ?", author.ID, "post_removed").
				Count(&before).Error)

			var report models.Report
			requireNoError(t, db.Where("content_id = ?", post.ID).First(&report).Error)

			requireNoError(t, s.Resolve(owner.ID, report.ID, true))

			var after int64
			requireNoError(t, db.Model(&models.Notification{}).
				Where("user_id = ? AND kind = ?", author.ID, "post_removed").
				Count(&after).Error)

			if after != before {
				t.Fatalf("removal notifications: before=%d, after=%d", before, after)
			}
		})
	}
}

func TestResolve_NotifiesWriterOfEveryKind(t *testing.T) {
	// T137 lists six kinds: post, review, tip, note, photo and comment. #289
	// merged post, tip, note, photo and the old review into one kind, review, so
	// reviews (with text, with stars or with stars only) and comments (direct and
	// nested) are the kinds that exist now. None of them is excluded.
	cases := []struct {
		name     string
		wantKind string
		build    func(t *testing.T, s *Service, author models.User, area models.Neighborhood) *models.Content
	}{
		{
			name:     "review",
			wantKind: models.ContentKindReview,
			build: func(t *testing.T, s *Service, author models.User, area models.Neighborhood) *models.Content {
				review, err := s.CreateReview(author.ID, area.ID, ReviewDraft{Body: "Review with text"})
				requireNoError(t, err)
				return review
			},
		},
		{
			name:     "review with stars",
			wantKind: models.ContentKindReview,
			build: func(t *testing.T, s *Service, author models.User, area models.Neighborhood) *models.Content {
				ids := testAspects(t, s.DB)
				review, err := s.CreateReview(author.ID, area.ID, ReviewDraft{
					Body:    "Review with stars and text",
					Aspects: stars(ids, 4, 3),
				})
				requireNoError(t, err)
				return review
			},
		},
		{
			name:     "review with stars only",
			wantKind: models.ContentKindReview,
			build: func(t *testing.T, s *Service, author models.User, area models.Neighborhood) *models.Content {
				ids := testAspects(t, s.DB)
				review, err := s.CreateReview(author.ID, area.ID, ReviewDraft{Aspects: stars(ids, 5, 2)})
				requireNoError(t, err)
				return review
			},
		},
		{
			name:     "comment",
			wantKind: models.ContentKindComment,
			build: func(t *testing.T, s *Service, author models.User, area models.Neighborhood) *models.Content {
				rootAuthor := testutil.User(t, s.DB)
				root, err := s.CreateReview(rootAuthor.ID, area.ID, ReviewDraft{Body: "Root review"})
				requireNoError(t, err)
				comment, err := s.Reply(author.ID, root.ID, "Comment under a review")
				requireNoError(t, err)
				return comment
			},
		},
		{
			name:     "nested comment",
			wantKind: models.ContentKindComment,
			build: func(t *testing.T, s *Service, author models.User, area models.Neighborhood) *models.Content {
				rootAuthor := testutil.User(t, s.DB)
				root, err := s.CreateReview(rootAuthor.ID, area.ID, ReviewDraft{Body: "Root review"})
				requireNoError(t, err)
				parentAuthor := testutil.User(t, s.DB)
				parent, err := s.Reply(parentAuthor.ID, root.ID, "Parent comment")
				requireNoError(t, err)
				comment, err := s.Reply(author.ID, parent.ID, "Nested reply")
				requireNoError(t, err)
				return comment
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := testDB(t)
			s := testService(db)

			owner := testutil.Owner(t, db)
			city := testutil.City(t, db, "open")
			area := testutil.Neighborhood(t, db, city)
			author := testutil.User(t, db)
			reporter := testutil.User(t, db)

			item := tc.build(t, s, author, area)
			if item.Kind != tc.wantKind || item.AuthorID != author.ID {
				t.Fatalf("content kind = %q, author = %d; want %q, %d",
					item.Kind, item.AuthorID, tc.wantKind, author.ID)
			}

			reason := "Against community rules"
			requireNoError(t, s.Report(reporter.ID, item.ID, reason, "Details from "+reporter.DisplayName))

			var report models.Report
			requireNoError(t, db.Where("content_id = ?", item.ID).First(&report).Error)

			requireNoError(t, s.Resolve(owner.ID, report.ID, true))

			var stored models.Content
			requireNoError(t, db.First(&stored, item.ID).Error)
			if stored.Status != models.ContentStatusRemoved {
				t.Fatalf("content status = %q; want removed", stored.Status)
			}

			var notifications []models.Notification
			requireNoError(t, db.Where("user_id = ?", author.ID).Find(&notifications).Error)
			if len(notifications) != 1 {
				t.Fatalf("writer notifications = %d; want 1", len(notifications))
			}

			n := notifications[0]
			if n.Kind != "post_removed" ||
				n.Text != reason ||
				n.ActorID != nil ||
				n.IsRead ||
				n.ContentID == nil || *n.ContentID != item.ID ||
				n.NeighborhoodID == nil || *n.NeighborhoodID != area.ID {
				t.Fatalf("invalid removal notification: %+v", n)
			}

			// What the writer sees under notifications: the reason, the item and
			// its place, never who reported or who decided.
			items, total, err := s.Notifications(author.ID, 10, 0)
			requireNoError(t, err)
			if total != 1 || len(items) != 1 {
				t.Fatalf("writer notification page = %d items, total %d; want 1 and 1", len(items), total)
			}
			got := items[0]
			if got.Kind != "post_removed" || got.Text != reason || got.Actor != nil ||
				got.ContentID == nil || *got.ContentID != item.ID ||
				got.Place == nil || got.Place.CitySlug != city.Slug || got.Place.NeighborhoodSlug != area.Slug ||
				got.Post == nil || got.Post.Kind != tc.wantKind {
				t.Fatalf("writer notification item = %+v", got)
			}

			// Showing it again (dismissing the upheld report) sends nothing new.
			requireNoError(t, s.Resolve(owner.ID, report.ID, false))
			requireNoError(t, db.First(&stored, item.ID).Error)
			if stored.Status != models.ContentStatusVisible {
				t.Fatalf("restored content status = %q; want visible", stored.Status)
			}

			// Dismissing another report sends nothing to the writer either.
			secondReporter := testutil.User(t, db)
			requireNoError(t, s.Report(secondReporter.ID, item.ID, "Another reason", ""))
			var secondReport models.Report
			requireNoError(t, db.Where("content_id = ? AND status = ?", item.ID, "open").First(&secondReport).Error)
			requireNoError(t, s.Resolve(owner.ID, secondReport.ID, false))

			var count int64
			requireNoError(t, db.Model(&models.Notification{}).
				Where("user_id = ?", author.ID).Count(&count).Error)
			if count != 1 {
				t.Fatalf("writer notifications after restore and dismiss = %d; want 1", count)
			}
		})
	}
}

func TestResolve_AlreadyRemovedNotifiesNobody(t *testing.T) {
	for _, kind := range []string{models.ContentKindReview, models.ContentKindComment} {
		t.Run(kind, func(t *testing.T) {
			for _, tc := range []struct {
				status string
				// wantBefore is how many post_removed notifications the writer
				// already has before Resolve: SetRemoved sends one, Delete none.
				wantBefore int
			}{
				{status: models.ContentStatusRemoved, wantBefore: 1},
				{status: models.ContentStatusDeleted, wantBefore: 0},
			} {
				t.Run(tc.status, func(t *testing.T) {
					db := testDB(t)
					s := testService(db)

					owner := testutil.Owner(t, db)
					city := testutil.City(t, db, "open")
					area := testutil.Neighborhood(t, db, city)
					author := testutil.User(t, db)
					reporter := testutil.User(t, db)

					var item *models.Content
					if kind == models.ContentKindComment {
						rootAuthor := testutil.User(t, db)
						root, err := s.CreateReview(rootAuthor.ID, area.ID, ReviewDraft{Body: "Root review"})
						requireNoError(t, err)
						comment, err := s.Reply(author.ID, root.ID, "Comment already hidden")
						requireNoError(t, err)
						item = comment
					} else {
						review, err := s.CreateReview(author.ID, area.ID, ReviewDraft{Body: "Review already hidden"})
						requireNoError(t, err)
						item = review
					}

					// Two open reports, so one can be dismissed and the other upheld.
					requireNoError(t, s.Report(reporter.ID, item.ID, "Reported reason", ""))
					otherReporter := testutil.User(t, db)
					requireNoError(t, s.Report(otherReporter.ID, item.ID, "Other report reason", ""))

					var reports []models.Report
					requireNoError(t, db.Where("content_id = ?", item.ID).Order("id").Find(&reports).Error)
					if len(reports) != 2 {
						t.Fatalf("reports = %d; want 2", len(reports))
					}

					adminReason := "Removed directly by admin"
					if tc.status == models.ContentStatusRemoved {
						requireNoError(t, s.SetRemoved(owner.ID, item.ID, true, adminReason))
					} else {
						requireNoError(t, s.Delete(author.ID, item.ID))
					}

					// Dismissing an open report leaves the other one open and sends nothing.
					requireNoError(t, s.Resolve(owner.ID, reports[1].ID, false))
					// Upholding that one removes nothing new, so it sends nothing new either.
					requireNoError(t, s.Resolve(owner.ID, reports[0].ID, true))

					var stored models.Content
					requireNoError(t, db.First(&stored, item.ID).Error)
					if stored.Status != tc.status {
						t.Fatalf("content status = %q; want %q", stored.Status, tc.status)
					}

					var notifications []models.Notification
					requireNoError(t, db.Where("user_id = ?", author.ID).Order("id").Find(&notifications).Error)
					if len(notifications) != tc.wantBefore {
						t.Fatalf("writer notifications = %d; want %d", len(notifications), tc.wantBefore)
					}
					for _, n := range notifications {
						if n.Kind != "post_removed" || n.Text != adminReason {
							t.Fatalf("unexpected writer notification: %+v", n)
						}
					}

					items, total, err := s.Notifications(author.ID, 10, 0)
					requireNoError(t, err)
					if total != tc.wantBefore || len(items) != tc.wantBefore {
						t.Fatalf("writer notification page = %d items, total %d; want %d",
							len(items), total, tc.wantBefore)
					}
					for _, got := range items {
						if got.Text == reports[0].Reason || got.Text == reports[1].Reason {
							t.Fatalf("report reason sent for already hidden content: %+v", got)
						}
					}
				})
			}
		})
	}
}

func TestResolve_PersonReport(t *testing.T) {
	for _, tc := range []struct {
		name   string
		upheld bool
		kind   string
	}{
		{"dismissed", false, "report_dismissed"},
		{"upheld", true, "report_upheld"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := testDB(t)
			s := testService(db)

			owner := testutil.Owner(t, db)
			target := testutil.User(t, db)
			reporter := testutil.User(t, db)

			requireNoError(t, s.ReportUser(reporter.ID, target.ID, "Spam", ""))

			var report models.Report
			requireNoError(t, db.Where("target_user_id = ?", target.ID).
				First(&report).Error)

			requireNoError(t, s.Resolve(owner.ID, report.ID, tc.upheld))

			var notifications []models.Notification
			requireNoError(t, db.Where("user_id = ?", reporter.ID).
				Find(&notifications).Error)

			if len(notifications) != 1 {
				t.Fatalf("notifications = %d, want 1", len(notifications))
			}

			n := notifications[0]
			if n.Kind != tc.kind ||
				n.UserID != reporter.ID ||
				n.ActorID != nil ||
				n.ContentID != nil ||
				n.NeighborhoodID != nil ||
				n.Text != target.DisplayName ||
				n.IsRead {
				t.Fatalf("invalid notification: %+v", n)
			}

			var targetCount int64
			requireNoError(t, db.Model(&models.Notification{}).
				Where("user_id = ?", target.ID).
				Count(&targetCount).Error)

			if targetCount != 0 {
				t.Fatalf("target notifications = %d, want 0", targetCount)
			}
		})
	}
}

func TestResolve_ChangedDecision(t *testing.T) {
	db := testDB(t)
	s := testService(db)

	owner := testutil.Owner(t, db)
	author, area := contentPlace(t, db, "open")
	first := testutil.User(t, db)
	second := testutil.User(t, db)

	post := models.Content{
		Kind:           models.ContentKindReview,
		NeighborhoodID: area.ID,
		Title:          "Reported post",
		Body:           "Body",
	}
	requireNoError(t, createReview(s, author.ID, &post))

	requireNoError(t, s.Report(first.ID, post.ID, "Spam", ""))
	requireNoError(t, s.Report(second.ID, post.ID, "Rude", ""))

	var reports []models.Report
	requireNoError(t, db.Where("content_id = ?", post.ID).
		Order("id").Find(&reports).Error)

	if len(reports) != 2 {
		t.Fatalf("reports = %d, want 2", len(reports))
	}

	requireNoError(t, s.Resolve(owner.ID, reports[0].ID, false))
	requireNoError(t, s.Resolve(owner.ID, reports[0].ID, true))

	var firstReport, secondReport models.Report
	requireNoError(t, db.First(&firstReport, reports[0].ID).Error)
	requireNoError(t, db.First(&secondReport, reports[1].ID).Error)

	if firstReport.Status != "upheld" {
		t.Fatalf("first report status = %q, want upheld", firstReport.Status)
	}

	if secondReport.Status != "open" {
		t.Fatalf("second report status = %q, want open", secondReport.Status)
	}

	var firstCount, secondCount int64
	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ? AND kind IN ?", first.ID, []string{"report_upheld", "report_dismissed"}).
		Count(&firstCount).Error)

	requireNoError(t, db.Model(&models.Notification{}).
		Where("user_id = ? AND kind IN ?", second.ID, []string{"report_upheld", "report_dismissed"}).
		Count(&secondCount).Error)

	if firstCount != 2 {
		t.Fatalf("first reporter notifications = %d, want 2", firstCount)
	}

	if secondCount != 0 {
		t.Fatalf("second reporter notifications = %d, want 0", secondCount)
	}
}
