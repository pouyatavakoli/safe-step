package scoring

import (
	"testing"
	"time"
)

func TestBanLength(t *testing.T) {
	tests := []struct {
		nth       int
		days      int
		permanent bool
	}{
		{1, 1, false},
		{2, 2, false},
		{3, 4, false},
		{4, 8, false},
		{5, 16, false},
		{6, 0, true},
	}

	for _, test := range tests {
		duration, permanent := BanLength(test.nth, 1, 5)

		expectedDuration := time.Duration(test.days) * 24 * time.Hour

		if duration != expectedDuration {
			t.Errorf("Ban %d: expected %v, got %v",
				test.nth, expectedDuration, duration)
		}

		if permanent != test.permanent {
			t.Errorf("Ban %d: expected permanent=%v, got %v",
				test.nth, test.permanent, permanent)
		}
	}
}
