// Package sportsdb is the library behind the sportsdb command line:
// the HTTP client, request shaping, and typed data models for TheSportsDB API
// (https://www.thesportsdb.com/api/v1/json/3).
//
// The API uses a free key (3) embedded in the URL path. No API key is needed
// for the non-commercial free tier. The Client paces requests, sets a real
// User-Agent, and retries transient failures (429 and 5xx).
package sportsdb

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"
)

// Host is the API hostname.
const Host = "www.thesportsdb.com"

// BaseURL is the root every API request is built from.
const BaseURL = "https://" + Host + "/api/v1/json/3"

// Config holds all tunable parameters for the Client.
type Config struct {
	BaseURL   string
	UserAgent string
	Rate      time.Duration
	Timeout   time.Duration
	Retries   int
}

// DefaultConfig returns a Config with sensible defaults for TheSportsDB free tier.
func DefaultConfig() Config {
	return Config{
		BaseURL:   BaseURL,
		UserAgent: "sportsdb-cli/0.1.0 (github.com/tamnd/sportsdb-cli)",
		Rate:      200 * time.Millisecond,
		Timeout:   30 * time.Second,
		Retries:   3,
	}
}

// Client talks to TheSportsDB API over HTTP.
type Client struct {
	cfg  Config
	http *http.Client
	mu   sync.Mutex
	last time.Time
}

// NewClient returns a Client configured with cfg.
func NewClient(cfg Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: cfg.Timeout},
	}
}

// get fetches a path relative to cfg.BaseURL and returns the response body.
func (c *Client) get(ctx context.Context, path string) ([]byte, error) {
	rawURL := c.cfg.BaseURL + path
	var lastErr error
	for attempt := 0; attempt <= c.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff(attempt)):
			}
		}
		body, retry, err := c.do(ctx, rawURL)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !retry {
			return nil, err
		}
	}
	return nil, fmt.Errorf("sportsdb: all %d attempts failed: %w", c.cfg.Retries+1, lastErr)
}

func (c *Client) do(ctx context.Context, rawURL string) ([]byte, bool, error) {
	c.pace()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("User-Agent", c.cfg.UserAgent)
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return nil, true, fmt.Errorf("sportsdb: HTTP %d", resp.StatusCode)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, false, fmt.Errorf("sportsdb: HTTP %d", resp.StatusCode)
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, true, err
	}
	return b, false, nil
}

func (c *Client) pace() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cfg.Rate <= 0 {
		return
	}
	if wait := c.cfg.Rate - time.Since(c.last); wait > 0 {
		time.Sleep(wait)
	}
	c.last = time.Now()
}

func backoff(attempt int) time.Duration {
	d := time.Duration(attempt) * 500 * time.Millisecond
	if d > 5*time.Second {
		d = 5 * time.Second
	}
	return d
}

// --- wire types (API response nesting, unexported) ---

type wireTeam struct {
	IDTeam           string `json:"idTeam"`
	StrTeam          string `json:"strTeam"`
	StrSport         string `json:"strSport"`
	StrLeague        string `json:"strLeague"`
	IntFormedYear    string `json:"intFormedYear"`
	StrCountry       string `json:"strCountry"`
	StrDescriptionEN string `json:"strDescriptionEN"`
}

type wirePlayer struct {
	IDPlayer       string `json:"idPlayer"`
	StrPlayer      string `json:"strPlayer"`
	StrTeam        string `json:"strTeam"`
	StrNationality string `json:"strNationality"`
	DateBorn       string `json:"dateBorn"`
	StrPosition    string `json:"strPosition"`
}

type wireLeague struct {
	IDLeague      string `json:"idLeague"`
	StrLeague     string `json:"strLeague"`
	StrSport      string `json:"strSport"`
	StrCountry    string `json:"strCountry"`
	IntFormedYear string `json:"intFormedYear"`
}

type wireEvent struct {
	IDEvent      string `json:"idEvent"`
	StrEvent     string `json:"strEvent"`
	StrHomeTeam  string `json:"strHomeTeam"`
	StrAwayTeam  string `json:"strAwayTeam"`
	DateEvent    string `json:"dateEvent"`
	IntHomeScore string `json:"intHomeScore"`
	IntAwayScore string `json:"intAwayScore"`
}

type wireSport struct {
	IDSport  string `json:"idSport"`
	StrSport string `json:"strSport"`
}

// --- API methods ---

// SearchTeams searches for teams by name query.
func (c *Client) SearchTeams(ctx context.Context, query string) ([]Team, error) {
	path := "/searchteams.php?t=" + url.QueryEscape(query)
	body, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Teams []wireTeam `json:"teams"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("sportsdb: parse teams: %w", err)
	}
	if resp.Teams == nil {
		return nil, nil
	}
	out := make([]Team, len(resp.Teams))
	for i, w := range resp.Teams {
		out[i] = Team{
			ID:          w.IDTeam,
			Name:        w.StrTeam,
			Sport:       w.StrSport,
			League:      w.StrLeague,
			Country:     w.StrCountry,
			FormedYear:  w.IntFormedYear,
			Description: w.StrDescriptionEN,
			URL:         "https://" + Host + "/team/" + w.IDTeam,
		}
	}
	return out, nil
}

// SearchPlayers searches for players by name query.
func (c *Client) SearchPlayers(ctx context.Context, query string) ([]Player, error) {
	path := "/searchplayers.php?p=" + url.QueryEscape(query)
	body, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Player []wirePlayer `json:"player"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("sportsdb: parse players: %w", err)
	}
	if resp.Player == nil {
		return nil, nil
	}
	out := make([]Player, len(resp.Player))
	for i, w := range resp.Player {
		out[i] = Player{
			ID:          w.IDPlayer,
			Name:        w.StrPlayer,
			Team:        w.StrTeam,
			Nationality: w.StrNationality,
			BirthDate:   w.DateBorn,
			Position:    w.StrPosition,
			URL:         "https://" + Host + "/player/" + w.IDPlayer,
		}
	}
	return out, nil
}

// ListLeagues returns all available leagues.
func (c *Client) ListLeagues(ctx context.Context) ([]League, error) {
	body, err := c.get(ctx, "/all_leagues.php")
	if err != nil {
		return nil, err
	}
	var resp struct {
		Leagues []wireLeague `json:"leagues"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("sportsdb: parse leagues: %w", err)
	}
	if resp.Leagues == nil {
		return nil, nil
	}
	out := make([]League, len(resp.Leagues))
	for i, w := range resp.Leagues {
		out[i] = League{
			ID:         w.IDLeague,
			Name:       w.StrLeague,
			Sport:      w.StrSport,
			Country:    w.StrCountry,
			FormedYear: w.IntFormedYear,
			URL:        "https://" + Host + "/league/" + w.IDLeague,
		}
	}
	return out, nil
}

// GetLeague returns a single league by ID.
func (c *Client) GetLeague(ctx context.Context, id string) (*League, error) {
	path := "/lookupleague.php?id=" + url.QueryEscape(id)
	body, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Leagues []wireLeague `json:"leagues"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("sportsdb: parse league: %w", err)
	}
	if len(resp.Leagues) == 0 {
		return nil, fmt.Errorf("sportsdb: league %s not found", id)
	}
	w := resp.Leagues[0]
	return &League{
		ID:         w.IDLeague,
		Name:       w.StrLeague,
		Sport:      w.StrSport,
		Country:    w.StrCountry,
		FormedYear: w.IntFormedYear,
		URL:        "https://" + Host + "/league/" + w.IDLeague,
	}, nil
}

// ListEvents returns events for a league season.
func (c *Client) ListEvents(ctx context.Context, leagueID, season string) ([]Event, error) {
	path := "/eventsseason.php?id=" + url.QueryEscape(leagueID) + "&s=" + url.QueryEscape(season)
	body, err := c.get(ctx, path)
	if err != nil {
		return nil, err
	}
	var resp struct {
		Events []wireEvent `json:"events"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("sportsdb: parse events: %w", err)
	}
	if resp.Events == nil {
		return nil, nil
	}
	out := make([]Event, len(resp.Events))
	for i, w := range resp.Events {
		out[i] = Event{
			ID:        w.IDEvent,
			Name:      w.StrEvent,
			HomeTeam:  w.StrHomeTeam,
			AwayTeam:  w.StrAwayTeam,
			Date:      w.DateEvent,
			HomeScore: w.IntHomeScore,
			AwayScore: w.IntAwayScore,
			URL:       "https://" + Host + "/event/" + w.IDEvent,
		}
	}
	return out, nil
}

// ListSports returns all available sports.
func (c *Client) ListSports(ctx context.Context) ([]Sport, error) {
	body, err := c.get(ctx, "/all_sports.php")
	if err != nil {
		return nil, err
	}
	var resp struct {
		Sports []wireSport `json:"sports"`
	}
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("sportsdb: parse sports: %w", err)
	}
	if resp.Sports == nil {
		return nil, nil
	}
	out := make([]Sport, len(resp.Sports))
	for i, w := range resp.Sports {
		out[i] = Sport{ID: w.IDSport, Name: w.StrSport}
	}
	return out, nil
}
