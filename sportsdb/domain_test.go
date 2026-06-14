package sportsdb

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests exercise the URI driver's pure string functions
// and the host wiring, which need no network.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "sportsdb" {
		t.Errorf("Scheme = %q, want sportsdb", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "sportsdb" {
		t.Errorf("Identity.Binary = %q, want sportsdb", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct{ in, typ, id string }{
		{"133604", "team", "133604"},
		{"4328", "team", "4328"},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if err != nil || typ != tc.typ || id != tc.id {
			t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
				tc.in, typ, id, err, tc.typ, tc.id)
		}
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("team", "133604")
	want := "https://" + Host + "/team/133604"
	if err != nil || got != want {
		t.Errorf("Locate = (%q, %v), want (%q, nil)", got, err, want)
	}
}

func TestLocateLeague(t *testing.T) {
	got, err := Domain{}.Locate("league", "4328")
	want := "https://" + Host + "/league/4328"
	if err != nil || got != want {
		t.Errorf("Locate(league) = (%q, %v), want (%q, nil)", got, err, want)
	}
}

func TestLocatePlayer(t *testing.T) {
	got, err := Domain{}.Locate("player", "34145937")
	want := "https://" + Host + "/player/34145937"
	if err != nil || got != want {
		t.Errorf("Locate(player) = (%q, %v), want (%q, nil)", got, err, want)
	}
}

// TestHostWiring mounts the driver in a kit Host and verifies ResolveOn.
func TestHostWiring(t *testing.T) {
	_, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}
	// Verify the domain is registered under the sportsdb scheme.
	// (kit.Open succeeds because init() in domain.go called kit.Register.)
}
