package scoring

import (
	"math"
	"testing"
)

// Test 1: New account should have trust score 1
func TestTrust_NewAccount(t *testing.T) {
	account := Account{}
	settings := Settings{}

	got := Trust(account, settings)
	want := 1.0

	if got != want {
		t.Errorf("Expected %f, got %f", want, got)
	}
}

// Test 2: Karma 9 should give trust score 1.333...
func TestTrust_Karma(t *testing.T) {
	account := Account{
		Karma: 9,
	}
	settings := Settings{}

	got := Trust(account, settings)
	want := 1.0 + 1.0/3.0

	if math.Abs(got-want) > 0.0001 {
		t.Errorf("Expected %f, got %f", want, got)
	}
}

// Test 3: Trust must not exceed the maximum
func TestTrust_Cap(t *testing.T) {
	account := Account{
		AgeDays:       365,
		Verified:      true,
		Karma:         999,
		Contributions: 20,
	}
	settings := Settings{
		TrustMax: 3,
	}

	got := Trust(account, settings)
	want := 3.0

	if got != want {
		t.Errorf("Expected %f, got %f", want, got)
	}
}

// Test 4: Trust must not go below 0.25
func TestTrust_Floor(t *testing.T) {
	account := Account{
		Removed: 10,
	}
	settings := Settings{}

	got := Trust(account, settings)
	want := 0.25

	if got != want {
		t.Errorf("Expected %f, got %f", want, got)
	}
}
