package scoring

import (
	"math"
	"time"
)

// Review is one review that counts for the scores of a neighborhood.
type Review struct {
	// Stars holds 1 to 5 stars for each aspect that the review rates.
	Stars map[uint]int
	// Net is the number of upvotes minus the number of downvotes.
	Net       int
	Trust     float64
	CreatedAt time.Time
}

// AspectResult is the score of one aspect and how many reviews rate it.
type AspectResult struct {
	Score float64
	Count int
}

// Result holds the scores of one neighborhood. Overall is nil without reviews.
type Result struct {
	Overall    *float64
	Confidence float64
	Count      int
	Aspects    map[uint]AspectResult
}

// minWeight keeps the weight of a very old review above zero, where a float64
// would round it to nothing and a mean could not be worked out.
const minWeight = 1e-300

// VoteFactor is how much the votes of a review multiply its weight.
func VoteFactor(net int) float64 {
	if net >= 0 {
		return 1 + float64(net)
	}
	return 1 / (1 - float64(net))
}

// Enough reports whether so many reviews make a score count as rated enough.
func Enough(count, minReviews int) bool {
	return count >= minReviews
}

// Aggregate works out the scores from reviews, as in docs/RULES.md. Each aspect
// is the weighted mean of its stars, and the overall score is the weighted mean
// of what each review gives on average. Reviews without stars do not count.
func Aggregate(reviews []Review, now time.Time, s Settings) Result {
	halfLifeDays := s.HalfLifeDays
	if halfLifeDays == 0 {
		halfLifeDays = 180
	}

	result := Result{Aspects: map[uint]AspectResult{}}
	aspectWeights := map[uint]float64{}
	totalWeight, totalOverall := 0.0, 0.0
	for _, review := range reviews {
		if len(review.Stars) == 0 {
			continue
		}
		ageDays := math.Max(now.Sub(review.CreatedAt).Hours()/24, 0)
		weight := review.Trust * math.Pow(0.5, ageDays/halfLifeDays) * VoteFactor(review.Net)
		weight = math.Max(weight, minWeight)

		sum := 0
		for aspectID, stars := range review.Stars {
			sum += stars
			aspect := result.Aspects[aspectID]
			aspect.Score += weight * float64(stars)
			aspect.Count++
			result.Aspects[aspectID] = aspect
			aspectWeights[aspectID] += weight
		}
		result.Count++
		totalWeight += weight
		totalOverall += weight * float64(sum) / float64(len(review.Stars))
	}
	if result.Count == 0 {
		return result
	}

	for aspectID, aspect := range result.Aspects {
		aspect.Score /= aspectWeights[aspectID]
		result.Aspects[aspectID] = aspect
	}
	overall := totalOverall / totalWeight
	result.Overall = &overall
	result.Confidence = totalWeight / (totalWeight + 10)
	return result
}
