package scoring

import (
	"math"
	"time"
)

type Rating struct {
	Overall     int
	Day         int
	Night       int
	TheftRisk   int
	Solo        int
	Familiarity int
	Trust       float64
	UpdatedAt   time.Time
}

type Result struct {
	Overall     *float64
	Day         *float64
	Night       *float64
	TheftSafety *float64
	Solo        *float64
	Confidence  float64
	Count       int
}

func Aggregate(r []Rating, now time.Time, s Settings) Result {
	result := Result{}
	totalWeight := 0.0
	totalOverall := 0.0
	totalDay := 0.0
	totalNight := 0.0
	totalTheftSafety := 0.0
	totalSolo := 0.0

	minRatings := s.MinRatings
	if minRatings == 0 {
		minRatings = 3
	}

	halfLifeDays := s.HalfLifeDays
	if halfLifeDays == 0 {
		halfLifeDays = 180
	}

	for i := 0; i < len(r); i++ {
		ageDays := now.Sub(r[i].UpdatedAt).Hours() / 24

		familiarityFactor := 1.0
		if r[i].Familiarity == 1 {
			familiarityFactor = 0.8
		} else if r[i].Familiarity == 3 {
			familiarityFactor = 1.2
		}

		weight := r[i].Trust * math.Pow(0.5, ageDays/halfLifeDays) * familiarityFactor

		totalWeight += weight
		totalOverall += weight * float64(r[i].Overall)
		totalDay += weight * float64(r[i].Day)
		totalNight += weight * float64(r[i].Night)
		totalTheftSafety += weight * float64(6-r[i].TheftRisk)
		totalSolo += weight * float64(r[i].Solo)
	}

	result.Count = len(r)
	result.Confidence = totalWeight / (totalWeight + 10)

	if result.Count >= minRatings && totalWeight > 0 {
		overall := totalOverall / totalWeight
		day := totalDay / totalWeight
		night := totalNight / totalWeight
		theftSafety := totalTheftSafety / totalWeight
		solo := totalSolo / totalWeight

		result.Overall = &overall
		result.Day = &day
		result.Night = &night
		result.TheftSafety = &theftSafety
		result.Solo = &solo
	}

	return result
}
