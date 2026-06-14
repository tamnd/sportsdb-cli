package sportsdb

import (
	"context"
	"fmt"

	"github.com/tamnd/any-cli/kit"
)

func init() { kit.Register(Domain{}) }

// Domain is the sportsdb driver for the kit framework.
type Domain struct{}

// Info describes the scheme, hostnames, and binary identity.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "sportsdb",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "sportsdb",
			Short:  "A command line for TheSportsDB API.",
			Long: `A command line for TheSportsDB — search teams, players, leagues, and events.

sportsdb reads public sports data over HTTPS, shapes it into clean records,
and prints output that pipes into the rest of your tools. No API key required.`,
			Site: Host,
			Repo: "https://github.com/tamnd/sportsdb-cli",
		},
	}
}

// Register installs the client factory and all operations onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{Name: "teams", Group: "read", List: true,
		Summary: "Search teams by name",
		Args:    []kit.Arg{{Name: "query", Help: "team name to search"}}}, teamsOp)

	kit.Handle(app, kit.OpMeta{Name: "players", Group: "read", List: true,
		Summary: "Search players by name",
		Args:    []kit.Arg{{Name: "query", Help: "player name to search"}}}, playersOp)

	kit.Handle(app, kit.OpMeta{Name: "leagues", Group: "read", List: true,
		Summary: "List all leagues"}, leaguesOp)

	kit.Handle(app, kit.OpMeta{Name: "league", Group: "read", Single: true,
		Summary: "Get a league by ID",
		Args:    []kit.Arg{{Name: "id", Help: "league ID (e.g. 4328)"}}}, leagueOp)

	kit.Handle(app, kit.OpMeta{Name: "events", Group: "read", List: true,
		Summary: "List events for a league season",
		Args: []kit.Arg{
			{Name: "leagueID", Help: "league ID (e.g. 4328)"},
			{Name: "season", Help: "season (e.g. 2023-2024)"},
		}}, eventsOp)

	kit.Handle(app, kit.OpMeta{Name: "sports", Group: "read", List: true,
		Summary: "List all sports"}, sportsOp)
}

// newClient builds the Client from the kit Config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- input structs ---

type teamsInput struct {
	Query  string  `kit:"arg" help:"team name to search"`
	Client *Client `kit:"inject"`
}

type playersInput struct {
	Query  string  `kit:"arg" help:"player name to search"`
	Client *Client `kit:"inject"`
}

type leaguesInput struct {
	Client *Client `kit:"inject"`
}

type leagueInput struct {
	ID     string  `kit:"arg" help:"league ID (e.g. 4328)"`
	Client *Client `kit:"inject"`
}

type eventsInput struct {
	LeagueID string  `kit:"arg" help:"league ID (e.g. 4328)"`
	Season   string  `kit:"arg" help:"season (e.g. 2023-2024)"`
	Client   *Client `kit:"inject"`
}

type sportsInput struct {
	Client *Client `kit:"inject"`
}

// --- handlers ---

func teamsOp(ctx context.Context, in teamsInput, emit func(*Team) error) error {
	teams, err := in.Client.SearchTeams(ctx, in.Query)
	if err != nil {
		return err
	}
	for i := range teams {
		if err := emit(&teams[i]); err != nil {
			return err
		}
	}
	return nil
}

func playersOp(ctx context.Context, in playersInput, emit func(*Player) error) error {
	players, err := in.Client.SearchPlayers(ctx, in.Query)
	if err != nil {
		return err
	}
	for i := range players {
		if err := emit(&players[i]); err != nil {
			return err
		}
	}
	return nil
}

func leaguesOp(ctx context.Context, in leaguesInput, emit func(*League) error) error {
	leagues, err := in.Client.ListLeagues(ctx)
	if err != nil {
		return err
	}
	for i := range leagues {
		if err := emit(&leagues[i]); err != nil {
			return err
		}
	}
	return nil
}

func leagueOp(ctx context.Context, in leagueInput, emit func(*League) error) error {
	league, err := in.Client.GetLeague(ctx, in.ID)
	if err != nil {
		return err
	}
	return emit(league)
}

func eventsOp(ctx context.Context, in eventsInput, emit func(*Event) error) error {
	events, err := in.Client.ListEvents(ctx, in.LeagueID, in.Season)
	if err != nil {
		return err
	}
	for i := range events {
		if err := emit(&events[i]); err != nil {
			return err
		}
	}
	return nil
}

func sportsOp(ctx context.Context, in sportsInput, emit func(*Sport) error) error {
	sports, err := in.Client.ListSports(ctx)
	if err != nil {
		return err
	}
	for i := range sports {
		if err := emit(&sports[i]); err != nil {
			return err
		}
	}
	return nil
}

// Classify turns any accepted input into (type, id).
func (Domain) Classify(input string) (string, string, error) {
	return "team", input, nil
}

// Locate returns the live https URL for a (type, id).
func (Domain) Locate(t, id string) (string, error) {
	switch t {
	case "team":
		return fmt.Sprintf("https://%s/team/%s", Host, id), nil
	case "player":
		return fmt.Sprintf("https://%s/player/%s", Host, id), nil
	case "league":
		return fmt.Sprintf("https://%s/league/%s", Host, id), nil
	case "event":
		return fmt.Sprintf("https://%s/event/%s", Host, id), nil
	default:
		return fmt.Sprintf("https://%s/%s/%s", Host, t, id), nil
	}
}
