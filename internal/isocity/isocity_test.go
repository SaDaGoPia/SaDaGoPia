package isocity

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"os"
	"strings"
	"testing"
	"time"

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
	return Input{Calendar: calendar.Calendar(counts), Handle: "SaDaGoPia"}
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

func TestSeason(t *testing.T) {
	want := map[time.Month]string{time.December: "winter", time.January: "winter", time.February: "winter",
		time.March: "", time.June: "summer", time.August: "summer", time.October: "", 0: ""}
	for m, w := range want {
		if got := Season(m); got != w {
			t.Errorf("Season(%v) = %q, want %q", m, got, w)
		}
	}
}

func TestSeasonalExtras(t *testing.T) {
	in := fixture(t)
	for m, marker := range map[time.Month]string{time.January: `class="sn`, time.July: `class="sun"`} {
		in.Month = m
		out := Render(in)
		if !strings.Contains(out, marker) {
			t.Errorf("%v: missing %s", m, marker)
		}
		dec := xml.NewDecoder(strings.NewReader(out))
		for {
			if _, err := dec.Token(); err == io.EOF {
				break
			} else if err != nil {
				t.Fatalf("%v: SVG is not well-formed: %v", m, err)
			}
		}
	}
	in.Month = time.April
	if out := Render(in); strings.Contains(out, `class="sn`) || strings.Contains(out, `class="sun"`) {
		t.Error("spring should have neither snow nor midnight sun")
	}
}
