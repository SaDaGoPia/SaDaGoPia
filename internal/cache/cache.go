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

type Payload struct {
	Stats    readme.UserStats  `json:"stats"`
	Calendar calendar.Calendar `json:"calendar"`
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
