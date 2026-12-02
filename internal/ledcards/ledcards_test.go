package ledcards

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
	"github.com/SaDaGoPia/SaDaGoPia/internal/readme"
)

func fixture() Input {
	cal := make(calendar.Calendar, 53)
	for w := range cal {
		cal[w] = make([]int, 7)
		for d := range cal[w] {
			cal[w][d] = (w*7 + d) * 37 % 11
			if (w+d)%4 == 0 {
				cal[w][d] = 0
			}
		}
	}
	return Input{
		Stats:     readme.UserStats{Repos: 16, Followers: 3, Stars: 5, Commits: 235},
		Calendar:  cal,
		Start:     time.Date(2025, 11, 30, 0, 0, 0, 0, time.UTC),
		Languages: map[string]int{"Go": 5000, "Python": 3000, "JavaScript": 1500, "Dart": 400, "Shell": 100},
		Ticker:    []string{"LAST PUSH > SADAGOPIA", "FULL-STACK"},
	}
}

func wellFormed(t *testing.T, svg string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(svg))
	for {
		if _, err := dec.Token(); err == io.EOF {
			return
		} else if err != nil {
			t.Fatalf("SVG is not well-formed XML: %v", err)
		}
	}
}

func TestRenderIsWellFormedDeterministicAndLight(t *testing.T) {
	a, b := Render(fixture()), Render(fixture())
	if a != b {
		t.Fatal("Render is not deterministic")
	}
	wellFormed(t, a)
	if len(a) > 400_000 {
		t.Fatalf("SVG is %d bytes, want <= 400000", len(a))
	}
}

func TestRenderWithNoData(t *testing.T) {
	out := Render(Input{Calendar: calendar.Calendar{{0, 0, 0, 0, 0, 0, 0}}})
	wellFormed(t, out)
	if strings.Contains(out, "NaN") || strings.Contains(out, "Inf") {
		t.Fatal("empty input produced NaN/Inf coordinates")
	}
}

func TestTopLanguages(t *testing.T) {
	names, pcts := TopLanguages(map[string]int{"Go": 600, "Python": 300, "Dart": 100, "C": 0, "Zig": 100}, 3)
	if strings.Join(names, ",") != "Go,Python,Dart" {
		t.Fatalf("names = %v (ties break alphabetically, zero bytes dropped)", names)
	}
	if pcts[0] != 55 || pcts[1] != 27 || pcts[2] != 9 {
		t.Fatalf("pcts = %v, want shares of the full total [55 27 9]", pcts)
	}
}

func TestFitPitchShrinksLongValues(t *testing.T) {
	if p := fitPitch("12", 11, 300); p != 11 {
		t.Fatalf("short value should keep pitch, got %v", p)
	}
	if p := fitPitch("123456", 11, 300); p >= 11 {
		t.Fatalf("long value should shrink, got %v", p)
	}
}
