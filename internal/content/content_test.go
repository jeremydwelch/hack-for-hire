package content

import (
	"os"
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
	secret    = "/srv/accounts/archive/ledger-internal.csv"
	kestrelPw = "k3strel-Deploy-41"
)

// walkthroughs reads the winning route of every contract, in contract order.
func walkthroughs(t *testing.T) [][]string {
	t.Helper()
	entries, err := files.ReadDir("contracts")
	if err != nil {
		t.Fatal(err)
	}
	var out [][]string
	for _, e := range entries {
		doc, err := os.ReadFile("contracts/" + strings.TrimSuffix(e.Name(), ".yaml") + ".md")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, commands(string(doc)))
	}
	return out
}

// commands returns the lines a player types: those in the code blocks of a
// walkthrough, with each "# pw:" password on a line of its own.
func commands(doc string) []string {
	var out []string
	inCode := false
	for _, l := range strings.Split(doc, "\n") {
		if strings.HasPrefix(l, "```") {
			inCode = !inCode
			continue
		}
		if !inCode || l == "" {
			continue
		}
		command, password, ok := strings.Cut(l, "# pw: ")
		out = append(out, strings.TrimSpace(command))
		if ok {
			out = append(out, password)
		}
	}
	return out
}

// A password follows each ssh or scp line, just as a player would type it.
var paperTrailLoud = []string{
	"whois greyline.example", "nmap -T4 greyline.example",
	"hydra -l tokafor -P " + common + " ssh://greyline.example",
	"scp tokafor@greyline.example:" + secret + " .", "letmein2019",
	"ssh tokafor@greyline.example", "letmein2019", clearMine, "exit",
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

func checkWin(t *testing.T, g *game.Game, alert game.Alert) {
	t.Helper()
	if g.Status != game.Won || g.Alert() != alert {
		t.Fatalf("status %v, alert %v; want Won, %v", g.Status, g.Alert(), alert)
	}
	if step, left := g.NextStep(); left {
		t.Fatalf("won, but the guide still says %q", step.Text)
	}
}

func TestWalkthroughsWinQuietly(t *testing.T) {
	for i, lines := range walkthroughs(t) {
		g := play(t, i, nil)
		t.Run(g.Contract.ID, func(t *testing.T) {
			checkWin(t, play(t, i, lines), game.Quiet)
		})
	}
}

func TestPaperTrailCanBeWonLoudly(t *testing.T) {
	checkWin(t, play(t, 1, paperTrailLoud), game.Hunting)
}

// Playing the documented route must complete the steps one at a time, in order.
func TestStepsFollowTheRoute(t *testing.T) {
	for i, lines := range walkthroughs(t) {
		done := map[string]bool{}
		var total int
		for n := range len(lines) + 1 {
			g := play(t, i, lines[:n])
			total = len(g.Contract.Steps)
			if s, ok := g.NextStep(); ok {
				done[s.Text] = true
			}
		}
		if len(done) < total {
			t.Errorf("contract %d: guide showed %d of %d steps", i, len(done), total)
		}
	}
}

func TestLeavingEvidenceIsNotAWin(t *testing.T) {
	route := walkthroughs(t)[1]
	clearLog := len(route) - 2 // the last two lines are sed and exit
	g := play(t, 1, slices.Delete(route, clearLog, clearLog+1))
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
