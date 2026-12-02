// Command profile regenerates README.md and the SVG cards in assets/ from
// live GitHub data. It runs hourly from .github/workflows/update.yml.
//
// Environment:
//
//	GITHUB_USERNAME  profile owner (falls back to GITHUB_ACTOR)
//	GITHUB_TOKEN     REST calls (repos, stars, commit search)
//	CONTRIB_TOKEN    classic PAT with read:user, for the contribution calendar
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/SaDaGoPia/SaDaGoPia/internal/cache"
	"github.com/SaDaGoPia/SaDaGoPia/internal/eye"
	"github.com/SaDaGoPia/SaDaGoPia/internal/github"
	"github.com/SaDaGoPia/SaDaGoPia/internal/isocity"
	"github.com/SaDaGoPia/SaDaGoPia/internal/readme"
	"github.com/SaDaGoPia/SaDaGoPia/templates"
)

var profile = readme.Profile{
	LinkedInHandle:  "samuel-gomez-piamba",
	InstagramHandle: "sd_gomezp",
	Email:           "sgdotdev@gmail.com",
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

	gh := github.New()
	stats, err := gh.UserStats(user, os.Getenv("GITHUB_TOKEN"))
	if err != nil {
		return err
	}
	cal, err := gh.Calendar(user, contribToken)
	if err != nil {
		return err
	}

	date, err := cache.ResolveDate(".stats_cache.json", cache.Payload{Stats: stats, Calendar: cal}, time.Now())
	if err != nil {
		return err
	}

	p := profile
	p.Username = user
	files := map[string]string{
		"README.md":                   readme.Fill(templates.Readme(), p, stats, date),
		"assets/terminal.svg":         readme.Fill(templates.Terminal(), p, stats, date),
		"assets/contribution-eye.svg": eye.Render(cal.LevelColors(), len(cal), 7),
		"assets/iso-city.svg": isocity.Render(isocity.Input{
			Calendar: cal, Stars: stats.Stars, Commits: stats.Commits, Handle: user,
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
