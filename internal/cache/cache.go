// Package cache keeps the last published payload and its timestamp, so a run
// whose data has not changed reuses the old date, produces byte-identical
// files, and the workflow has nothing to commit.
package cache

import (
	"encoding/json"
	"os"
	"reflect"
	"time"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
	"github.com/SaDaGoPia/SaDaGoPia/internal/readme"
)

// Payload is every input that shapes the generated files. The month is in it
// because the city's sky changes with the season.
type Payload struct {
	Stats     readme.UserStats  `json:"stats"`
	Calendar  calendar.Calendar `json:"calendar"`
	Start     string            `json:"start"`
	Languages map[string]int    `json:"languages"`
	LastPush  string            `json:"last_push"`
	Month     int               `json:"month"`
}

type file struct {
	Date    string  `json:"date"`
	Payload Payload `json:"payload"`
}

// ResolveDate returns the cached date if payload is unchanged; otherwise it
// stamps now (UTC) and rewrites the cache file.
func ResolveDate(path string, p Payload, now time.Time) (string, error) {
	if raw, err := os.ReadFile(path); err == nil {
		var f file
		if json.Unmarshal(raw, &f) == nil && f.Date != "" && reflect.DeepEqual(f.Payload, p) {
			return f.Date, nil
		}
	}
	date := now.UTC().Format("2006-01-02 15:04 UTC")
	out, err := json.Marshal(file{Date: date, Payload: p})
	if err != nil {
		return "", err
	}
	return date, os.WriteFile(path, append(out, '\n'), 0o644)
}

// Load returns the last published payload, if there is a readable one.
func Load(path string) (Payload, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Payload{}, false
	}
	var f file
	if json.Unmarshal(raw, &f) != nil || f.Date == "" {
		return Payload{}, false
	}
	return f.Payload, true
}
