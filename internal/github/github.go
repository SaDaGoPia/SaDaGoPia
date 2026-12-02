// Package github fetches the profile numbers and the contribution calendar.
package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/SaDaGoPia/SaDaGoPia/internal/calendar"
	"github.com/SaDaGoPia/SaDaGoPia/internal/readme"
)

const api = "https://api.github.com"

// Client talks to the GitHub REST and GraphQL APIs.
type Client struct {
	HTTP *http.Client
	Base string
}

func New() *Client {
	return &Client{HTTP: &http.Client{Timeout: 30 * time.Second}, Base: api}
}

func (c *Client) do(method, path, token, accept string, body []byte, out any) error {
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
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("GitHub API error (%d) %s: %s", resp.StatusCode, path, data)
	}
	return json.Unmarshal(data, out)
}

func (c *Client) get(path, token string, out any) error {
	return c.do(http.MethodGet, path, token, "application/vnd.github+json", nil, out)
}

// UserStats gathers public repos, followers, total stars and commit count.
func (c *Client) UserStats(user, token string) (readme.UserStats, error) {
	var s readme.UserStats
	var u struct {
		PublicRepos int `json:"public_repos"`
		Followers   int `json:"followers"`
	}
	if err := c.get("/users/"+url.PathEscape(user), token, &u); err != nil {
		return s, err
	}
	s.Repos, s.Followers = u.PublicRepos, u.Followers

	for page := 1; ; page++ {
		var repos []struct {
			Stars int `json:"stargazers_count"`
		}
		q := url.Values{"per_page": {"100"}, "page": {fmt.Sprint(page)}, "type": {"owner"}, "sort": {"updated"}}
		if err := c.get("/users/"+url.PathEscape(user)+"/repos?"+q.Encode(), token, &repos); err != nil {
			return s, err
		}
		for _, r := range repos {
			s.Stars += r.Stars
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
		return s, err
	}
	s.Commits = commits.Total
	return s, nil
}

const calendarQuery = `query($login: String!) {
  user(login: $login) {
    contributionsCollection {
      contributionCalendar {
        weeks { contributionDays { weekday contributionCount } }
      }
    }
  }
}`

// Calendar fetches the day-by-day contribution counts. This needs a token with
// read:user scope; the workflow's default GITHUB_TOKEN cannot run the query.
func (c *Client) Calendar(user, token string) (calendar.Calendar, error) {
	body, _ := json.Marshal(map[string]any{"query": calendarQuery, "variables": map[string]string{"login": user}})
	var resp struct {
		Data struct {
			User struct {
				ContributionsCollection struct {
					ContributionCalendar struct {
						Weeks []struct {
							ContributionDays []struct {
								Weekday int `json:"weekday"`
								Count   int `json:"contributionCount"`
							} `json:"contributionDays"`
						} `json:"weeks"`
					} `json:"contributionCalendar"`
				} `json:"contributionsCollection"`
			} `json:"user"`
		} `json:"data"`
		Errors json.RawMessage `json:"errors"`
	}
	if err := c.do(http.MethodPost, "/graphql", token, "application/json", body, &resp); err != nil {
		return nil, err
	}
	if len(resp.Errors) > 0 && string(resp.Errors) != "null" {
		return nil, fmt.Errorf("GitHub GraphQL error: %s", resp.Errors)
	}

	weeks := resp.Data.User.ContributionsCollection.ContributionCalendar.Weeks
	cal := make(calendar.Calendar, len(weeks))
	for w, week := range weeks {
		cal[w] = []int{calendar.Missing, calendar.Missing, calendar.Missing, calendar.Missing, calendar.Missing, calendar.Missing, calendar.Missing}
		for _, d := range week.ContributionDays {
			if d.Weekday >= 0 && d.Weekday < 7 {
				cal[w][d.Weekday] = d.Count
			}
		}
	}
	return cal, nil
}
