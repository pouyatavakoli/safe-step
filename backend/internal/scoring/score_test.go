package scoring

import (
	"math"
	"testing"
	"time"
)

// Test 1: Less than 3 ratings should return nil scores
func TestAggregate_TooFew(t *testing.T) {
	now := time.Now()

	ratings := []Rating{
		{
			Overall: 4, Day: 4, Night: 3,
			TheftRisk: 2, Solo: 4,
			Familiarity: 2, Trust: 1,
			UpdatedAt: now,
		},
		{
			Overall: 5, Day: 5, Night: 4,
			TheftRisk: 1, Solo: 5,
			Familiarity: 2, Trust: 1,
			UpdatedAt: now,
		},
	}

	result := Aggregate(ratings, now, Settings{})

	if result.Count != 2 {
		t.Errorf("Expected count 2, got %d", result.Count)
	}

	if result.Overall != nil ||
		result.Day != nil ||
		result.Night != nil ||
		result.TheftSafety != nil ||
		result.Solo != nil {
		t.Error("Expected all scores to be nil")
	}

	wantConfidence := 2.0 / 12.0
	if math.Abs(result.Confidence-wantConfidence) > 0.001 {
		t.Errorf("Expected confidence %f, got %f",
			wantConfidence, result.Confidence)
	}
}

// Test 2: Calculate trust-weighted scores
func TestAggregate_Weighted(t *testing.T) {
	now := time.Now()

	ratings := []Rating{
		{
			Overall: 1, Day: 2, Night: 3,
			TheftRisk: 5, Solo: 4,
			Familiarity: 2, Trust: 2,
			UpdatedAt: now,
		},
		{
			Overall: 5, Day: 4, Night: 5,
			TheftRisk: 5, Solo: 2,
			Familiarity: 2, Trust: 3,
			UpdatedAt: now,
		},
	}

	settings := Settings{
		MinRatings: 2,
	}

	result := Aggregate(ratings, now, settings)

	if result.Overall == nil || result.Day == nil ||
		result.Night == nil || result.TheftSafety == nil ||
		result.Solo == nil {
		t.Fatal("Expected non-nil scores")
	}

	if math.Abs(*result.Overall-3.4) > 0.001 {
		t.Errorf("Expected overall 3.4, got %f", *result.Overall)
	}

	if math.Abs(*result.Day-3.2) > 0.001 {
		t.Errorf("Expected day 3.2, got %f", *result.Day)
	}

	if math.Abs(*result.Night-4.2) > 0.001 {
		t.Errorf("Expected night 4.2, got %f", *result.Night)
	}

	if math.Abs(*result.TheftSafety-1.0) > 0.001 {
		t.Errorf("Expected theft safety 1.0, got %f", *result.TheftSafety)
	}

	if math.Abs(*result.Solo-2.8) > 0.001 {
		t.Errorf("Expected solo 2.8, got %f", *result.Solo)
	}

	if math.Abs(result.Confidence-0.333333) > 0.001 {
		t.Errorf("Expected confidence 0.333, got %f", result.Confidence)
	}
}

// Test 3: Rating weight should halve after 180 days
func TestAggregate_HalfLife(t *testing.T) {
	now := time.Now()

	ratings := []Rating{
		{
			Overall: 4, Day: 4, Night: 3,
			TheftRisk: 2, Solo: 4,
			Familiarity: 2,
			Trust:       1,
			UpdatedAt:   now.Add(-180 * 24 * time.Hour),
		},
	}

	settings := Settings{
		MinRatings:   1,
		HalfLifeDays: 180,
	}

	result := Aggregate(ratings, now, settings)

	wantConfidence := 0.5 / (0.5 + 10)

	if math.Abs(result.Confidence-wantConfidence) > 0.001 {
		t.Errorf("Expected confidence %f, got %f",
			wantConfidence, result.Confidence)
	}

	if result.Count != 1 {
		t.Errorf("Expected count 1, got %d", result.Count)
	}

	if result.Overall == nil {
		t.Fatal("Expected non-nil overall score")
	}

	if math.Abs(*result.Overall-4.0) > 0.001 {
		t.Errorf("Expected overall 4.0, got %f", *result.Overall)
	}
}
