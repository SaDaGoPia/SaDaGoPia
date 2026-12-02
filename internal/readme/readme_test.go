package readme

import (
	"encoding/xml"
	"flag"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/SaDaGoPia/SaDaGoPia/templates"
)

var update = flag.Bool("update", false, "rewrite golden files")

var fixtureProfile = Profile{
	Username:        "SaDaGoPia",
	LinkedInHandle:  "samuel-gomez-piamba",
	InstagramHandle: "sd_gomezp",
	Email:           "sgdotdev@gmail.com",
}

var fixtureStats = UserStats{Repos: 15, Followers: 3, Stars: 1234, Commits: 1234567}

func TestThousands(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 1234567: "1,234,567", -4500: "-4,500"} {
		if got := Thousands(n); got != want {
			t.Errorf("Thousands(%d) = %q, want %q", n, got, want)
		}
	}
}

// The golden files were first produced by the original Python today.py.
func TestFillMatchesGolden(t *testing.T) {
	for name, tpl := range map[string]string{
		"testdata/readme_golden.md":    templates.Readme(),
		"testdata/terminal_golden.svg": templates.Terminal(),
	} {
		got := Fill(tpl, fixtureProfile, fixtureStats, "2026-12-01 06:28 UTC")
		if *update {
			if err := os.WriteFile(name, []byte(got), 0o644); err != nil {
				t.Fatal(err)
			}
			continue
		}
		want, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if got != string(want) {
			t.Errorf("%s: output differs from golden", name)
		}
	}
}

// The terminal is served as an image: one stray "<" makes it a broken icon.
func TestTerminalTemplateIsWellFormedXML(t *testing.T) {
	out := Fill(templates.Terminal(), fixtureProfile, fixtureStats, "2026-12-01 06:28 UTC")
	dec := xml.NewDecoder(strings.NewReader(out))
	for {
		if _, err := dec.Token(); err == io.EOF {
			return
		} else if err != nil {
			t.Fatalf("terminal SVG is not well-formed XML: %v", err)
		}
	}
}
