package scoring

import (
	"math"
	"time"
)

func BanLength(nth, baseDays, maxTimed int) (d time.Duration, permanent bool) {
	if baseDays == 0 {
		baseDays = 1
	}
	days := time.Duration(baseDays) * time.Duration(math.Pow(2, float64(nth)-1))
	duration := days * 24 * time.Hour

	if maxTimed == 0 {
		maxTimed = 5
	}

	if nth > maxTimed {
		return 0, true
	}

	return duration, false
}
