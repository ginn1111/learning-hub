package lab

import (
	"encoding/json"
	"os"
	"testing"
)

func seed(t *testing.T) *Family {
	t.Helper()
	b, err := os.ReadFile("fixtures/family.json")
	if err != nil {
		t.Fatal(err)
	}
	f := new(Family)
	if err = json.Unmarshal(b, f); err != nil {
		t.Fatal(err)
	}
	return f
}

func expect(t *testing.T, label string, want, got any) {
	t.Helper()
	if want != got {
		t.Errorf("%s expected %v, got %v", label, want, got)
	} else {
		t.Logf("%s expected %v, got %v", label, want, got)
	}
}

func TestRotation(t *testing.T) {
	f := seed(t)
	expect(t, "other client", 0, f.Rotate("other", 41, 90))
	expect(t, "unknown ID", 0, f.Rotate("demo", 17, 90))
	expect(t, "first rotation", 42, f.Rotate("demo", 41, 90))
	expect(t, "spent record", true, f.Spent[41])
	expect(t, "other client presents spent ID", 0, f.Rotate("other", 41, 91))
	expect(t, "second rotation", 43, f.Rotate("demo", 42, 92))
	expect(t, "old ancestor", 0, f.Rotate("demo", 41, 93))
	expect(t, "family revoked", true, f.Revoked)
	expect(t, "descendant blocked", 0, f.Rotate("demo", 43, 94))
	expect(t, "unrelated family", 42, seed(t).Rotate("demo", 41, 95))
	expect(t, "expiry boundary", 0, seed(t).Rotate("demo", 41, 100))
}
func TestConcurrentRotation(t *testing.T) {
	f := seed(t)
	start := make(chan struct{})
	results := make(chan int, 2)
	for i := 0; i < 2; i++ {
		go func() { <-start; results <- f.Rotate("demo", 41, 98) }()
	}
	close(start)
	a, b := <-results, <-results
	if a > b {
		a, b = b, a
	}
	expect(t, "rejected request", 0, a)
	expect(t, "accepted request", 42, b)
	expect(t, "replay committed", true, f.Revoked)
	expect(t, "winner cannot refresh again", 0, f.Rotate("demo", 42, 99))
}
