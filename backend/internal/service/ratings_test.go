package service

import (
	"errors"
	"fmt"
	"github.com/pouyatavakoli/safe-step/backend/internal/models"
	"github.com/pouyatavakoli/safe-step/backend/internal/testutil"
	"gorm.io/gorm"
	"math"
	"testing"
	"time"
)

func TestSaveRating_Invalid(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	base := models.Rating{
		UserID:         1,
		NeighborhoodID: 1,
		Overall:        3,
		DaySafety:      3,
		NightSafety:    3,
		TheftRisk:      3,
		SoloComfort:    3,
		Familiarity:    2,
	}

	tests := []struct {
		name   string
		change func(*models.Rating)
	}{
		{"zero user", func(r *models.Rating) { r.UserID = 0 }},
		{"zero neighborhood", func(r *models.Rating) { r.NeighborhoodID = 0 }},
		{"invalid overall", func(r *models.Rating) { r.Overall = 0 }},
		{"invalid day", func(r *models.Rating) { r.DaySafety = 6 }},
		{"invalid night", func(r *models.Rating) { r.NightSafety = 0 }},
		{"invalid theft", func(r *models.Rating) { r.TheftRisk = 6 }},
		{"invalid solo", func(r *models.Rating) { r.SoloComfort = 0 }},
		{"invalid familiarity", func(r *models.Rating) { r.Familiarity = 4 }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			r := base
			tc.change(&r)

			err := s.SaveRating(r)
			if !errors.Is(err, ErrInvalid) {
				t.Fatalf("got %v; want ErrInvalid", err)
			}
		})
	}
}

func TestSaveRating_Replaces(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	neighborhood := models.Neighborhood{
		CityID:      city.ID,
		Name:        "Rating Replacement Test",
		Slug:        "rating-replacement-test",
		Description: "Test neighborhood",
	}

	if err := tx.Create(&neighborhood).Error; err != nil {
		t.Fatal(err)
	}

	rating := models.Rating{
		UserID:         user.ID,
		NeighborhoodID: neighborhood.ID,
		Overall:        3,
		DaySafety:      3,
		NightSafety:    3,
		TheftRisk:      3,
		SoloComfort:    3,
		Familiarity:    2,
	}

	if err := s.SaveRating(rating); err != nil {
		t.Fatalf("first SaveRating failed: %v", err)
	}

	var first models.Rating
	if err := tx.Where(
		"user_id = ? AND neighborhood_id = ?",
		user.ID, neighborhood.ID,
	).First(&first).Error; err != nil {
		t.Fatal(err)
	}

	rating.Overall = 5
	rating.DaySafety = 4
	rating.NightSafety = 2
	rating.TheftRisk = 1
	rating.SoloComfort = 5
	rating.Familiarity = 3

	if err := s.SaveRating(rating); err != nil {
		t.Fatalf("second SaveRating failed: %v", err)
	}

	var count int64
	if err := tx.Model(&models.Rating{}).
		Where(
			"user_id = ? AND neighborhood_id = ?",
			user.ID, neighborhood.ID,
		).
		Count(&count).Error; err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("rating count = %d; want 1", count)
	}

	var stored models.Rating
	if err := tx.Where(
		"user_id = ? AND neighborhood_id = ?",
		user.ID, neighborhood.ID,
	).First(&stored).Error; err != nil {
		t.Fatal(err)
	}

	if stored.Overall != 5 ||
		stored.DaySafety != 4 ||
		stored.NightSafety != 2 ||
		stored.TheftRisk != 1 ||
		stored.SoloComfort != 5 ||
		stored.Familiarity != 3 {
		t.Fatalf("rating values were not replaced: %+v", stored)
	}

	if !stored.CreatedAt.Equal(first.CreatedAt) {
		t.Fatal("created_at changed during replacement")
	}

	var score models.NeighborhoodScore
	if err := tx.First(
		&score,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if score.RatingCount != 1 {
		t.Fatalf(
			"score rating count = %d; want 1",
			score.RatingCount,
		)
	}

	if score.Overall != nil {
		t.Fatal("score must be nil with fewer than 3 ratings")
	}
}

func TestSaveRating_BannedOrLockedCity(t *testing.T) {
	tests := []struct {
		name       string
		cityStatus string
		banned     bool
	}{
		{
			name:       "banned user",
			cityStatus: "open",
			banned:     true,
		},
		{
			name:       "locked city",
			cityStatus: "locked",
			banned:     false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)

			user := testutil.User(t, tx)
			city := testutil.City(t, tx, tc.cityStatus)

			neighborhood := models.Neighborhood{
				CityID:      city.ID,
				Name:        "Restricted Rating Test",
				Slug:        "restricted-rating-test",
				Description: "Test neighborhood",
			}

			if err := tx.Create(&neighborhood).Error; err != nil {
				t.Fatal(err)
			}

			if tc.banned {
				testutil.Ban(t, tx, user, nil)
			}

			rating := models.Rating{
				UserID:         user.ID,
				NeighborhoodID: neighborhood.ID,
				Overall:        4,
				DaySafety:      4,
				NightSafety:    3,
				TheftRisk:      2,
				SoloComfort:    4,
				Familiarity:    2,
			}

			err := s.SaveRating(rating)
			if !errors.Is(err, ErrNotAllowed) {
				t.Fatalf("got %v; want ErrNotAllowed", err)
			}

			var ratingCount int64
			if err := tx.Model(&models.Rating{}).
				Where("neighborhood_id = ?", neighborhood.ID).
				Count(&ratingCount).Error; err != nil {
				t.Fatal(err)
			}

			if ratingCount != 0 {
				t.Fatalf("rating count = %d; want 0", ratingCount)
			}

			var scoreCount int64
			if err := tx.Model(&models.NeighborhoodScore{}).
				Where("neighborhood_id = ?", neighborhood.ID).
				Count(&scoreCount).Error; err != nil {
				t.Fatal(err)
			}

			if scoreCount != 0 {
				t.Fatalf("score count = %d; want 0", scoreCount)
			}
		})
	}
}

func TestScore_AppearsAtThreeRatings(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")

	neighborhood := models.Neighborhood{
		CityID:      city.ID,
		Name:        "Three Ratings Test",
		Slug:        "three-ratings-test",
		Description: "Test neighborhood",
	}

	if err := tx.Create(&neighborhood).Error; err != nil {
		t.Fatal(err)
	}

	for i := 1; i <= 3; i++ {
		user := testutil.User(t, tx)

		rating := models.Rating{
			UserID:         user.ID,
			NeighborhoodID: neighborhood.ID,
			Overall:        4,
			DaySafety:      4,
			NightSafety:    4,
			TheftRisk:      2,
			SoloComfort:    4,
			Familiarity:    2,
		}

		if err := s.SaveRating(rating); err != nil {
			t.Fatalf("SaveRating %d failed: %v", i, err)
		}

		var score models.NeighborhoodScore
		if err := tx.First(
			&score,
			"neighborhood_id = ?",
			neighborhood.ID,
		).Error; err != nil {
			t.Fatal(err)
		}

		if score.RatingCount != i {
			t.Fatalf(
				"after %d ratings: count = %d",
				i,
				score.RatingCount,
			)
		}

		if i < 3 {
			if score.Overall != nil ||
				score.Day != nil ||
				score.Night != nil ||
				score.TheftSafety != nil ||
				score.SoloComfort != nil {
				t.Fatalf(
					"score fields must be nil with %d ratings",
					i,
				)
			}
			continue
		}

		values := []*float64{
			score.Overall,
			score.Day,
			score.Night,
			score.TheftSafety,
			score.SoloComfort,
		}

		for j, value := range values {
			if value == nil {
				t.Fatalf("score field %d is nil", j)
			}

			if *value < 3.999999 || *value > 4.000001 {
				t.Fatalf(
					"score field %d = %f; want 4",
					j,
					*value,
				)
			}
		}

		if score.Confidence <= 0 ||
			score.Confidence >= 1 {
			t.Fatalf(
				"invalid confidence: %f",
				score.Confidence,
			)
		}
	}
}

func TestScore_IgnoresBanned(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")

	neighborhood := models.Neighborhood{
		CityID:      city.ID,
		Name:        "Banned Score Test",
		Slug:        "banned-score-test",
		Description: "Test neighborhood",
	}

	if err := tx.Create(&neighborhood).Error; err != nil {
		t.Fatal(err)
	}

	var bannedUser models.User

	for i := 0; i < 4; i++ {
		user := testutil.User(t, tx)

		value := 2
		if i == 3 {
			value = 5
			bannedUser = user
		}

		rating := models.Rating{
			UserID:         user.ID,
			NeighborhoodID: neighborhood.ID,
			Overall:        value,
			DaySafety:      value,
			NightSafety:    value,
			TheftRisk:      3,
			SoloComfort:    value,
			Familiarity:    2,
		}

		if err := s.SaveRating(rating); err != nil {
			t.Fatalf("SaveRating %d: %v", i, err)
		}
	}

	var before models.NeighborhoodScore
	if err := tx.First(
		&before,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if before.RatingCount != 4 {
		t.Fatalf("before count = %d; want 4", before.RatingCount)
	}

	if before.Overall == nil || *before.Overall <= 2 {
		t.Fatalf("unexpected score before ban: %v", before.Overall)
	}

	testutil.Ban(t, tx, bannedUser, nil)

	if err := s.RecalculateScore(neighborhood.ID); err != nil {
		t.Fatalf("RecalculateScore failed: %v", err)
	}

	var after models.NeighborhoodScore
	if err := tx.First(
		&after,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if after.RatingCount != 3 {
		t.Fatalf("after count = %d; want 3", after.RatingCount)
	}

	if after.Overall == nil {
		t.Fatal("overall score is nil")
	}

	if *after.Overall < 1.999999 || *after.Overall > 2.000001 {
		t.Fatalf("overall = %f; want 2", *after.Overall)
	}

	var storedRatings int64
	if err := tx.Model(&models.Rating{}).
		Where("neighborhood_id = ?", neighborhood.ID).
		Count(&storedRatings).Error; err != nil {
		t.Fatal(err)
	}

	if storedRatings != 4 {
		t.Fatalf("stored ratings = %d; want 4", storedRatings)
	}
}

func TestDeleteRating_Updates(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")

	neighborhood := models.Neighborhood{
		CityID:      city.ID,
		Name:        "Delete Rating Test",
		Slug:        "delete-rating-test",
		Description: "Test neighborhood",
	}

	if err := tx.Create(&neighborhood).Error; err != nil {
		t.Fatal(err)
	}

	var users []models.User

	for i := 0; i < 4; i++ {
		user := testutil.User(t, tx)
		users = append(users, user)

		value := 2
		if i == 3 {
			value = 5
		}

		rating := models.Rating{
			UserID:         user.ID,
			NeighborhoodID: neighborhood.ID,
			Overall:        value,
			DaySafety:      value,
			NightSafety:    value,
			TheftRisk:      3,
			SoloComfort:    value,
			Familiarity:    2,
		}

		if err := s.SaveRating(rating); err != nil {
			t.Fatalf("SaveRating %d: %v", i, err)
		}
	}

	var before models.NeighborhoodScore
	if err := tx.First(
		&before,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if before.RatingCount != 4 ||
		before.Overall == nil ||
		*before.Overall <= 2 {
		t.Fatalf("unexpected score before deletion: %+v", before)
	}

	if err := s.DeleteRating(
		users[3].ID,
		neighborhood.ID,
	); err != nil {
		t.Fatalf("first DeleteRating: %v", err)
	}

	var after models.NeighborhoodScore
	if err := tx.First(
		&after,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if after.RatingCount != 3 {
		t.Fatalf("rating count = %d; want 3", after.RatingCount)
	}

	if after.Overall == nil ||
		*after.Overall < 1.999999 ||
		*after.Overall > 2.000001 {
		t.Fatalf("unexpected overall after deletion: %v", after.Overall)
	}

	var deletedCount int64
	if err := tx.Model(&models.Rating{}).
		Where(
			"user_id = ? AND neighborhood_id = ?",
			users[3].ID,
			neighborhood.ID,
		).
		Count(&deletedCount).Error; err != nil {
		t.Fatal(err)
	}

	if deletedCount != 0 {
		t.Fatal("deleted rating still exists")
	}

	if err := s.DeleteRating(
		users[2].ID,
		neighborhood.ID,
	); err != nil {
		t.Fatalf("second DeleteRating: %v", err)
	}

	var final models.NeighborhoodScore
	if err := tx.First(
		&final,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if final.RatingCount != 2 {
		t.Fatalf("final rating count = %d; want 2", final.RatingCount)
	}

	if final.Overall != nil ||
		final.Day != nil ||
		final.Night != nil ||
		final.TheftSafety != nil ||
		final.SoloComfort != nil {
		t.Fatal("score fields must be nil with 2 ratings")
	}

	var remaining int64
	if err := tx.Model(&models.Rating{}).
		Where("neighborhood_id = ?", neighborhood.ID).
		Count(&remaining).Error; err != nil {
		t.Fatal(err)
	}

	if remaining != 2 {
		t.Fatalf("remaining ratings = %d; want 2", remaining)
	}
}

func TestRatingsByUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	user := testutil.User(t, tx)
	otherUser := testutil.User(t, tx)
	city := testutil.City(t, tx, "open")

	neighborhoods := make([]models.Neighborhood, 3)

	for i := range neighborhoods {
		neighborhoods[i] = models.Neighborhood{
			CityID:      city.ID,
			Name:        fmt.Sprintf("User Ratings Test %d", i),
			Slug:        fmt.Sprintf("user-ratings-test-%d", i),
			Description: "Test neighborhood",
		}

		if err := tx.Create(&neighborhoods[i]).Error; err != nil {
			t.Fatal(err)
		}
	}

	for i := 1; i >= 0; i-- {
		rating := models.Rating{
			UserID:         user.ID,
			NeighborhoodID: neighborhoods[i].ID,
			Overall:        i + 3,
			DaySafety:      4,
			NightSafety:    3,
			TheftRisk:      2,
			SoloComfort:    4,
			Familiarity:    2,
		}

		if err := s.SaveRating(rating); err != nil {
			t.Fatal(err)
		}
	}

	otherRating := models.Rating{
		UserID:         otherUser.ID,
		NeighborhoodID: neighborhoods[2].ID,
		Overall:        5,
		DaySafety:      5,
		NightSafety:    5,
		TheftRisk:      1,
		SoloComfort:    5,
		Familiarity:    3,
	}

	if err := s.SaveRating(otherRating); err != nil {
		t.Fatal(err)
	}

	ratings, err := s.RatingsByUser(user.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(ratings) != 2 {
		t.Fatalf("got %d ratings; want 2", len(ratings))
	}

	for i, rating := range ratings {
		if rating.UserID != user.ID {
			t.Fatalf("rating belongs to user %d", rating.UserID)
		}

		if rating.NeighborhoodID != neighborhoods[i].ID {
			t.Fatalf("unexpected neighborhood at index %d", i)
		}
	}

	testutil.Ban(t, tx, user, nil)

	ratings, err = s.RatingsByUser(user.ID)
	if err != nil {
		t.Fatalf("banned user cannot read ratings: %v", err)
	}

	if len(ratings) != 2 {
		t.Fatalf("banned user got %d ratings; want 2", len(ratings))
	}

	_, err = s.RatingsByUser(0)
	if !errors.Is(err, ErrInvalid) {
		t.Fatalf("zero user ID: got %v; want ErrInvalid", err)
	}
}

func TestRecalculateForUser(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")
	targetUser := testutil.User(t, tx)

	var otherUsers []models.User
	for i := 0; i < 3; i++ {
		otherUsers = append(otherUsers, testutil.User(t, tx))
	}

	var neighborhoods []models.Neighborhood

	for i := 0; i < 2; i++ {
		neighborhood := models.Neighborhood{
			CityID:      city.ID,
			Name:        fmt.Sprintf("Recalculate User %d", i),
			Slug:        fmt.Sprintf("recalculate-user-%d", i),
			Description: "Test neighborhood",
		}

		if err := tx.Create(&neighborhood).Error; err != nil {
			t.Fatal(err)
		}

		neighborhoods = append(neighborhoods, neighborhood)

		users := append([]models.User{targetUser}, otherUsers...)

		for j, user := range users {
			value := 2
			if j == 0 {
				value = 5
			}

			rating := models.Rating{
				UserID:         user.ID,
				NeighborhoodID: neighborhood.ID,
				Overall:        value,
				DaySafety:      value,
				NightSafety:    value,
				TheftRisk:      3,
				SoloComfort:    value,
				Familiarity:    2,
			}

			if err := s.SaveRating(rating); err != nil {
				t.Fatalf("SaveRating failed: %v", err)
			}
		}

		var before models.NeighborhoodScore
		if err := tx.First(
			&before,
			"neighborhood_id = ?",
			neighborhood.ID,
		).Error; err != nil {
			t.Fatal(err)
		}

		if before.RatingCount != 4 ||
			before.Overall == nil ||
			*before.Overall <= 2 {
			t.Fatalf("unexpected score before ban: %+v", before)
		}
	}

	testutil.Ban(t, tx, targetUser, nil)

	if err := s.RecalculateForUser(tx, targetUser.ID); err != nil {
		t.Fatalf("RecalculateForUser failed: %v", err)
	}

	for _, neighborhood := range neighborhoods {
		var score models.NeighborhoodScore

		if err := tx.First(
			&score,
			"neighborhood_id = ?",
			neighborhood.ID,
		).Error; err != nil {
			t.Fatal(err)
		}

		if score.RatingCount != 3 {
			t.Fatalf(
				"neighborhood %d: count = %d; want 3",
				neighborhood.ID,
				score.RatingCount,
			)
		}

		if score.Overall == nil ||
			*score.Overall < 1.999999 ||
			*score.Overall > 2.000001 {
			t.Fatalf(
				"neighborhood %d: unexpected overall %v",
				neighborhood.ID,
				score.Overall,
			)
		}

		var storedCount int64
		if err := tx.Model(&models.Rating{}).
			Where("neighborhood_id = ?", neighborhood.ID).
			Count(&storedCount).Error; err != nil {
			t.Fatal(err)
		}

		if storedCount != 4 {
			t.Fatalf(
				"neighborhood %d: stored ratings = %d; want 4",
				neighborhood.ID,
				storedCount,
			)
		}
	}
}

func TestSaveRating_Concurrent(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)

	city := testutil.City(t, db, "open")

	neighborhood := models.Neighborhood{
		CityID:      city.ID,
		Name:        "Concurrent Ratings Test",
		Slug:        "concurrent-ratings-test",
		Description: "Test neighborhood",
	}

	if err := db.Create(&neighborhood).Error; err != nil {
		t.Fatal(err)
	}

	const userCount = 20

	userIDs := make([]uint, 0, userCount)

	t.Cleanup(func() {
		if err := db.Where("neighborhood_id = ?", neighborhood.ID).
			Delete(&models.NeighborhoodScore{}).Error; err != nil {
			t.Errorf("cleanup score: %v", err)
		}

		if err := db.Where("neighborhood_id = ?", neighborhood.ID).
			Delete(&models.Rating{}).Error; err != nil {
			t.Errorf("cleanup ratings: %v", err)
		}

		if err := db.Delete(&models.Neighborhood{}, neighborhood.ID).Error; err != nil {
			t.Errorf("cleanup neighborhood: %v", err)
		}

		for _, userID := range userIDs {
			if err := db.Delete(&models.User{}, userID).Error; err != nil {
				t.Errorf("cleanup user %d: %v", userID, err)
			}
		}

		if err := db.Delete(&models.City{}, city.ID).Error; err != nil {
			t.Errorf("cleanup city: %v", err)
		}
	})

	for i := 0; i < userCount; i++ {
		user := testutil.User(t, db)
		userIDs = append(userIDs, user.ID)
	}

	start := make(chan struct{})
	results := make(chan error, userCount)

	for _, userID := range userIDs {
		go func(id uint) {
			<-start

			results <- s.SaveRating(models.Rating{
				UserID:         id,
				NeighborhoodID: neighborhood.ID,
				Overall:        4,
				DaySafety:      4,
				NightSafety:    4,
				TheftRisk:      2,
				SoloComfort:    4,
				Familiarity:    2,
			})
		}(userID)
	}

	close(start)

	var failures []error

	for i := 0; i < userCount; i++ {
		if err := <-results; err != nil {
			failures = append(failures, err)
		}
	}

	if len(failures) > 0 {
		t.Fatalf("%d concurrent operations failed: %v", len(failures), failures)
	}

	var count int64
	if err := db.Model(&models.Rating{}).
		Where("neighborhood_id = ?", neighborhood.ID).
		Count(&count).Error; err != nil {
		t.Fatal(err)
	}

	if count != userCount {
		t.Fatalf("stored ratings = %d; want %d", count, userCount)
	}

	var score models.NeighborhoodScore
	if err := db.First(
		&score,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if score.RatingCount != userCount {
		t.Fatalf(
			"score rating count = %d; want %d",
			score.RatingCount,
			userCount,
		)
	}

	if score.Overall == nil ||
		*score.Overall < 3.999999 ||
		*score.Overall > 4.000001 {
		t.Fatalf("unexpected overall score: %v", score.Overall)
	}

	if score.Confidence <= 0 || score.Confidence >= 1 {
		t.Fatalf("invalid confidence: %f", score.Confidence)
	}
}

func TestScore_TrustWeighted(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")

	neighborhood := models.Neighborhood{
		CityID:      city.ID,
		Name:        "Trust Weighted Test",
		Slug:        "trust-weighted-test",
		Description: "Test neighborhood",
	}

	if err := tx.Create(&neighborhood).Error; err != nil {
		t.Fatal(err)
	}

	users := make([]models.User, 3)

	for i := range users {
		users[i] = testutil.User(t, tx)

		err := tx.Model(&models.User{}).
			Where("id = ?", users[i].ID).
			Updates(map[string]any{
				"created_at":    s.Now(),
				"is_verified":   false,
				"post_karma":    0,
				"comment_karma": 0,
			}).Error

		if err != nil {
			t.Fatal(err)
		}
	}

	err := tx.Model(&models.User{}).
		Where("id = ?", users[0].ID).
		Updates(map[string]any{
			"created_at":  s.Now().Add(-365 * 24 * time.Hour),
			"is_verified": true,
			"post_karma":  9,
		}).Error

	if err != nil {
		t.Fatal(err)
	}

	for i, user := range users {
		value := 1
		if i == 0 {
			value = 5
		}

		rating := models.Rating{
			UserID:         user.ID,
			NeighborhoodID: neighborhood.ID,
			Overall:        value,
			DaySafety:      value,
			NightSafety:    value,
			TheftRisk:      3,
			SoloComfort:    value,
			Familiarity:    2,
		}

		if err := s.SaveRating(rating); err != nil {
			t.Fatalf("SaveRating %d: %v", i, err)
		}
	}

	for i, user := range users {
		var stored models.User

		if err := tx.First(&stored, user.ID).Error; err != nil {
			t.Fatal(err)
		}

		expected := 1.0
		if i == 0 {
			expected = 7.0 / 3.0
		}

		if math.Abs(stored.TrustScore-expected) > 0.000001 {
			t.Fatalf(
				"user %d trust = %f; want %f",
				user.ID,
				stored.TrustScore,
				expected,
			)
		}
	}

	var score models.NeighborhoodScore

	if err := tx.First(
		&score,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if score.RatingCount != 3 {
		t.Fatalf("rating count = %d; want 3", score.RatingCount)
	}

	expectedOverall := 41.0 / 13.0

	if score.Overall == nil {
		t.Fatal("overall score is nil")
	}

	if math.Abs(*score.Overall-expectedOverall) > 0.000001 {
		t.Fatalf(
			"overall = %f; want %f",
			*score.Overall,
			expectedOverall,
		)
	}

	expectedConfidence := 13.0 / 43.0

	if math.Abs(score.Confidence-expectedConfidence) > 0.000001 {
		t.Fatalf(
			"confidence = %f; want %f",
			score.Confidence,
			expectedConfidence,
		)
	}
}

func TestScore_TrustContent(t *testing.T) {
	tx := testDB(t)
	s := testService(tx)

	city := testutil.City(t, tx, "open")

	neighborhood := models.Neighborhood{
		CityID:      city.ID,
		Name:        "Trust Content Test",
		Slug:        "trust-content-test",
		Description: "Test neighborhood",
	}

	if err := tx.Create(&neighborhood).Error; err != nil {
		t.Fatal(err)
	}

	users := make([]models.User, 3)

	for i := range users {
		users[i] = testutil.User(t, tx)

		err := tx.Model(&models.User{}).
			Where("id = ?", users[i].ID).
			Updates(map[string]any{
				"created_at":    s.Now(),
				"is_verified":   false,
				"post_karma":    0,
				"comment_karma": 0,
			}).Error

		if err != nil {
			t.Fatal(err)
		}
	}

	statuses := []string{
		"visible",
		"visible",
		"visible",
		"visible",
		"removed",
		"deleted",
	}

	for i, status := range statuses {
		content := models.Content{
			Kind:           "post",
			AuthorID:       users[0].ID,
			NeighborhoodID: neighborhood.ID,
			Title:          fmt.Sprintf("Test Content %d", i),
			Body:           "Test content body",
			URL:            "",
			Status:         status,
		}

		if err := tx.Create(&content).Error; err != nil {
			t.Fatal(err)
		}
	}

	for i, user := range users {
		value := 1
		if i == 0 {
			value = 5
		}

		rating := models.Rating{
			UserID:         user.ID,
			NeighborhoodID: neighborhood.ID,
			Overall:        value,
			DaySafety:      value,
			NightSafety:    value,
			TheftRisk:      3,
			SoloComfort:    value,
			Familiarity:    2,
		}

		if err := s.SaveRating(rating); err != nil {
			t.Fatalf("SaveRating %d: %v", i, err)
		}
	}

	for i, user := range users {
		var stored models.User

		if err := tx.First(&stored, user.ID).Error; err != nil {
			t.Fatal(err)
		}

		expected := 1.0
		if i == 0 {
			expected = 0.8
		}

		if math.Abs(stored.TrustScore-expected) > 0.000001 {
			t.Fatalf(
				"user %d trust = %f; want %f",
				user.ID,
				stored.TrustScore,
				expected,
			)
		}
	}

	var score models.NeighborhoodScore

	if err := tx.First(
		&score,
		"neighborhood_id = ?",
		neighborhood.ID,
	).Error; err != nil {
		t.Fatal(err)
	}

	if score.RatingCount != 3 {
		t.Fatalf("rating count = %d; want 3", score.RatingCount)
	}

	expectedOverall := 15.0 / 7.0

	if score.Overall == nil {
		t.Fatal("overall score is nil")
	}

	if math.Abs(*score.Overall-expectedOverall) > 0.000001 {
		t.Fatalf(
			"overall = %f; want %f",
			*score.Overall,
			expectedOverall,
		)
	}

	expectedConfidence := 7.0 / 32.0

	if math.Abs(score.Confidence-expectedConfidence) > 0.000001 {
		t.Fatalf(
			"confidence = %f; want %f",
			score.Confidence,
			expectedConfidence,
		)
	}
}

func TestDeleteRating_BannedOrLockedCity(t *testing.T) {
	tests := []struct {
		name   string
		banned bool
	}{
		{"banned user", true},
		{"locked city", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tx := testDB(t)
			s := testService(tx)

			user := testutil.User(t, tx)
			city := testutil.City(t, tx, "open")

			neighborhood := models.Neighborhood{
				CityID:      city.ID,
				Name:        "Restricted Delete Test",
				Slug:        "restricted-delete-test",
				Description: "Test neighborhood",
			}

			if err := tx.Create(&neighborhood).Error; err != nil {
				t.Fatal(err)
			}

			rating := models.Rating{
				UserID:         user.ID,
				NeighborhoodID: neighborhood.ID,
				Overall:        4,
				DaySafety:      4,
				NightSafety:    3,
				TheftRisk:      2,
				SoloComfort:    4,
				Familiarity:    2,
			}

			if err := s.SaveRating(rating); err != nil {
				t.Fatal(err)
			}

			if tc.banned {
				testutil.Ban(t, tx, user, nil)
			} else {
				if err := tx.Model(&models.City{}).
					Where("id = ?", city.ID).
					Update("status", "locked").Error; err != nil {
					t.Fatal(err)
				}
			}

			err := s.DeleteRating(user.ID, neighborhood.ID)

			if !errors.Is(err, ErrNotAllowed) {
				t.Fatalf("got %v; want ErrNotAllowed", err)
			}

			var count int64
			if err := tx.Model(&models.Rating{}).
				Where(
					"user_id = ? AND neighborhood_id = ?",
					user.ID, neighborhood.ID,
				).
				Count(&count).Error; err != nil {
				t.Fatal(err)
			}

			if count != 1 {
				t.Fatalf("rating count = %d; want 1", count)
			}
		})
	}
}

func TestRecalculateForUser_ConcurrentSaveRating(t *testing.T) {
	db := testutil.NewDB(t)
	s := testService(db)

	city := testutil.City(t, db, "open")

	users := make([]models.User, 3)
	for i := range users {
		users[i] = testutil.User(t, db)
	}

	neighborhoods := make([]models.Neighborhood, 3)

	for i := range neighborhoods {
		neighborhoods[i] = models.Neighborhood{
			CityID:      city.ID,
			Name:        fmt.Sprintf("Deadlock Test %d", i),
			Slug:        fmt.Sprintf("deadlock-test-%d", i),
			Description: "Concurrent score recalculation test",
		}

		requireNoError(t, db.Create(&neighborhoods[i]).Error)
	}

	t.Cleanup(func() {
		for _, neighborhood := range neighborhoods {
			db.Where("neighborhood_id = ?", neighborhood.ID).
				Delete(&models.NeighborhoodScore{})

			db.Where("neighborhood_id = ?", neighborhood.ID).
				Delete(&models.Rating{})
		}

		for _, neighborhood := range neighborhoods {
			db.Delete(&models.Neighborhood{}, neighborhood.ID)
		}

		for _, user := range users {
			db.Delete(&models.User{}, user.ID)
		}

		db.Delete(&models.City{}, city.ID)
	})

	for _, neighborhood := range neighborhoods {
		for _, user := range users {
			requireNoError(t, s.SaveRating(models.Rating{
				UserID:         user.ID,
				NeighborhoodID: neighborhood.ID,
				Overall:        4,
				DaySafety:      4,
				NightSafety:    4,
				TheftRisk:      2,
				SoloComfort:    4,
				Familiarity:    2,
			}))
		}
	}

	for round := 0; round < 10; round++ {
		start := make(chan struct{})
		results := make(chan error, 2)

		go func() {
			<-start

			results <- db.Transaction(func(tx *gorm.DB) error {
				return s.RecalculateForUser(tx, users[0].ID)
			})
		}()

		go func() {
			<-start

			results <- s.SaveRating(models.Rating{
				UserID:         users[1].ID,
				NeighborhoodID: neighborhoods[round%3].ID,
				Overall:        5,
				DaySafety:      5,
				NightSafety:    5,
				TheftRisk:      1,
				SoloComfort:    5,
				Familiarity:    3,
			})
		}()

		close(start)

		for i := 0; i < 2; i++ {
			if err := <-results; err != nil {
				t.Fatalf("round %d: concurrent operation failed: %v", round, err)
			}
		}
	}
}
