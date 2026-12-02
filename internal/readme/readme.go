// Package readme fills {{PLACEHOLDER}} templates with profile data.
package readme

import (
	"strconv"
	"strings"
)

// Profile holds the contact details that appear in the templates.
type Profile struct {
	Username        string
	LinkedInHandle  string
	InstagramHandle string
	Email           string
}

// UserStats are the GitHub account numbers shown in the terminal.
type UserStats struct {
	Repos     int `json:"REPOS"`
	Followers int `json:"FOLLOWERS"`
	Stars     int `json:"STARS"`
	Commits   int `json:"COMMITS"`
}

// Fill replaces every placeholder in tpl.
func Fill(tpl string, p Profile, s UserStats, date string) string {
	return strings.NewReplacer(
		"{{USERNAME}}", p.Username,
		"{{DATE}}", date,
		"{{REPOS}}", Thousands(s.Repos),
		"{{STARS}}", Thousands(s.Stars),
		"{{COMMITS}}", Thousands(s.Commits),
		"{{FOLLOWERS}}", Thousands(s.Followers),
		"{{LINKEDIN_HANDLE}}", p.LinkedInHandle,
		"{{INSTAGRAM_HANDLE}}", p.InstagramHandle,
		"{{LINKEDIN_URL}}", "https://www.linkedin.com/in/"+p.LinkedInHandle+"/",
		"{{INSTAGRAM_URL}}", "https://www.instagram.com/"+p.InstagramHandle,
		"{{EMAIL}}", p.Email,
	).Replace(tpl)
}

// Thousands formats n with comma separators: 1234567 -> "1,234,567".
func Thousands(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	var b strings.Builder
	for i, r := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}
