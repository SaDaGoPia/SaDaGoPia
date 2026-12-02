// Package github fetches the profile numbers and the contribution calendar.
package github

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
	"github.com/SaDaGoPia/SaDaGoPia/internal/readme"
)

const api = "https://api.github.com"

// Client talks to the GitHub REST and GraphQL APIs.
type Client struct {
	HTTP *http.Client
	Base string
	// Backoff is the wait before each retry of a transient failure.
	Backoff []time.Duration
}

func New() *Client {
	return &Client{
		HTTP:    &http.Client{Timeout: 30 * time.Second},
		Base:    api,
		Backoff: []time.Duration{2 * time.Second, 5 * time.Second},
	}
}

// retryable marks failures worth trying again: network errors, rate limits
// and GitHub's own 5xx hiccups.
type retryable struct{ err error }

func (r retryable) Error() string { return r.err.Error() }

func (c *Client) do(method, path, token, accept string, body []byte, out any) error {
	err := c.once(method, path, token, accept, body, out)
	for _, wait := range c.Backoff {
		var r retryable
		if !errors.As(err, &r) {
			break
		}
		time.Sleep(wait)
		err = c.once(method, path, token, accept, body, out)
	}
	var r retryable
	if errors.As(err, &r) {
		return r.err
	}
	return err
}

func (c *Client) once(method, path, token, accept string, body []byte, out any) error {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, c.Base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "profile-readme-updater")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return retryable{err}
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return retryable{err}
	}
	if resp.StatusCode >= 300 {
		err := fmt.Errorf("GitHub API error (%d) %s: %s", resp.StatusCode, path, data)
		if resp.StatusCode >= 500 || resp.StatusCode == http.StatusTooManyRequests {
			return retryable{err}
		}
		return err
	}
	return json.Unmarshal(data, out)
}

func (c *Client) get(path, token string, out any) error {
	return c.do(http.MethodGet, path, token, "application/vnd.github+json", nil, out)
}

// Repo is one of the user's own (non-fork) public repositories.
type Repo struct {
	Name     string
	PushedAt time.Time
}

// UserStats gathers public repos, followers, total stars and commit count.
// It also returns the user's own (non-fork) public repositories.
func (c *Client) UserStats(user, token string) (readme.UserStats, []Repo, error) {
	var s readme.UserStats
	var own []Repo
	var u struct {
		PublicRepos int `json:"public_repos"`
		Followers   int `json:"followers"`
	}
	if err := c.get("/users/"+url.PathEscape(user), token, &u); err != nil {
		return s, nil, err
	}
	s.Repos, s.Followers = u.PublicRepos, u.Followers

	for page := 1; ; page++ {
		var repos []struct {
			Name     string    `json:"name"`
			Fork     bool      `json:"fork"`
			Stars    int       `json:"stargazers_count"`
			PushedAt time.Time `json:"pushed_at"`
		}
		q := url.Values{"per_page": {"100"}, "page": {fmt.Sprint(page)}, "type": {"owner"}, "sort": {"updated"}}
		if err := c.get("/users/"+url.PathEscape(user)+"/repos?"+q.Encode(), token, &repos); err != nil {
			return s, nil, err
		}
		for _, r := range repos {
			s.Stars += r.Stars
			if !r.Fork {
				own = append(own, Repo{Name: r.Name, PushedAt: r.PushedAt})
			}
		}
		if len(repos) < 100 {
			break
		}
	}

	var commits struct {
		Total int `json:"total_count"`
	}
	q := url.Values{"q": {"author:" + user}, "per_page": {"1"}}
	if err := c.do(http.MethodGet, "/search/commits?"+q.Encode(), token, "application/vnd.github.cloak-preview+json", nil, &commits); err != nil {
		return s, nil, err
	}
	s.Commits = commits.Total
	sort.Slice(own, func(i, j int) bool { return own[i].Name < own[j].Name })
	return s, own, nil
}

// Languages sums the bytes of code per language across repos.
func (c *Client) Languages(user string, repos []Repo, token string) (map[string]int, error) {
	total := map[string]int{}
	for _, repo := range repos {
		r := repo.Name
		var langs map[string]int
		if err := c.get("/repos/"+url.PathEscape(user)+"/"+url.PathEscape(r)+"/languages", token, &langs); err != nil {
			return nil, err
		}
		for name, n := range langs {
			total[name] += n
		}
	}
	return total, nil
}

// LastPush returns the repository the user pushed to most recently, ignoring
// the profile repository (the bot pushes there all the time). It reads each
// repo's pushed_at rather than the events feed, which misses commits pushed
// while a repository was still private. It returns "" for no repos.
func LastPush(user string, repos []Repo) string {
	var best Repo
	for _, r := range repos {
		if strings.EqualFold(r.Name, user) {
			continue
		}
		if r.PushedAt.After(best.PushedAt) {
			best = r
		}
	}
	return best.Name
}

const calendarQuery = `query($login: String!) {
  user(login: $login) {
    contributionsCollection {
      contributionCalendar {
        weeks { contributionDays { date weekday contributionCount } }
      }
    }
  }
}`

// Calendar fetches the day-by-day contribution counts and the date of
// calendar[0][0] (a Sunday). This needs a token with read:user scope; the
// workflow's default GITHUB_TOKEN cannot run the query.
func (c *Client) Calendar(user, token string) (calendar.Calendar, time.Time, error) {
	body, _ := json.Marshal(map[string]any{"query": calendarQuery, "variables": map[string]string{"login": user}})
	var resp struct {
		Data struct {
			User struct {
				ContributionsCollection struct {
					ContributionCalendar struct {
						Weeks []struct {
							ContributionDays []struct {
								Date    string `json:"date"`
								Weekday int    `json:"weekday"`
								Count   int    `json:"contributionCount"`
							} `json:"contributionDays"`
						} `json:"weeks"`
					} `json:"contributionCalendar"`
				} `json:"contributionsCollection"`
			} `json:"user"`
		} `json:"data"`
		Errors json.RawMessage `json:"errors"`
	}
	if err := c.do(http.MethodPost, "/graphql", token, "application/json", body, &resp); err != nil {
		return nil, time.Time{}, err
	}
	if len(resp.Errors) > 0 && string(resp.Errors) != "null" {
		return nil, time.Time{}, fmt.Errorf("GitHub GraphQL error: %s", resp.Errors)
	}

	weeks := resp.Data.User.ContributionsCollection.ContributionCalendar.Weeks
	cal := make(calendar.Calendar, len(weeks))
	var start time.Time
	for w, week := range weeks {
		cal[w] = []int{calendar.Missing, calendar.Missing, calendar.Missing, calendar.Missing, calendar.Missing, calendar.Missing, calendar.Missing}
		for _, d := range week.ContributionDays {
			if d.Weekday < 0 || d.Weekday > 6 {
				continue
			}
			cal[w][d.Weekday] = d.Count
			if start.IsZero() {
				day, err := time.Parse("2006-01-02", d.Date)
				if err != nil {
					return nil, time.Time{}, fmt.Errorf("bad contribution date %q: %w", d.Date, err)
				}
				start = day.AddDate(0, 0, -(w*7 + d.Weekday))
			}
		}
	}
	return cal, start, nil
}
