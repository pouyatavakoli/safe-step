package scoring

import "math"

type Settings struct {
	TrustMax     float64
	HalfLifeDays float64
	MinRatings   int
}

type Account struct {
	AgeDays       float64
	Verified      bool
	Karma         int
	Contributions int
	Removed       int
}

func Trust(a Account, s Settings) float64 {
	trust := 1.0

	ageBonus := 0.5 * math.Min(a.AgeDays/365, 1)
	trust += ageBonus

	if a.Verified {
		trust += 0.5
	}

	karma := math.Max(0, float64(a.Karma))
	karmaBonus := math.Min(math.Log10(1+karma)/3, 1)
	trust += karmaBonus
	contributionBonus := 0.25 * math.Min(float64(a.Contributions)/20, 1)
	trust += contributionBonus
	removedPenalty := math.Min(0.25*float64(a.Removed), 1)
	trust -= removedPenalty
	trustMax := s.TrustMax
	if trustMax == 0 {
		trustMax = 3
	}
	trust = math.Min(trust, trustMax)
	trust = math.Max(trust, 0.25)
	return trust
}
