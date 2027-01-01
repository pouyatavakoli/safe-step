package service

import (
	"slices"
	"sync"
	"testing"

	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/repository"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
)

func defaultAspects(t *testing.T, tx *gorm.DB) []models.Aspect {
	t.Helper()
	aspects := models.DefaultAspects()
	requireNoError(t, tx.Create(&aspects).Error)
	return aspects
}

func starsOf(t *testing.T, tx *gorm.DB, contentID uint) map[string]int {
	t.Helper()
	rows, err := repository.ListReviewAspects(tx, []uint{contentID})
	requireNoError(t, err)
	stars := map[string]int{}
	for _, row := range rows[contentID] {
		stars[row.Key] = row.Stars
	}
	return stars
}

func TestSetReviewAspects_Validation(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	aspects := defaultAspects(t, tx)
	owner, user := testutil.Owner(t, tx), testutil.User(t, tx)
	place := testutil.Neighborhood(t, tx, testutil.City(t, tx, "open"))
	off := false
	_, err := s.UpdateAspect(owner.ID, aspects[7].ID, nil, &off)
	requireNoError(t, err)

	many := make([]AspectStars, 0, 20)
	for id := range uint(20) {
		many = append(many, AspectStars{AspectID: id + 1, Stars: 3})
	}
	night := aspects[1].ID
	for name, ratings := range map[string][]AspectStars{
		"no stars":     {{night, 0}},
		"six stars":    {{night, 6}},
		"twice":        {{night, 4}, {night, 5}},
		"zero":         {{0, 4}},
		"unknown":      {{999999, 4}},
		"too large":    {{1 << 63, 4}},
		"switched off": {{aspects[7].ID, 4}},
		"too many":     many,
	} {
		t.Log(name)
		_, err := s.CreateReview(user.ID, place.ID, ReviewDraft{Body: "text", Aspects: ratings})
		requireErrorIs(t, err, ErrInvalid)
	}
}

func TestSetReviewAspects_ReplaceKeepsInactive(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	aspects := defaultAspects(t, tx)
	owner, user := testutil.Owner(t, tx), testutil.User(t, tx)
	place := testutil.Neighborhood(t, tx, testutil.City(t, tx, "open"))
	night, phone := aspects[1].ID, aspects[2].ID
	review, err := s.CreateReview(user.ID, place.ID, ReviewDraft{Aspects: []AspectStars{{phone, 3}, {night, 5}}})
	requireNoError(t, err)

	rows, err := repository.ListReviewAspects(tx, []uint{review.ID})
	requireNoError(t, err)
	if got := rows[review.ID]; len(got) != 2 || got[0].Key != "night" || got[1].Key != "phone" || got[0].Label != "Night safety" {
		t.Fatalf("aspects = %+v; want them in the order of the aspects", got)
	}

	off := false
	_, err = s.UpdateAspect(owner.ID, night, nil, &off)
	requireNoError(t, err)
	requireNoError(t, s.setReviewAspects(tx, review.ID, []AspectStars{{night, 2}, {aspects[0].ID, 4}}))
	if got := starsOf(t, tx, review.ID); len(got) != 2 || got["night"] != 2 || got["day"] != 4 {
		t.Fatalf("stars = %v", got)
	}

	// Once it is gone from the review, it cannot come back.
	requireNoError(t, s.setReviewAspects(tx, review.ID, nil))
	if got := starsOf(t, tx, review.ID); len(got) != 0 {
		t.Fatalf("stars = %v; want none", got)
	}
	requireErrorIs(t, s.setReviewAspects(tx, review.ID, []AspectStars{{night, 2}}), ErrInvalid)
}

func TestUpdateAspect_SwitchChangesScores(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)
	aspects := defaultAspects(t, tx)
	owner, user := testutil.Owner(t, tx), testutil.User(t, tx)
	place := testutil.Neighborhood(t, tx, testutil.City(t, tx, "open"))
	night, phone := aspects[1].ID, aspects[2].ID
	_, err := s.CreateReview(user.ID, place.ID, ReviewDraft{Aspects: []AspectStars{{night, 5}, {phone, 2}}})
	requireNoError(t, err)

	scores := func() (float64, []string) {
		t.Helper()
		detail, err := s.NeighborhoodDetail(place.ID)
		requireNoError(t, err)
		keys := []string{}
		for _, aspect := range detail.Score.Aspects {
			keys = append(keys, aspect.Key)
		}
		return *detail.Score.Overall, keys
	}
	check := func(wantOverall float64, wantKeys ...string) {
		t.Helper()
		overall, keys := scores()
		requireFloatClose(t, overall, wantOverall)
		if !slices.Equal(keys, wantKeys) {
			t.Errorf("aspects = %v; want %v", keys, wantKeys)
		}
	}
	check(3.5, "night", "phone")
	on, off := true, false
	_, err = s.UpdateAspect(owner.ID, phone, nil, &off)
	requireNoError(t, err)
	check(5, "night")
	_, err = s.UpdateAspect(owner.ID, phone, nil, &on)
	requireNoError(t, err)
	check(3.5, "night", "phone")
}

// A review that is published while its aspect is switched off is either refused
// or not counted for it.
func TestUpdateAspect_SwitchOffWhileReviewing(t *testing.T) {
	db := testutil.NewDB(t)
	s := New(db)
	aspects := defaultAspects(t, db)
	owner, user := testutil.Owner(t, db), testutil.User(t, db)
	city := testutil.City(t, db, "open")
	night := aspects[1].ID
	on, off := true, false
	for range 15 {
		_, err := s.UpdateAspect(owner.ID, night, nil, &on)
		requireNoError(t, err)
		place := testutil.Neighborhood(t, db, city)
		var createErr, switchErr error
		var wg sync.WaitGroup
		wg.Go(func() {
			_, createErr = s.CreateReview(user.ID, place.ID, ReviewDraft{Aspects: []AspectStars{{night, 5}}})
		})
		wg.Go(func() { _, switchErr = s.UpdateAspect(owner.ID, night, nil, &off) })
		wg.Wait()
		requireNoError(t, switchErr)
		if createErr != nil {
			requireErrorIs(t, createErr, ErrInvalid)
		}
		var count int64
		requireNoError(t, db.Model(&models.AspectScore{}).Where("aspect_id = ?", night).Count(&count).Error)
		if count != 0 {
			t.Fatal("an aspect that is switched off has a score")
		}
	}
}
