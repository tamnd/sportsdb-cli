package sportsdb_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/tamnd/sportsdb-cli/sportsdb"
)

// newTestClient creates a Client pointing at a test server. Rate is 0 for speed.
func newTestClient(t *testing.T, handler http.HandlerFunc) (*sportsdb.Client, func()) {
	t.Helper()
	srv := httptest.NewServer(handler)
	cfg := sportsdb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	return sportsdb.NewClient(cfg), srv.Close
}

func serveJSON(t *testing.T, v any) http.HandlerFunc {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}
}

// --- fixtures ---

var teamsFixture = map[string]any{
	"teams": []any{
		map[string]any{
			"idTeam":           "133604",
			"strTeam":          "Arsenal",
			"strSport":         "Soccer",
			"strLeague":        "English Premier League",
			"intFormedYear":    "1892",
			"strCountry":       "England",
			"strDescriptionEN": "Arsenal FC is a professional football club based in North London.",
		},
	},
}

var playersFixture = map[string]any{
	"player": []any{
		map[string]any{
			"idPlayer":       "34145937",
			"strPlayer":      "Lionel Messi",
			"strTeam":        "Inter Miami CF",
			"strNationality": "Argentina",
			"dateBorn":       "1987-06-24",
			"strPosition":    "Forward",
		},
	},
}

var leaguesFixture = map[string]any{
	"leagues": []any{
		map[string]any{
			"idLeague":   "4328",
			"strLeague":  "English Premier League",
			"strSport":   "Soccer",
			"strCountry": "England",
		},
		map[string]any{
			"idLeague":   "4331",
			"strLeague":  "German Bundesliga",
			"strSport":   "Soccer",
			"strCountry": "Germany",
		},
		map[string]any{
			"idLeague":   "4332",
			"strLeague":  "La Liga",
			"strSport":   "Soccer",
			"strCountry": "Spain",
		},
	},
}

var leagueFixture = map[string]any{
	"leagues": []any{
		map[string]any{
			"idLeague":      "4328",
			"strLeague":     "English Premier League",
			"strSport":      "Soccer",
			"strCountry":    "England",
			"intFormedYear": "1992",
		},
	},
}

var eventsFixture = map[string]any{
	"events": []any{
		map[string]any{
			"idEvent":      "1234567",
			"strEvent":     "Burnley vs Manchester City",
			"strHomeTeam":  "Burnley",
			"strAwayTeam":  "Manchester City",
			"dateEvent":    "2023-08-11",
			"intHomeScore": "0",
			"intAwayScore": "3",
		},
		map[string]any{
			"idEvent":      "1234568",
			"strEvent":     "Arsenal vs Nottingham Forest",
			"strHomeTeam":  "Arsenal",
			"strAwayTeam":  "Nottingham Forest",
			"dateEvent":    "2023-08-12",
			"intHomeScore": "2",
			"intAwayScore": "1",
		},
	},
}

var sportsFixture = map[string]any{
	"sports": []any{
		map[string]any{"idSport": "1", "strSport": "Soccer"},
		map[string]any{"idSport": "2", "strSport": "Baseball"},
		map[string]any{"idSport": "3", "strSport": "Basketball"},
		map[string]any{"idSport": "4", "strSport": "Ice Hockey"},
	},
}

// TestSearchTeams verifies ID, Name, Sport, League, Country, and URL fields.
func TestSearchTeams(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, teamsFixture))
	defer close()

	teams, err := c.SearchTeams(context.Background(), "Arsenal")
	if err != nil {
		t.Fatalf("SearchTeams: %v", err)
	}
	if len(teams) != 1 {
		t.Fatalf("got %d teams, want 1", len(teams))
	}
	got := teams[0]
	if got.ID != "133604" {
		t.Errorf("ID = %q, want 133604", got.ID)
	}
	if got.Name != "Arsenal" {
		t.Errorf("Name = %q, want Arsenal", got.Name)
	}
	if got.Sport != "Soccer" {
		t.Errorf("Sport = %q, want Soccer", got.Sport)
	}
	if got.League != "English Premier League" {
		t.Errorf("League = %q, want English Premier League", got.League)
	}
	if got.Country != "England" {
		t.Errorf("Country = %q, want England", got.Country)
	}
	if !strings.Contains(got.URL, "133604") {
		t.Errorf("URL = %q, want it to contain 133604", got.URL)
	}
}

// TestSearchPlayers verifies ID, Name, Team, Nationality, Position.
func TestSearchPlayers(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, playersFixture))
	defer close()

	players, err := c.SearchPlayers(context.Background(), "Messi")
	if err != nil {
		t.Fatalf("SearchPlayers: %v", err)
	}
	if len(players) != 1 {
		t.Fatalf("got %d players, want 1", len(players))
	}
	got := players[0]
	if got.ID != "34145937" {
		t.Errorf("ID = %q, want 34145937", got.ID)
	}
	if got.Name != "Lionel Messi" {
		t.Errorf("Name = %q, want Lionel Messi", got.Name)
	}
	if got.Team != "Inter Miami CF" {
		t.Errorf("Team = %q, want Inter Miami CF", got.Team)
	}
	if got.Nationality != "Argentina" {
		t.Errorf("Nationality = %q, want Argentina", got.Nationality)
	}
	if got.Position != "Forward" {
		t.Errorf("Position = %q, want Forward", got.Position)
	}
	if got.BirthDate != "1987-06-24" {
		t.Errorf("BirthDate = %q, want 1987-06-24", got.BirthDate)
	}
}

// TestListLeagues verifies count and first league Name and Sport.
func TestListLeagues(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, leaguesFixture))
	defer close()

	leagues, err := c.ListLeagues(context.Background())
	if err != nil {
		t.Fatalf("ListLeagues: %v", err)
	}
	if len(leagues) != 3 {
		t.Fatalf("got %d leagues, want 3", len(leagues))
	}
	if leagues[0].Name != "English Premier League" {
		t.Errorf("first league = %q, want English Premier League", leagues[0].Name)
	}
	if leagues[0].Sport != "Soccer" {
		t.Errorf("first league sport = %q, want Soccer", leagues[0].Sport)
	}
	if leagues[0].ID != "4328" {
		t.Errorf("first league ID = %q, want 4328", leagues[0].ID)
	}
}

// TestGetLeague verifies ID and FormedYear from the lookup endpoint.
func TestGetLeague(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, leagueFixture))
	defer close()

	league, err := c.GetLeague(context.Background(), "4328")
	if err != nil {
		t.Fatalf("GetLeague: %v", err)
	}
	if league.ID != "4328" {
		t.Errorf("ID = %q, want 4328", league.ID)
	}
	if league.Name != "English Premier League" {
		t.Errorf("Name = %q, want English Premier League", league.Name)
	}
	if league.FormedYear != "1992" {
		t.Errorf("FormedYear = %q, want 1992", league.FormedYear)
	}
}

// TestListEvents verifies count, names, teams, date, and scores.
func TestListEvents(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, eventsFixture))
	defer close()

	events, err := c.ListEvents(context.Background(), "4328", "2023-2024")
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("got %d events, want 2", len(events))
	}
	e := events[0]
	if e.Name != "Burnley vs Manchester City" {
		t.Errorf("Name = %q, want Burnley vs Manchester City", e.Name)
	}
	if e.HomeTeam != "Burnley" {
		t.Errorf("HomeTeam = %q, want Burnley", e.HomeTeam)
	}
	if e.AwayTeam != "Manchester City" {
		t.Errorf("AwayTeam = %q, want Manchester City", e.AwayTeam)
	}
	if e.Date != "2023-08-11" {
		t.Errorf("Date = %q, want 2023-08-11", e.Date)
	}
	if e.HomeScore != "0" {
		t.Errorf("HomeScore = %q, want 0", e.HomeScore)
	}
	if e.AwayScore != "3" {
		t.Errorf("AwayScore = %q, want 3", e.AwayScore)
	}
}

// TestListSports verifies count and specific sport names.
func TestListSports(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, sportsFixture))
	defer close()

	sports, err := c.ListSports(context.Background())
	if err != nil {
		t.Fatalf("ListSports: %v", err)
	}
	if len(sports) != 4 {
		t.Fatalf("got %d sports, want 4", len(sports))
	}
	found := false
	for _, s := range sports {
		if s.Name == "Basketball" {
			found = true
			break
		}
	}
	if !found {
		t.Error("Basketball not found in sports list")
	}
	if sports[0].Name != "Soccer" {
		t.Errorf("first sport = %q, want Soccer", sports[0].Name)
	}
}

// TestRetryOn503 checks that the client retries on 503 and succeeds on the third try.
func TestRetryOn503(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if hits < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		b, _ := json.Marshal(teamsFixture)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := sportsdb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	cfg.Retries = 5
	c := sportsdb.NewClient(cfg)

	start := time.Now()
	teams, err := c.SearchTeams(context.Background(), "Arsenal")
	if err != nil {
		t.Fatalf("SearchTeams after retries: %v", err)
	}
	if len(teams) == 0 {
		t.Error("expected at least one team after retries")
	}
	if hits != 3 {
		t.Errorf("server saw %d hits, want 3", hits)
	}
	if time.Since(start) < 500*time.Millisecond {
		t.Error("retries did not back off (expected >= 500ms)")
	}
}

// TestNullTeams verifies that {"teams":null} returns an empty slice without error.
func TestNullTeams(t *testing.T) {
	c, close := newTestClient(t, serveJSON(t, map[string]any{"teams": nil}))
	defer close()

	teams, err := c.SearchTeams(context.Background(), "nonexistent")
	if err != nil {
		t.Fatalf("SearchTeams with null: %v", err)
	}
	if len(teams) != 0 {
		t.Errorf("got %d teams, want 0", len(teams))
	}
}

// TestUserAgent verifies that every request carries the sportsdb-cli User-Agent.
func TestUserAgent(t *testing.T) {
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotUA = r.Header.Get("User-Agent")
		b, _ := json.Marshal(sportsFixture)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(b)
	}))
	defer srv.Close()

	cfg := sportsdb.DefaultConfig()
	cfg.BaseURL = srv.URL
	cfg.Rate = 0
	c := sportsdb.NewClient(cfg)

	_, err := c.ListSports(context.Background())
	if err != nil {
		t.Fatalf("ListSports: %v", err)
	}
	if !strings.Contains(gotUA, "sportsdb-cli") {
		t.Errorf("User-Agent = %q, want it to contain sportsdb-cli", gotUA)
	}
}
