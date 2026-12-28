package content

import (
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jeremydwelch/hack-for-hire/internal/game"
)

const (
	clearMine = "sed -i '/198.51.100.99/d' /var/log/auth.log"
	common    = "/usr/share/wordlists/common.txt"
	rockyou   = "/usr/share/wordlists/rockyou.txt"
	secret    = "/srv/accounts/archive/ledger-internal.csv"
	kestrelPw = "k3strel-Deploy-41"
)

// A password follows each ssh or scp line, just as a player would type it.
var spareKey = []string{
	"nmap 203.0.113.10", "curl http://203.0.113.10/setup",
	"ssh baker@203.0.113.10", "changeme", "ls", "cat recipes.txt", "exit",
	"scp baker@203.0.113.10:/home/baker/recipes.txt .", "changeme",
}

var paperTrail = []string{
	"whois greyline.example", "dig greyline.example",
	"curl http://greyline.example/robots.txt", "curl http://greyline.example/old/",
	"curl http://greyline.example/old/config.bak",
	"ssh tokafor@greyline.example", "letmein2019",
	"grep -r withheld /srv", "cat " + secret, "exit",
	"scp tokafor@greyline.example:" + secret + " .", "letmein2019",
	"ssh tokafor@greyline.example", "letmein2019", clearMine, "exit",
}

var paperTrailLoud = []string{
	"whois greyline.example", "nmap -T4 greyline.example",
	"hydra -l tokafor -P " + common + " ssh://greyline.example",
	"scp tokafor@greyline.example:" + secret + " .", "letmein2019",
	"ssh tokafor@greyline.example", "letmein2019", clearMine, "exit",
}

var slowBurn = []string{
	"curl http://192.0.2.30/", "curl http://192.0.2.30/build/deploy.log",
	"ssh deploy@192.0.2.30", kestrelPw, "cat notes.txt",
	"cat /var/log/transfers.log | cut -d ' ' -f 4 | sort | uniq -c | sort -rn", "cat /var/backups/shadow.bak", "exit",
	"scp deploy@192.0.2.30:/var/backups/shadow.bak .", kestrelPw,
	"john --wordlist=" + common + " shadow.bak", "john --wordlist=" + rockyou + " shadow.bak",
	"ssh deploy@192.0.2.30", kestrelPw, "nmap -T2 10.0.4.0/24",
	"scp mreyes@10.0.4.7:/data/trials/trial-7.csv .", "sunflower88",
	"ssh mreyes@10.0.4.7", "sunflower88", "sed -i '/10.0.4.2/d' /var/log/auth.log", "exit", "exit",
	"scp deploy@192.0.2.30:trial-7.csv .", kestrelPw,
	"ssh deploy@192.0.2.30", kestrelPw, clearMine, "exit",
}

func play(t *testing.T, contract int, lines []string) *game.Game {
	t.Helper()
	base, err := LoadBase()
	if err != nil {
		t.Fatal(err)
	}
	contracts, err := LoadContracts()
	if err != nil {
		t.Fatal(err)
	}
	g := game.New(base, contracts[contract])
	for _, l := range lines {
		t.Logf("%s%s", g.Prompt(), l)
		for _, o := range g.Exec(l) {
			t.Logf("%s", o.Text)
		}
	}
	return g
}

func TestContractsCanBeWon(t *testing.T) {
	cases := []struct {
		name     string
		contract int
		lines    []string
		alert    game.Alert
	}{
		{"spare key", 0, spareKey, game.Quiet},
		{"paper trail", 1, paperTrail, game.Quiet},
		{"paper trail, loud", 1, paperTrailLoud, game.Hunting},
		{"slow burn", 2, slowBurn, game.Quiet},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			g := play(t, tc.contract, tc.lines)
			if g.Status != game.Won || g.Alert() != tc.alert {
				t.Fatalf("status %v, alert %v; want Won, %v", g.Status, g.Alert(), tc.alert)
			}
			if step, left := g.NextStep(); left {
				t.Fatalf("won, but the guide still says %q", step.Text)
			}
		})
	}
}

// Playing the documented route must complete the steps one at a time, in order.
func TestStepsFollowTheRoute(t *testing.T) {
	for i, lines := range [][]string{spareKey, paperTrail, slowBurn} {
		done := map[string]bool{}
		var total int
		for n := range lines {
			g := play(t, i, lines[:n+1])
			total = len(g.Contract.Steps)
			if s, ok := g.NextStep(); ok {
				done[s.Text] = true
			}
		}
		// The first step may finish on the first line, so it can be missing.
		if len(done) < total-1 {
			t.Errorf("contract %d: guide showed %d of %d steps", i, len(done), total)
		}
	}
}

func TestLeavingEvidenceIsNotAWin(t *testing.T) {
	g := play(t, 1, append(append([]string{}, paperTrail...)[:len(paperTrail)-2], "exit"))
	if g.Status != game.Playing {
		t.Fatalf("status = %v, want Playing", g.Status)
	}
}

func TestEveryCommandHasAManPage(t *testing.T) {
	g := play(t, 0, nil)
	for _, l := range g.Exec("help") {
		if !strings.HasPrefix(l.Text, "  ") {
			continue
		}
		name := strings.Fields(l.Text)[0]
		if page := g.Exec("man " + name); page[0].Kind == game.Bad {
			t.Errorf("no man page for %s", name)
		}
	}
}

// Changing an ID loses the progress of everyone who won that contract.
func TestContractIDs(t *testing.T) {
	contracts, err := LoadContracts()
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, c := range contracts {
		got = append(got, c.ID)
	}
	if want := []string{"spare-key", "paper-trail", "slow-burn"}; !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDecodeRejectsTypos(t *testing.T) {
	var c game.Contract
	if err := decode([]byte("titel: x"), &c); err == nil {
		t.Fatal("a misspelled field was accepted")
	}
}

// The finale's puzzle only works if counting singles out the archive.
func TestCountingFindsTheArchive(t *testing.T) {
	g := play(t, 2, []string{"ssh deploy@192.0.2.30", kestrelPw})
	out := g.Exec("cut -d ' ' -f 4 /var/log/transfers.log | sort | uniq -c | sort -rn | head -n 1")
	if len(out) != 1 || !strings.Contains(out[0].Text, "mreyes@10.0.4.7") {
		t.Fatalf("top of the count = %v", out)
	}
}

func TestEveryLinkLeadsSomewhere(t *testing.T) {
	contracts, err := LoadContracts()
	if err != nil {
		t.Fatal(err)
	}
	href := regexp.MustCompile(`href="([^"]*)"`)
	for _, c := range contracts {
		for _, h := range c.Hosts {
			for page, body := range h.Web {
				for _, m := range href.FindAllStringSubmatch(body, -1) {
					to := m[1]
					if !strings.HasPrefix(to, "/") {
						to = path.Join(path.Dir(page+"x"), to)
					}
					if _, ok := h.Web[to]; !ok {
						t.Errorf("%s%s links to missing page %q", h.Name, page, to)
					}
				}
			}
		}
	}
}
