package isocity

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
)

func fixture(t *testing.T) Input {
	t.Helper()
	raw, err := os.ReadFile("../eye/testdata/counts.json")
	if err != nil {
		t.Fatal(err)
	}
	var counts [][]int
	if err := json.Unmarshal(raw, &counts); err != nil {
		t.Fatal(err)
	}
	return Input{Calendar: calendar.Calendar(counts), Stars: 5, Commits: 209, Handle: "SaDaGoPia"}
}

func TestLevels(t *testing.T) {
	cases := []struct{ n, max, want int }{
		{0, 10, 0}, {-1, 10, 0}, {5, 0, 0}, {10, 10, maxLevels}, {1, 1000, 1}, {1, 4, maxLevels / 2},
	}
	for _, c := range cases {
		if got := Levels(c.n, c.max); got != c.want {
			t.Errorf("Levels(%d,%d) = %d, want %d", c.n, c.max, got, c.want)
		}
	}
}

func TestRenderIsWellFormedAndDeterministic(t *testing.T) {
	in := fixture(t)
	a, b := Render(in), Render(in)
	if a != b {
		t.Fatal("Render is not deterministic")
	}
	dec := xml.NewDecoder(strings.NewReader(a))
	for {
		if _, err := dec.Token(); err == io.EOF {
			break
		} else if err != nil {
			t.Fatalf("SVG is not well-formed XML: %v", err)
		}
	}
	// GitHub proxies README images through camo; keep the card light.
	if len(a) > 400_000 {
		t.Fatalf("SVG is %d bytes, want <= 400000", len(a))
	}
}

func TestRenderEmptyCalendar(t *testing.T) {
	out := Render(Input{Calendar: calendar.Calendar{{0, 0, 0, 0, 0, 0, 0}}, Handle: "x"})
	if !strings.HasPrefix(out, "<svg") || strings.Contains(out, "NaN") {
		t.Fatal("empty calendar should still render a valid card")
	}
}

func TestTextDotsSkipsUnknownRunes(t *testing.T) {
	if n := len(textDots("~", 0, 0, 1)); n != 0 {
		t.Fatalf("unknown rune drew %d dots", n)
	}
	if n := len(textDots("i", 0, 0, 1)); n != len(textDots("I", 0, 0, 1)) || n == 0 {
		t.Fatal("lower-case should render as upper-case")
	}
}
