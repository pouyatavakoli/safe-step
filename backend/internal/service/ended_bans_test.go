package service

import (
	"fmt"
	"testing"
	"time"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

// endedBanFixture is a neighborhood that four people rated, where the first one
// had a ban that ended an hour ago. Their rating is still left out of the score.
func endedBanFixture(t *testing.T, tx *gorm.DB, s *Service) (models.User, models.Neighborhood, models.Ban) {
	t.Helper()

	neighborhood := testutil.Neighborhood(t, tx, testutil.City(t, tx, "open"))
	users := make([]models.User, 4)
	for i := range users {
		users[i] = testutil.User(t, tx)
		requireNoError(t, s.SaveRating(models.Rating{
			UserID: users[i].ID, NeighborhoodID: neighborhood.ID,
			Overall: 4, DaySafety: 4, NightSafety: 4, TheftRisk: 2, SoloComfort: 4, Familiarity: 2,
		}))
	}

	end := s.Now().Add(-time.Hour)
	ban := testutil.Ban(t, tx, users[0], &end)
	during := New(tx)
	during.Now = func() time.Time { return end.Add(-time.Hour) }
	requireNoError(t, during.RecalculateScore(neighborhood.ID))
	requireRatingCount(t, tx, neighborhood.ID, 3)
	return users[0], neighborhood, ban
}

func requireRatingCount(t *testing.T, tx *gorm.DB, neighborhoodID uint, want int) {
	t.Helper()
	var score models.NeighborhoodScore
	requireNoError(t, tx.First(&score, "neighborhood_id = ?", neighborhoodID).Error)
	if score.RatingCount != want {
		t.Fatalf("rating count = %d; want %d", score.RatingCount, want)
	}
}

func scoresRefreshedAt(t *testing.T, tx *gorm.DB, banID uint) *time.Time {
	t.Helper()
	var ban models.Ban
	requireNoError(t, tx.First(&ban, banID).Error)
	return ban.ScoresRefreshedAt
}

func TestRefreshEndedBans_CountsRatingsAgain(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, neighborhood, ban := endedBanFixture(t, tx, s)

	requireNoError(t, s.RefreshEndedBans())

	requireRatingCount(t, tx, neighborhood.ID, 4)
	if at := scoresRefreshedAt(t, tx, ban.ID); at == nil || !at.Equal(s.Now()) {
		t.Fatalf("scores_refreshed_at = %v; want %v", at, s.Now())
	}
}

func TestRefreshEndedBans_OnlyOnce(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, neighborhood, ban := endedBanFixture(t, tx, s)
	requireNoError(t, s.RefreshEndedBans())

	later := New(tx)
	later.Now = func() time.Time { return s.Now().Add(time.Hour) }
	requireNoError(t, later.RefreshEndedBans())

	var score models.NeighborhoodScore
	requireNoError(t, tx.First(&score, "neighborhood_id = ?", neighborhood.ID).Error)
	if !score.ComputedAt.Equal(s.Now()) {
		t.Fatalf("computed_at = %v; want the time of the first call, %v", score.ComputedAt, s.Now())
	}
	if at := scoresRefreshedAt(t, tx, ban.ID); at == nil || !at.Equal(s.Now()) {
		t.Fatalf("scores_refreshed_at = %v; want %v", at, s.Now())
	}
}

func TestRefreshEndedBans_LeavesActiveAndLifted(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner := testutil.Owner(t, tx)
	past, future := s.Now().Add(-time.Hour), s.Now().Add(time.Hour)

	bans := map[string]models.Ban{
		"timed":     testutil.Ban(t, tx, testutil.User(t, tx), &future),
		"permanent": testutil.Ban(t, tx, testutil.User(t, tx), nil),
		"lifted":    testutil.BanWithIssuer(t, tx, testutil.User(t, tx), owner, &past, &past),
	}
	requireNoError(t, s.RefreshEndedBans())

	for name, ban := range bans {
		if at := scoresRefreshedAt(t, tx, ban.ID); at != nil {
			t.Fatalf("%s ban: scores_refreshed_at = %v; want null", name, at)
		}
	}
}

func TestRefreshEndedBans_SecondBanStillActive(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	user, neighborhood, ban := endedBanFixture(t, tx, s)
	end := s.Now().Add(time.Hour)
	second := testutil.Ban(t, tx, user, &end)

	requireNoError(t, s.RefreshEndedBans())
	requireRatingCount(t, tx, neighborhood.ID, 3)
	if scoresRefreshedAt(t, tx, ban.ID) == nil {
		t.Fatal("the ended ban still waits")
	}

	later := New(tx)
	later.Now = func() time.Time { return end }
	requireNoError(t, later.RefreshEndedBans())
	requireRatingCount(t, tx, neighborhood.ID, 4)
	if scoresRefreshedAt(t, tx, second.ID) == nil {
		t.Fatal("the second ban still waits")
	}
}

func TestRefreshEndedBans_ContinuesAfterFailure(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	_, failing, failingBan := endedBanFixture(t, tx, s)
	_, working, workingBan := endedBanFixture(t, tx, s)

	requireNoError(t, tx.Exec(fmt.Sprintf(`
		CREATE FUNCTION reject_score() RETURNS trigger AS $$
		BEGIN
			IF NEW.neighborhood_id = %d THEN
				RAISE EXCEPTION 'forced score failure';
			END IF;
			RETURN NEW;
		END;
		$$ LANGUAGE plpgsql`, failing.ID)).Error)
	requireNoError(t, tx.Exec(`CREATE TRIGGER reject_score_trigger
		BEFORE INSERT OR UPDATE ON neighborhood_scores
		FOR EACH ROW EXECUTE FUNCTION reject_score()`).Error)

	if err := s.RefreshEndedBans(); err == nil {
		t.Fatal("the failure was not reported")
	}
	requireRatingCount(t, tx, failing.ID, 3)
	requireRatingCount(t, tx, working.ID, 4)
	if at := scoresRefreshedAt(t, tx, failingBan.ID); at != nil {
		t.Fatalf("failed ban: scores_refreshed_at = %v; want null", at)
	}
	if scoresRefreshedAt(t, tx, workingBan.ID) == nil {
		t.Fatal("the working ban still waits")
	}

	requireNoError(t, tx.Exec("DROP TRIGGER reject_score_trigger ON neighborhood_scores").Error)
	requireNoError(t, s.RefreshEndedBans())
	requireRatingCount(t, tx, failing.ID, 4)
}

// Two servers on one database must neither block each other for ever nor fail.
func TestRefreshEndedBans_TwoServers(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)
	_, neighborhood, _ := endedBanFixture(t, db, s)

	results := make(chan error, 2)
	for range 2 {
		go func() { results <- testService(db).RefreshEndedBans() }()
	}
	for range 2 {
		select {
		case err := <-results:
			requireNoError(t, err)
		case <-time.After(10 * time.Second):
			t.Fatal("RefreshEndedBans did not finish")
		}
	}
	requireRatingCount(t, db, neighborhood.ID, 4)
}
