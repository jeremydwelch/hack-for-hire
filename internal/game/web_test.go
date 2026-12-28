package game

import (
	"errors"
	"testing"
)

func TestBrowse(t *testing.T) {
	cases := map[string]struct {
		address, body string
		err           error
	}{
		"bare address": {"2.2.2.2", "front page", nil},
		"full address": {"http://web/", "front page", nil},
		"missing page": {"http://web/nope", "", errNotFound},
		"no web port":  {"http://db/", "", errNoSite},
		"unknown host": {"http://nowhere/", "", errNoSite},
		"empty":        {"", "", errNoSite},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			body, _, err := testGame().Browse(tc.address)
			if body != tc.body || !errors.Is(err, tc.err) {
				t.Fatalf("got %q, %v", body, err)
			}
		})
	}
}

// The browser stays on the player's machine even while the shell is elsewhere.
func TestBrowserCannotSeeInsideHosts(t *testing.T) {
	g := testGame()
	db := g.find("db")
	db.Ports = append(db.Ports, Port{Number: 80, Service: "http"})
	db.Web = map[string]string{"/": "inside"}
	exec(g, "ssh amy@web", "hunter2")
	if out := exec(g, "curl http://10.0.0.2/"); out != "inside" {
		t.Fatalf("curl from web got %q", out)
	}
	if _, _, err := g.Browse("http://10.0.0.2/"); !errors.Is(err, errNoSite) {
		t.Fatalf("browser reached an inside host: %v", err)
	}
}

func TestBrowsingCostsTimeAndCanMissTheDeadline(t *testing.T) {
	g := testGame()
	g.spend(cost{g.Contract.Deadline, 0})
	g.Status = Playing
	if _, news, _ := g.Browse("http://web/"); g.Status != Failed || len(news) == 0 {
		t.Fatalf("status %v, news %v", g.Status, news)
	}
}
