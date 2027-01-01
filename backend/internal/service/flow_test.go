package service

import (
	"math"
	"slices"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
)

// flowAspect is what the page of a neighborhood shows for one aspect.
type flowAspect struct {
	key    string
	score  float64
	count  int
	enough bool
}

func requireFlowScore(t *testing.T, s *Service, neighborhoodID uint, overall float64, count int, enough bool, aspects ...flowAspect) {
	t.Helper()
	detail, err := s.NeighborhoodDetail(neighborhoodID)
	requireNoError(t, err)
	score := detail.Score
	if score == nil || score.Overall == nil {
		t.Fatalf("score = %+v; want an overall score", score)
	}
	if score.ReviewCount != count || score.Enough != enough || len(score.Aspects) != len(aspects) {
		t.Fatalf("score = %+v; want %d reviews, enough %t and %d aspects", score, count, enough, len(aspects))
	}
	requireFloatClose(t, *score.Overall, overall)
	for i, want := range aspects {
		got := score.Aspects[i]
		if got.Key != want.key || got.ReviewCount != want.count || got.Enough != want.enough {
			t.Fatalf("aspect = %+v; want %+v", got, want)
		}
		requireFloatClose(t, got.Score, want.score)
	}
}

// TestFlow_EndToEnd follows one neighborhood from a fresh seed to a ban. The
// expected values follow directly from RULES.md.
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
	aspects, err := s.Aspects()
	requireNoError(t, err)
	byKey := map[string]uint{}
	for _, aspect := range aspects {
		byKey[aspect.Key] = aspect.ID
	}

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

	// 2. Write reviews. The first one already gives a score, and the third one
	// makes it enough. Everybody has one contribution, so all weigh the same.
	review := func(user models.User, night, phone int, body string) *models.Content {
		t.Helper()
		draft := ReviewDraft{Body: body, Aspects: []AspectStars{{AspectID: byKey["night"], Stars: night}}}
		if phone != 0 {
			draft.Aspects = append(draft.Aspects, AspectStars{AspectID: byKey["phone"], Stars: phone})
		}
		content, err := s.CreateReview(user.ID, place.ID, draft)
		requireNoError(t, err)
		return content
	}
	lovely := review(alice, 5, 3, "Lovely, but watch your phone")
	requireFlowScore(t, s, place.ID, 4, 1, false, flowAspect{"night", 5, 1, false}, flowAspect{"phone", 3, 1, false})
	review(bob, 2, 0, "")
	insult := review(carol, 1, 1, "Insults about the neighbours")
	requireFlowScore(t, s, place.ID, 7.0/3, 3, true, flowAspect{"night", 8.0 / 3, 3, true}, flowAspect{"phone", 2, 2, false})

	// 3. Two votes triple the weight of the first review, and the karma of two
	// gives its author more trust.
	requireNoError(t, s.Vote(bob.ID, lovely.ID, 1))
	requireNoError(t, s.Vote(carol.ID, lovely.ID, 1))
	weight := 3 * (oneReviewTrust + math.Log10(3)/3) / oneReviewTrust
	requireFlowScore(t, s, place.ID, (4*weight+2+1)/(weight+2), 3, true,
		flowAspect{"night", (5*weight + 2 + 1) / (weight + 2), 3, true},
		flowAspect{"phone", (3*weight + 1) / (weight + 1), 2, false})

	// 4. Filter the reviews by an aspect.
	items, total, err := s.ListContent(place.ID, 0, ContentQuery{Aspect: "phone", Sort: "top"})
	requireNoError(t, err)
	if total != 2 || items[0].Content.ID != lovely.ID || items[1].Content.ID != insult.ID {
		t.Fatalf("reviews about phones = %+v; want those of Alice and Carol", items)
	}

	// 5. Report a review. A report alone changes no score.
	requireNoError(t, s.Report(alice.ID, insult.ID, "Harassment", ""))
	reports, err := s.OpenReports(owner.ID, place.CityID)
	requireNoError(t, err)
	if len(reports) != 1 || *reports[0].ContentID != insult.ID || reports[0].ReporterID != alice.ID {
		t.Fatalf("open reports = %+v; want the one from Alice", reports)
	}
	requireReviewCount(t, tx, place.ID, 3)
	requireNoError(t, s.Resolve(owner.ID, reports[0].ID, true))
	requireFlowScore(t, s, place.ID, (4*weight+2)/(weight+1), 2, false,
		flowAspect{"night", (5*weight + 2) / (weight + 1), 2, false}, flowAspect{"phone", 3, 1, false})

	// 6. Ban a user. Their review stays, but does not count.
	_, err = s.Ban(owner.ID, alice.ID, "Harassment")
	requireNoError(t, err)
	requireFlowScore(t, s, place.ID, 2, 1, false, flowAspect{"night", 2, 1, false})
	_, err = s.CreateReview(alice.ID, place.ID, ReviewDraft{Body: "Again"})
	requireErrorIs(t, err, ErrNotAllowed)
}
