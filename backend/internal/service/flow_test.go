package service

import (
	"math"
	"slices"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
)

// flowScore is the expected stored score. When visible is false, every score
// must be null.
type flowScore struct {
	overall, day, night, theftSafety, solo float64
	visible                                bool
	confidence                             float64
	count                                  int
}

func requireFlowScore(t *testing.T, s *Service, neighborhoodID uint, want flowScore) {
	t.Helper()
	detail, err := s.NeighborhoodDetail(neighborhoodID)
	requireNoError(t, err)
	score := detail.Score
	if score == nil {
		t.Fatal("neighborhood has no stored score")
	}
	if score.RatingCount != want.count {
		t.Fatalf("rating count = %d; want %d", score.RatingCount, want.count)
	}
	requireFloatClose(t, score.Confidence, want.confidence)

	for _, value := range []struct {
		name string
		got  *float64
		want float64
	}{
		{"overall", score.Overall, want.overall},
		{"day", score.Day, want.day},
		{"night", score.Night, want.night},
		{"theft safety", score.TheftSafety, want.theftSafety},
		{"solo comfort", score.SoloComfort, want.solo},
	} {
		if (value.got != nil) != want.visible {
			t.Fatalf("%s present = %t; want %t", value.name, value.got != nil, want.visible)
		}
		if value.got != nil {
			requireFloatClose(t, *value.got, value.want)
		}
	}
}

func requireFlowSummary(
	t *testing.T,
	s *Service,
	neighborhoodID uint,
	values map[string]string,
	supporters int,
	weight float64,
	confirmed bool,
) {
	t.Helper()
	detail, err := s.NeighborhoodDetail(neighborhoodID)
	requireNoError(t, err)
	if len(detail.Safety) != 1 {
		t.Fatalf("summary lines = %d; want 1", len(detail.Safety))
	}
	line := summaryLineByValues(t, detail.Safety, values)
	if line.Supporters != supporters || line.Opposers != 0 || line.Confirmed != confirmed {
		t.Fatalf("summary = %+v; want %d supporters, 0 opposers, confirmed %t", line, supporters, confirmed)
	}
	requireFloatClose(t, line.Weight, weight)
}

// TestFlow_EndToEnd follows one neighborhood from a fresh seed to a ban. New
// accounts have trust 1, so the expected values follow directly from RULES.md.
// The note and its votes give Alice a little more.
func TestFlow_EndToEnd(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	owner, err := s.Seed("owner@example.test", "OwnerSeedPassword123!")
	requireNoError(t, err)
	areas, err := s.MapAreas("")
	requireNoError(t, err)
	first := slices.IndexFunc(areas, func(area MapArea) bool { return area.Neighborhood.Status == statusOpen })
	if first < 0 {
		t.Fatal("seed created no open neighborhood")
	}
	place := areas[first].Neighborhood

	// 1. Register three users.
	register := func(email, name string) models.User {
		t.Helper()
		user, err := s.Register(email, "FlowUserPassword123!", name)
		requireNoError(t, err)
		return user
	}
	alice := register("alice@example.test", "Alice")
	bob := register("bob@example.test", "Bob")
	carol := register("carol@example.test", "Carol")

	// 2. Create ratings. The scores stay null until the third one.
	rate := func(user models.User, overall, day, night, theftRisk, solo int) {
		t.Helper()
		requireNoError(t, s.SaveRating(models.Rating{
			UserID: user.ID, NeighborhoodID: place.ID,
			Overall: overall, DaySafety: day, NightSafety: night,
			TheftRisk: theftRisk, SoloComfort: solo, Familiarity: 2,
		}))
	}
	rate(alice, 5, 5, 4, 1, 2)
	requireFlowScore(t, s, place.ID, flowScore{count: 1, confidence: 1.0 / 11})
	rate(bob, 4, 5, 3, 2, 3)
	requireFlowScore(t, s, place.ID, flowScore{count: 2, confidence: 2.0 / 12})
	rate(carol, 3, 5, 2, 3, 1)
	rated := flowScore{
		overall: 4, day: 5, night: 3, theftSafety: 4, solo: 2,
		visible: true, count: 3, confidence: 3.0 / 13,
	}
	requireFlowScore(t, s, place.ID, rated)

	// 3. Create a safety note with the seeded options.
	values := map[string]string{"what": "theft", "when": "night", "level": "medium"}
	dimensions, err := s.Dimensions()
	requireNoError(t, err)
	var optionIDs []uint
	for _, dimension := range dimensions {
		for _, option := range dimension.Options {
			if values[dimension.Key] == option.Key {
				optionIDs = append(optionIDs, option.ID)
			}
		}
	}
	note := mustCreateSafetyNote(t, s, alice.ID, place.ID, optionIDs, "Watch your bag near the stairs.")
	// Alice has one contribution, and a karma of one for each vote.
	aliceTrust := func(votes float64) float64 { return 1 + oneNoteTrust + math.Log10(1+votes)/3 }
	requireFlowSummary(t, s, place.ID, values, 1, aliceTrust(0), false)

	// 4. Confirm the note. It needs three supporters, the author included.
	requireNoError(t, s.Vote(bob.ID, note.ID, 1))
	requireFlowSummary(t, s, place.ID, values, 2, 1+aliceTrust(1), false)
	requireNoError(t, s.Vote(carol.ID, note.ID, 1))
	requireFlowSummary(t, s, place.ID, values, 3, 2+aliceTrust(2), true)
	requireFlowScore(t, s, place.ID, rated)

	// 5. Report content. A report alone changes no score and no support.
	review := models.Content{
		Kind: models.ContentKindReview, NeighborhoodID: place.ID,
		Title: "Avoid this place", Body: "Insults about the neighbours.",
	}
	requireNoError(t, s.CreateContent(alice.ID, &review))
	requireNoError(t, s.Report(carol.ID, review.ID, "Harassment", ""))
	reports, err := s.OpenReports(owner.ID, place.CityID)
	requireNoError(t, err)
	if len(reports) != 1 || *reports[0].ContentID != review.ID || reports[0].ReporterID != carol.ID {
		t.Fatalf("open reports = %+v; want the one from Carol", reports)
	}
	requireFlowScore(t, s, place.ID, rated)
	// The review is a second contribution of Alice.
	requireFlowSummary(t, s, place.ID, values, 3, 2+aliceTrust(2)+oneNoteTrust, true)

	// 6. Ban a user. Two ratings are too few for a score, and the note loses
	// the support of its author.
	_, err = s.Ban(owner.ID, alice.ID, "Harassment")
	requireNoError(t, err)
	requireFlowScore(t, s, place.ID, flowScore{count: 2, confidence: 2.0 / 12})
	requireFlowSummary(t, s, place.ID, values, 2, 2, false)
	requireErrorIs(t, s.Vote(alice.ID, note.ID, 1), ErrNotAllowed)
}
