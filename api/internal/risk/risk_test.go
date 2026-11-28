package risk

import "testing"

func TestScore(t *testing.T) {
	if got := Score(Stats{Clicks: 2, Submits: 1}); got != 75 {
		t.Fatalf("got %d want 75", got)
	}
	if got := Score(Stats{Reports: 3}); got != 0 {
		t.Fatalf("score must not go below 0, got %d", got)
	}
	if got := Score(Stats{Clicks: 9}); got != 100 {
		t.Fatalf("score must cap at 100, got %d", got)
	}
	if Level(75) != "high" || Level(30) != "medium" || Level(5) != "low" {
		t.Fatal("unexpected level")
	}
}
