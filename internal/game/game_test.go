package game

import (
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
)

func testGame() *Game {
	base := Base{IP: "1.1.1.1", Home: map[string]string{
		"/words.txt": "# note\nhunter2\n", "/hashes": "amy:HASH:1\n", "/etc/motd": "hi\n",
		"/log": "9 b x\n10 a x\n9 b x\n9 b y\n",
	}}
	return New(base, Contract{
		Deadline: 10 * time.Hour, Targets: []string{"web"}, Hashes: map[string]string{"HASH": "hunter2"},
		Hosts: []HostSpec{
			{Name: "web", IP: "2.2.2.2", InsideIP: "10.0.0.1", Users: map[string]string{"amy": "hunter2"},
				Ports: []Port{{Number: 22, Service: "ssh"}, {Number: 80, Service: "http"}},
				Web:   map[string]string{"/": "front page"},
				Files: map[string]string{"/home/amy/f": "secret\nplain\n", "/etc/shadow": "x"}, RootOnly: []string{"/etc/shadow"}},
			{Name: "db", IP: "10.0.0.2", Behind: "web", Ports: []Port{{Number: 22, Service: "ssh"}}, Users: map[string]string{"amy": "pw"}},
		},
		Goals: []Goal{{Type: GoalSteal, Host: "web", File: "/home/amy/f"}, {Type: GoalClean, Host: "web"}},
	})
}

func exec(g *Game, lines ...string) string {
	var out []string
	for _, l := range lines {
		for _, o := range g.Exec(l) {
			out = append(out, o.Text)
		}
	}
	return strings.Join(out, "\n")
}

func TestCommandReplies(t *testing.T) {
	login := []string{"ssh amy@web", "hunter2"}
	cases := map[string]struct {
		lines []string
		want  string
	}{
		"unknown command":      {[]string{"foo"}, "foo: command not found"},
		"unsupported option":   {[]string{"nmap -A web"}, "-A is not simulated"},
		"ls -l":                {[]string{"ls -l"}, "-l is not simulated"},
		"hidden host":          {[]string{"ssh amy@db"}, "timed out"},
		"hidden host from web": {append(login, "ssh amy@db", "pw"), "Welcome to db"},
		"sweep from outside":   {[]string{"nmap 10.0.0.0/24"}, "0 hosts up"},
		"sweep from web":       {append(login, "nmap 10.0.0.0/24"), "report for db"},
		"bad network":          {[]string{"nmap 10.0/99"}, "bad network"},
		"curl":                 {[]string{"curl http://web"}, "front page"},
		"curl ftp":             {[]string{"curl ftp://web/"}, "could not connect"},
		"curl 404":             {[]string{"curl http://web/nope"}, "404"},
		"wrong password":       {[]string{"ssh amy@web", "x"}, "please try again"},
		"three wrong":          {[]string{"ssh amy@web", "x", "x", "x"}, "(publickey,password)"},
		"root file":            {append(login, "cat /etc/shadow"), "Permission denied"},
		"relative path":        {append(login, "cd /etc", "cat ../home/amy/f"), "secret"},
		"grep tree":            {append(login, "grep -ri SECRET /home"), "/home/amy/f:secret"},
		"hydra finds it":       {[]string{"hydra -l amy -P /words.txt ssh://web"}, "password: hunter2"},
		"john cracks it":       {[]string{"john --wordlist=/words.txt /hashes"}, "(amy)"},
		"john needs hashes":    {[]string{"john --wordlist=/words.txt /etc/motd"}, "No password hashes"},
		"bad sleep":            {[]string{"sleep soon"}, "invalid time interval"},
		"empty sleep":          {[]string{"sleep ''"}, "invalid time interval"},
		"very long sleep":      {[]string{"sleep 10000000d"}, "deadline has passed"},
		"pipe":                 {[]string{"cat /log | grep x | wc -l"}, "3"},
		"pipe without spaces":  {[]string{"cat /log|wc -l"}, "4"},
		"quoted pipe":          {[]string{"grep 'a|x' /log"}, "10 a x"},
		"count and rank":       {[]string{"cut -d ' ' -f 2 /log | sort | uniq -c | sort -rn | head -n 1"}, "      3 b"},
		"grep -v":              {[]string{"grep -v b /log"}, "10 a x"},
		"grep -iv":             {[]string{"grep -iv B /log"}, "10 a x"},
		"tail":                 {[]string{"tail -n 1 /log"}, "9 b y"},
		"errors skip the pipe": {[]string{"cat /nope | wc -l"}, "cat: /nope: No such file or directory\n0"},
		"empty stage":          {[]string{"ls | | wc -l"}, "syntax error"},
		"not a filter":         {[]string{"ls | nmap web"}, "does not read from a pipe"},
		"ssh in a pipe":        {[]string{"ssh amy@web | wc -l"}, "can't be piped"},
		"filter needs input":   {[]string{"sort"}, "pipe something into it"},
		"redirect":             {[]string{"ls > x"}, "> is not simulated"},
		"unclosed quote":       {[]string{"cat 'x"}, "unclosed quote"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := exec(testGame(), tc.lines...); !strings.Contains(got, tc.want) {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSlowScansAreQuieter(t *testing.T) {
	slow, fast := testGame(), testGame()
	exec(slow, "nmap -T2 web")
	exec(fast, "nmap -T4 web")
	if slow.Noise >= fast.Noise || slow.clock <= fast.clock {
		t.Fatalf("slow: %v noise in %v; fast: %v noise in %v", slow.Noise, slow.clock, fast.Noise, fast.clock)
	}
}

func TestNoise(t *testing.T) {
	g := testGame()
	exec(g, "nmap -T5 web")
	if g.Alert() != Suspicious {
		t.Fatalf("alert = %v, want suspicious", g.Alert())
	}
	exec(g, "sleep 6h")
	if g.Noise != 28 || g.Alert() != Quiet {
		t.Fatalf("noise after 6h = %v (%v), want 28 (quiet)", g.Noise, g.Alert())
	}
	exec(g, "nmap -T5 web")
	if out := exec(g, "hydra -l amy -P /words.txt ssh://web"); !strings.Contains(out, "refused") {
		t.Fatalf("hydra still works while hunted: %q", out)
	}
	exec(g, "nmap -T5 web")
	if g.Status != Failed {
		t.Fatal("reaching full noise did not fail the contract")
	}
}

func TestDeadline(t *testing.T) {
	g := testGame()
	if out := exec(g, "sleep 3d"); g.Status != Failed || !strings.Contains(out, "deadline") {
		t.Fatalf("status %v, output %q", g.Status, out)
	}
}

func TestEvidence(t *testing.T) {
	g := testGame()
	web := g.find("web")
	if web.clean() {
		t.Fatal("a host never visited counts as cleaned")
	}
	exec(g, "ssh amy@web", "hunter2")
	if web.clean() {
		t.Fatal("clean right after a login")
	}
	exec(g, "sed -i '/1.1.1.1/d' /var/log/auth.log")
	if !web.clean() {
		t.Fatalf("not clean after sed: %q", web.Files[AuthLog])
	}
}

// Deleting the whole log is the loud way to clean up, so the guide must follow it.
func TestDeletingTheLogIsALoudCleanUp(t *testing.T) {
	g := testGame()
	exec(g, "ssh amy@web", "hunter2", "rm /var/log/auth.log")
	if !g.find("web").clean() || !g.events["clean web"] || g.Noise == 0 {
		t.Fatalf("clean %v, events %v, noise %v", g.find("web").clean(), g.events, g.Noise)
	}
}

func TestOnlyReadingCountsAsReading(t *testing.T) {
	for line, want := range map[string]bool{"cat f": true, "grep secret f": true, "rm f": false, "sed -i '/secret/d' f": false} {
		g := testGame()
		exec(g, "ssh amy@web", "hunter2", line)
		if got := g.events["read web /home/amy/f"]; got != want {
			t.Errorf("%q: read event = %v, want %v", line, got, want)
		}
	}
}

func TestInsideHostsSeeTheInsideAddress(t *testing.T) {
	g := testGame()
	exec(g, "ssh amy@web", "hunter2", "ssh amy@db", "pw")
	if log := g.find("db").Files[AuthLog]; !strings.Contains(log, "from 10.0.0.1") {
		t.Fatalf("db log = %q", log)
	}
}

func TestSplit(t *testing.T) {
	got, err := split(`sed -i '/a b/d'  "x y" z`)
	want := []string{"sed", "-i", "/a b/d", "x y", "z"}
	if err != nil || len(got) != 1 || !slices.Equal(got[0], want) {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestCombinedFlags(t *testing.T) {
	plain := []string{"-i", "-r", "-v", "-sV"}
	cases := map[string][]string{ // nil means the option is refused
		"-i":   {"-i"},
		"-iv":  {"-i", "-v"},
		"-vri": {"-i", "-r", "-v"},
		"-sV":  {"-sV"},
		"-ix":  nil,
		"-sVi": nil,
		"--ri": nil,
	}
	for arg, want := range cases {
		opts, _, err := flags([]string{arg}, plain, nil)
		if got := slices.Sorted(maps.Keys(opts)); (err != nil) != (want == nil) || !slices.Equal(got, want) {
			t.Errorf("flags(%q) = %q, %v; want %q", arg, got, err, want)
		}
	}
}

func TestComplete(t *testing.T) {
	cases := map[string]string{
		"who":         "who",
		"whoa":        "whoami ",
		"cat /etc/m":  "cat /etc/motd ",
		"cat /et":     "cat /etc/",
		"nmap 2.":     "nmap 2.2.2.2 ",
		"cat nothing": "cat nothing",
		"ls | unique": "ls | unique",
		"ls | uni":    "ls | uniq ",
	}
	for in, want := range cases {
		if got := testGame().Complete(in); got != want {
			t.Errorf("Complete(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSorted(t *testing.T) {
	in := []string{"9 b", "10 a", "9 a"}
	cases := []struct {
		numeric, reverse bool
		want             []string
	}{
		{false, false, []string{"10 a", "9 a", "9 b"}},
		{true, false, []string{"9 a", "9 b", "10 a"}},
		{true, true, []string{"10 a", "9 b", "9 a"}},
	}
	for _, tc := range cases {
		if got := sorted(slices.Clone(in), tc.numeric, tc.reverse); !slices.Equal(got, tc.want) {
			t.Errorf("sorted(numeric %v, reverse %v) = %q, want %q", tc.numeric, tc.reverse, got, tc.want)
		}
	}
}

func TestResults(t *testing.T) {
	cases := map[string]struct {
		out, errs int // lines
		failed    bool
	}{
		"cat /log":                {out: 4},
		"cat /nope /etc/motd":     {out: 1, errs: 1, failed: true},
		"grep x /log":             {out: 3},
		"grep nothing /log":       {failed: true},
		"grep -r nothing /log":    {failed: true},
		"cat /nope | wc -l":       {out: 1, errs: 1},
		"cat /log | grep nothing": {failed: true},
		"cd /nope":                {errs: 1, failed: true},
		"cd /etc":                 {},
		"man":                     {errs: 1, failed: true},
		"nope":                    {errs: 1, failed: true},
		"hydra -l x -P /words.txt ssh://web | grep valid": {out: 1}, // an amber line is still output
	}
	for line, want := range cases {
		r := testGame().runLine(line)
		if len(r.out) != want.out || len(r.errs) != want.errs || r.failed != want.failed {
			t.Errorf("%q: got %+v, want %+v", line, r, want)
		}
	}
}

func TestPipeDoesNotLeakIntoTheNextLine(t *testing.T) {
	if out := exec(testGame(), "ls | wc -l", "wc -l"); !strings.Contains(out, "pipe something into it") {
		t.Fatalf("second wc read old input: %q", out)
	}
}
