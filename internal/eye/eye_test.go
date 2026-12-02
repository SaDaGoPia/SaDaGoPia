package eye

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
)

// TestRenderMatchesPythonGolden checks the Go port against the output the
// original contribution_eye.py produced for testdata/counts.json.
func TestRenderMatchesPythonGolden(t *testing.T) {
	raw, err := os.ReadFile("testdata/counts.json")
	if err != nil {
		t.Fatal(err)
	}
	var counts [][]int
	if err := json.Unmarshal(raw, &counts); err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/golden.svg")
	if err != nil {
		t.Fatal(err)
	}

	got := Render(calendar.Calendar(counts).LevelColors(), len(counts), 7)
	if got != string(want) {
		for i := 0; i < len(got) && i < len(want); i++ {
			if got[i] != want[i] {
				lo, hi := max(0, i-80), min(len(got), i+80)
				t.Fatalf("output differs from golden at byte %d:\n got: %q\nwant: %q", i, got[lo:hi], string(want[lo:min(len(want), hi)]))
			}
		}
		t.Fatalf("length differs: got %d want %d", len(got), len(want))
	}
}
