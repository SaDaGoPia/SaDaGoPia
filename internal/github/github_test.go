package github

import (
	"net/http"
	"net/http/httptest"
	"testing"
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

func TestLastPushSkipsProfileRepoAndOtherEvents(t *testing.T) {
	c := server(t, map[string]string{
		"GET /users/SaDaGoPia/events/public": `[
			{"type":"WatchEvent","repo":{"name":"x/starred"}},
			{"type":"PushEvent","repo":{"name":"SaDaGoPia/SaDaGoPia"}},
			{"type":"PushEvent","repo":{"name":"SaDaGoPia/cool-app"}}]`,
	})
	got, err := c.LastPush("SaDaGoPia", "")
	if err != nil || got != "cool-app" {
		t.Fatalf("LastPush = %q, %v; want cool-app", got, err)
	}
}

func TestLanguagesSumsAcrossRepos(t *testing.T) {
	c := server(t, map[string]string{
		"GET /repos/u/a/languages": `{"Go":100,"Shell":5}`,
		"GET /repos/u/b/languages": `{"Go":50,"Dart":20}`,
	})
	got, err := c.Languages("u", []string{"a", "b"}, "")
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
