package github

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func server(t *testing.T, routes map[string]string) *Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := routes[r.Method+" "+r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	c := New()
	c.Base = srv.URL
	return c
}

func TestLastPushUsesNewestRepoButNotTheProfileRepo(t *testing.T) {
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }
	repos := []Repo{
		{Name: "resume", PushedAt: day(1)},
		{Name: "SaDaGoPia", PushedAt: day(9)},
		{Name: "AnalogWarmth", PushedAt: day(2)},
	}
	if got := LastPush("SaDaGoPia", repos); got != "AnalogWarmth" {
		t.Fatalf("LastPush = %q, want AnalogWarmth", got)
	}
	if got := LastPush("u", nil); got != "" {
		t.Fatalf("no repos should give \"\", got %q", got)
	}
}

func TestUserStatsReturnsOwnReposWithPushDates(t *testing.T) {
	c := server(t, map[string]string{
		"GET /users/u":        `{"public_repos":3,"followers":7}`,
		"GET /users/u/repos":  `[{"name":"b","fork":false,"stargazers_count":2,"pushed_at":"2026-12-02T10:00:00Z"},{"name":"f","fork":true,"stargazers_count":1},{"name":"a","stargazers_count":3,"pushed_at":"2026-11-01T10:00:00Z"}]`,
		"GET /search/commits": `{"total_count":42}`,
	})
	s, repos, err := c.UserStats("u", "")
	if err != nil {
		t.Fatal(err)
	}
	if s.Repos != 3 || s.Followers != 7 || s.Stars != 6 || s.Commits != 42 {
		t.Fatalf("stats = %+v", s)
	}
	if len(repos) != 2 || repos[0].Name != "a" || repos[1].Name != "b" || repos[1].PushedAt.Day() != 2 {
		t.Fatalf("repos = %+v (forks excluded, sorted by name)", repos)
	}
}

func TestRetriesTransientErrorsOnly(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.URL.Path == "/users/flaky" && calls < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		if r.URL.Path == "/users/missing" {
			http.NotFound(w, r)
			return
		}
		w.Write([]byte(`{"followers":1}`))
	}))
	defer srv.Close()
	c := New()
	c.Base = srv.URL
	c.Backoff = []time.Duration{0, 0}

	var out map[string]int
	if err := c.get("/users/flaky", "", &out); err != nil || calls != 3 {
		t.Fatalf("flaky: err=%v calls=%d, want success on the 3rd call", err, calls)
	}
	calls = 0
	if err := c.get("/users/missing", "", &out); err == nil || calls != 1 {
		t.Fatalf("404: err=%v calls=%d, want one call and an error", err, calls)
	}
}

func TestLanguagesSumsAcrossRepos(t *testing.T) {
	c := server(t, map[string]string{
		"GET /repos/u/a/languages": `{"Go":100,"Shell":5}`,
		"GET /repos/u/b/languages": `{"Go":50,"Dart":20}`,
	})
	got, err := c.Languages("u", []Repo{{Name: "a"}, {Name: "b"}}, "")
	if err != nil || got["Go"] != 150 || got["Dart"] != 20 || got["Shell"] != 5 {
		t.Fatalf("Languages = %v, %v", got, err)
	}
}

func TestCalendarComputesSundayStartFromPartialFirstWeek(t *testing.T) {
	// The first reported day is Wednesday 2025-12-03 (weekday 3), so
	// calendar[0][0] is Sunday 2025-11-30.
	c := server(t, map[string]string{
		"POST /graphql": `{"data":{"user":{"contributionsCollection":{"contributionCalendar":{"weeks":[
			{"contributionDays":[{"date":"2025-12-03","weekday":3,"contributionCount":2},{"date":"2025-12-04","weekday":4,"contributionCount":0}]},
			{"contributionDays":[{"date":"2025-12-07","weekday":0,"contributionCount":5}]}]}}}}}`,
	})
	cal, start, err := c.Calendar("u", "tok")
	if err != nil {
		t.Fatal(err)
	}
	if got := start.Format("2006-01-02"); got != "2025-11-30" {
		t.Fatalf("start = %s, want 2025-11-30", got)
	}
	if cal[0][0] != -1 || cal[0][3] != 2 || cal[1][0] != 5 || cal[1][1] != -1 {
		t.Fatalf("calendar = %v", cal)
	}
}

func TestCalendarReportsGraphQLErrors(t *testing.T) {
	c := server(t, map[string]string{"POST /graphql": `{"errors":[{"message":"bad token"}]}`})
	if _, _, err := c.Calendar("u", "tok"); err == nil {
		t.Fatal("expected an error")
	}
}
