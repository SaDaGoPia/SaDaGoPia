package cache

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
	"github.com/SaDaGoPia/SaDaGoPia/internal/readme"
)

func TestResolveDateReusesDateWhenUnchanged(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	p := Payload{Stats: readme.UserStats{Repos: 1, Stars: 2}, Calendar: calendar.Calendar{{0, 1, 2, 3, 4, 5, 6}}}
	t1 := time.Date(2026, 12, 1, 6, 28, 0, 0, time.UTC)

	d1, err := ResolveDate(path, p, t1)
	if err != nil || d1 != "2026-12-01 06:28 UTC" {
		t.Fatalf("first run: %q %v", d1, err)
	}
	d2, _ := ResolveDate(path, p, t1.Add(time.Hour))
	if d2 != d1 {
		t.Fatalf("unchanged payload should keep date, got %q", d2)
	}
	p.Stats.Stars = 3
	d3, _ := ResolveDate(path, p, t1.Add(2*time.Hour))
	if d3 != "2026-12-01 08:28 UTC" {
		t.Fatalf("changed payload should restamp, got %q", d3)
	}
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	if _, ok := Load(path); ok {
		t.Fatal("missing file should not load")
	}
	p := Payload{LastPush: "x", Languages: map[string]int{"Go": 1}}
	if _, err := ResolveDate(path, p, time.Now()); err != nil {
		t.Fatal(err)
	}
	got, ok := Load(path)
	if !ok || got.LastPush != "x" || got.Languages["Go"] != 1 {
		t.Fatalf("Load = %+v, %v", got, ok)
	}
}
