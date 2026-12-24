package lab

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDecisions(t *testing.T) {
	b, e := os.ReadFile("fixtures/cases.json")
	if e != nil {
		t.Fatal(e)
	}
	var rows []struct {
		Name  string
		Input Input
		Want  string
	}
	if e = json.Unmarshal(b, &rows); e != nil || len(rows) < 13 {
		t.Fatalf("Incomplete fixture: %v", e)
	}
	for _, c := range rows {
		t.Run(c.Name, func(t *testing.T) {
			got := Decide(c.Input)
			t.Logf("expected %q got %q", c.Want, got)
			if got != c.Want {
				t.Fail()
			}
		})
	}
}
