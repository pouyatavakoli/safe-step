package scoring

import (
	"math"
	"testing"
	"time"
)

const (
	day   = 1
	night = 2
	phone = 3
)

var now = time.Date(2026, time.March, 1, 12, 0, 0, 0, time.UTC)

// fresh is a review of a new account from this moment.
func fresh(net int, stars map[uint]int) Review {
	return Review{Stars: stars, Net: net, Trust: 1, CreatedAt: now}
}

func requireClose(t *testing.T, name string, got, want float64) {
	t.Helper()
	if math.Abs(got-want) > 1e-12 {
		t.Errorf("%s = %v; want %v", name, got, want)
	}
}

func requireOverall(t *testing.T, result Result, want float64) {
	t.Helper()
	if result.Overall == nil {
		t.Fatal("overall is nil")
	}
	requireClose(t, "overall", *result.Overall, want)
}

func TestVoteFactor(t *testing.T) {
	for net, want := range map[int]float64{40: 41, 1: 2, 0: 1, -1: 0.5, -3: 0.25, -99: 0.01} {
		if got := VoteFactor(net); got != want {
			t.Errorf("VoteFactor(%d) = %v; want %v", net, got, want)
		}
	}
}

func TestEnough(t *testing.T) {
	for count, want := range map[int]bool{0: false, 2: false, 3: true, 4: true} {
		if got := Enough(count, 3); got != want {
			t.Errorf("Enough(%d, 3) = %t; want %t", count, got, want)
		}
	}
}

func TestAggregate_NoReviews(t *testing.T) {
	for name, reviews := range map[string][]Review{
		"none":          nil,
		"without stars": {fresh(5, nil), fresh(0, map[uint]int{})},
	} {
		result := Aggregate(reviews, now, Settings{})
		if result.Overall != nil || result.Count != 0 || result.Confidence != 0 || len(result.Aspects) != 0 {
			t.Errorf("%s: result = %+v; want nothing", name, result)
		}
	}
}

// One review already gives a score. Whether it is enough is shown beside it.
func TestAggregate_OneReview(t *testing.T) {
	result := Aggregate([]Review{fresh(0, map[uint]int{night: 5, phone: 3})}, now, Settings{})

	requireOverall(t, result, 4)
	requireClose(t, "confidence", result.Confidence, 1.0/11)
	if result.Count != 1 || len(result.Aspects) != 2 ||
		result.Aspects[night] != (AspectResult{Score: 5, Count: 1}) ||
		result.Aspects[phone] != (AspectResult{Score: 3, Count: 1}) {
		t.Fatalf("result = %+v", result)
	}
}

// A review at +40 weighs 41, one without votes 1 and one at -1 a half.
func TestAggregate_Votes(t *testing.T) {
	result := Aggregate([]Review{
		fresh(40, map[uint]int{night: 5}),
		fresh(0, map[uint]int{night: 2}),
		fresh(-1, map[uint]int{night: 1}),
	}, now, Settings{})

	want := (41*5 + 1*2 + 0.5*1) / 42.5
	requireOverall(t, result, want)
	requireClose(t, "night", result.Aspects[night].Score, want)
	requireClose(t, "confidence", result.Confidence, 42.5/52.5)
}

// An aspect takes only the reviews that rate it, and the overall score is the
// mean of the means of the reviews, not of all the stars.
func TestAggregate_MissingAspects(t *testing.T) {
	result := Aggregate([]Review{
		fresh(1, map[uint]int{day: 5, night: 4, phone: 3}), // weight 2, mean 4
		fresh(0, map[uint]int{day: 1}),                     // weight 1, mean 1
	}, now, Settings{})

	requireOverall(t, result, 3)
	requireClose(t, "day", result.Aspects[day].Score, 11.0/3)
	requireClose(t, "night", result.Aspects[night].Score, 4)
	if result.Count != 2 || result.Aspects[day].Count != 2 ||
		result.Aspects[night].Count != 1 || result.Aspects[phone].Count != 1 {
		t.Fatalf("counts are wrong: %+v", result)
	}
}

func TestAggregate_Trust(t *testing.T) {
	trusted := fresh(0, map[uint]int{day: 5})
	trusted.Trust = 3
	result := Aggregate([]Review{trusted, fresh(0, map[uint]int{day: 1})}, now, Settings{})

	requireOverall(t, result, 4)
	requireClose(t, "confidence", result.Confidence, 4.0/14)
}

func TestAggregate_HalfLife(t *testing.T) {
	old := fresh(0, map[uint]int{day: 1})
	old.CreatedAt = now.Add(-180 * 24 * time.Hour)
	reviews := []Review{old, fresh(0, map[uint]int{day: 4})}

	// 180 days is the default.
	for _, settings := range []Settings{{}, {HalfLifeDays: 180}} {
		result := Aggregate(reviews, now, settings)
		requireOverall(t, result, 3)
		requireClose(t, "confidence", result.Confidence, 1.5/11.5)
	}
	result := Aggregate(reviews, now, Settings{HalfLifeDays: 90})
	requireOverall(t, result, (0.25*1+4)/1.25)
}

// A date in the future, from a clock that is a little off, gives no extra weight.
func TestAggregate_FutureDate(t *testing.T) {
	review := fresh(0, map[uint]int{day: 4})
	review.CreatedAt = now.Add(365 * 24 * time.Hour)
	requireClose(t, "confidence", Aggregate([]Review{review}, now, Settings{}).Confidence, 1.0/11)
}

// The weight of this review is too small for a float64.
func TestAggregate_VeryOld(t *testing.T) {
	review := fresh(0, map[uint]int{day: 2, night: 5})
	review.CreatedAt = now.Add(-10 * 365 * 24 * time.Hour)
	result := Aggregate([]Review{review}, now, Settings{HalfLifeDays: 1})
	requireOverall(t, result, 3.5)
	requireClose(t, "night", result.Aspects[night].Score, 5)
	requireClose(t, "confidence", result.Confidence, 0)
}
