// Command profile regenerates README.md and the SVG cards in assets/ from
// live GitHub data. It runs from .github/workflows/update.yml.
//
// Environment:
//
//	GITHUB_USERNAME  profile owner (falls back to GITHUB_ACTOR)
//	GITHUB_TOKEN     REST calls (repos, stars, languages, events, commit search)
//	CONTRIB_TOKEN    classic PAT with read:user, for the contribution calendar
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/SaDaGoPia/SaDaGoPia/internal/cache"
	"github.com/SaDaGoPia/SaDaGoPia/internal/github"
	"github.com/SaDaGoPia/SaDaGoPia/internal/isocity"
	"github.com/SaDaGoPia/SaDaGoPia/internal/ledcards"
	"github.com/SaDaGoPia/SaDaGoPia/internal/readme"
	"github.com/SaDaGoPia/SaDaGoPia/templates"
)

var profile = readme.Profile{
	LinkedInHandle:  "samuel-gomez-piamba",
	InstagramHandle: "sd_gomezp",
	Email:           "sgdotdev@gmail.com",
}

const cachePath = ".stats_cache.json"

// about scrolls on the LED ticker after the last push.
var about = []string{
	"SOFTWARE DEVELOPMENT TECHNOLOGIST - GRADUATED!",
	"FULL-STACK",
	"CLOUD",
	"CROSS-PLATFORM",
	"COLOMBIA > FINLAND",
	"EXCHANGE @ TAMK",
	"BUILT IN GO",
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	user := os.Getenv("GITHUB_USERNAME")
	if user == "" {
		user = os.Getenv("GITHUB_ACTOR")
	}
	if user == "" {
		return fmt.Errorf("missing GITHUB_USERNAME (or GITHUB_ACTOR)")
	}
	contribToken := os.Getenv("CONTRIB_TOKEN")
	if contribToken == "" {
		return fmt.Errorf("missing CONTRIB_TOKEN (classic PAT with read:user scope, needed for the contribution calendar)")
	}
	token := os.Getenv("GITHUB_TOKEN")

	gh := github.New()
	stats, repos, err := gh.UserStats(user, token)
	if err != nil {
		return err
	}
	cal, start, err := gh.Calendar(user, contribToken)
	if err != nil {
		return err
	}
	lastPush := github.LastPush(user, repos)

	// Languages cost one call per repo; if GitHub hiccups there, keep the
	// last published numbers rather than failing the whole update.
	langs, err := gh.Languages(user, repos, token)
	if err != nil {
		prev, ok := cache.Load(cachePath)
		if !ok {
			return err
		}
		fmt.Fprintln(os.Stderr, "warning: languages unavailable, reusing the last published ones:", err)
		langs = prev.Languages
	}

	now := time.Now().UTC()
	date, err := cache.ResolveDate(cachePath, cache.Payload{
		Stats: stats, Calendar: cal, Start: start.Format("2006-01-02"),
		Languages: langs, LastPush: lastPush, Month: int(now.Month()),
	}, now)
	if err != nil {
		return err
	}

	ticker := about
	if lastPush != "" {
		ticker = append([]string{"LAST PUSH > " + strings.ToUpper(lastPush)}, about...)
	}

	p := profile
	p.Username = user
	files := map[string]string{
		"README.md":           readme.Fill(templates.Readme(), p, stats, date),
		"assets/iso-city.svg": isocity.Render(isocity.Input{Calendar: cal, Handle: user, Month: now.Month()}),
		"assets/led-cards.svg": ledcards.Render(ledcards.Input{
			Stats: stats, Calendar: cal, Start: start, Languages: langs, Ticker: ticker,
		}),
	}
	for path, content := range files {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return err
		}
	}
	fmt.Println("README.md and assets/*.svg updated")
	return nil
}
