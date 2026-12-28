package game

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

type command struct {
	about  string
	always bool // usable after the contract ends
	filter bool // can read from a pipe
	asks   bool // prompts for a password
	run    func(*Game, []string) []Line
}

var helpGroups = []struct {
	title string
	names []string
}{
	{"Look around", []string{"ls", "cd", "pwd", "cat", "whoami"}},
	{"Search and pipe: cat log | grep x | sort", []string{"grep", "sort", "uniq", "cut", "head", "tail", "wc"}},
	{"Recon", []string{"whois", "dig", "nmap", "curl"}},
	{"Get in", []string{"ssh", "scp", "hydra", "john", "exit"}},
	{"Clean up", []string{"sed", "rm"}},
	{"Game", []string{"hint", "goals", "man", "sleep", "help"}},
}

var commands map[string]command

func init() {
	commands = map[string]command{
		"ls":     {about: "list a directory", run: ls},
		"cd":     {about: "change directory", run: cd},
		"pwd":    {about: "print the current directory", run: pwd},
		"cat":    {about: "print files", filter: true, run: cat},
		"grep":   {about: "keep lines that match", filter: true, run: grep},
		"sort":   {about: "put lines in order", filter: true, run: sortLines},
		"uniq":   {about: "merge or count repeated lines", filter: true, run: uniq},
		"cut":    {about: "keep one column", filter: true, run: cut},
		"head":   {about: "keep the first lines", filter: true, run: head},
		"tail":   {about: "keep the last lines", filter: true, run: tail},
		"wc":     {about: "count lines", filter: true, run: wc},
		"whoami": {about: "print the current user", run: whoami},
		"whois":  {about: "look up who owns a domain", run: whois},
		"dig":    {about: "look up a domain's address", run: dig},
		"nmap":   {about: "scan for open ports (noisy)", run: nmap},
		"curl":   {about: "fetch a web page", run: curl},
		"ssh":    {about: "log in to another machine", asks: true, run: ssh},
		"scp":    {about: "copy a file from another machine", asks: true, run: scp},
		"hydra":  {about: "guess logins over the network (loud)", run: hydra},
		"john":   {about: "crack password hashes (slow, silent)", run: john},
		"exit":   {about: "leave the current machine", run: exit},
		"sed":    {about: "delete matching lines from a file", run: sed},
		"rm":     {about: "delete a file", run: rm},
		"sleep":  {about: "let time pass, e.g. sleep 3h", run: sleep},
		"man":    {about: "explain a command", always: true, run: man},
		"hint":   {about: "show how to do the next step", always: true, run: hint},
		"goals":  {about: "list what the client wants", always: true, run: goals},
		"help":   {about: "show this list", always: true, run: help},
	}
}

func usage(u string) []Line { return say(Warn, "usage: "+u) }

func help(*Game, []string) []Line {
	var out []Line
	for _, group := range helpGroups {
		out = append(out, Line{group.title, Good})
		for _, n := range group.names {
			out = append(out, Line{fmt.Sprintf("  %-7s %s", n, commands[n].about), Plain})
		}
	}
	return append(out, Line{"Also: browser (Ctrl+B), contracts, retry, clear, quit", Dim})
}

func man(g *Game, args []string) []Line {
	if len(args) != 1 {
		return usage("man <command>")
	}
	page, ok := g.base.Man[args[0]]
	if !ok {
		return say(Bad, "No manual entry for "+args[0])
	}
	return text(Plain, page)
}

func hint(g *Game, _ []string) []Line {
	step, ok := g.NextStep()
	if !ok {
		return say(Dim, "Nothing left but the goals. Check them with goals, then exit home.")
	}
	return append(say(Good, step.Text), text(Plain, step.Hint)...)
}

func goals(g *Game, _ []string) []Line {
	var out []Line
	for _, goal := range g.Contract.Goals {
		if g.GoalDone(goal) {
			out = append(out, Line{"[x] " + goal.Text, Good})
			continue
		}
		out = append(out, Line{"[ ] " + goal.Text, Plain})
	}
	return append(out, Line{"Finish back on your own machine.", Dim})
}

func sleep(g *Game, args []string) []Line {
	if len(args) != 1 {
		return usage("sleep <time>, e.g. sleep 3h")
	}
	d, err := parseSleep(args[0])
	if err != nil || d <= 0 {
		return say(Bad, "sleep: invalid time interval '"+args[0]+"'")
	}
	g.spend(cost{time: min(d, g.Remaining())})
	return nil
}

// maxSleep is far past any deadline, and keeps the arithmetic from overflowing.
const maxSleep = 10_000 * 24 * time.Hour

// parseSleep reads a whole number of s, m, h or d; a bare number is seconds.
func parseSleep(s string) (time.Duration, error) {
	unit := time.Second
	units := map[byte]time.Duration{'s': time.Second, 'm': time.Minute, 'h': time.Hour, 'd': 24 * time.Hour}
	if u, ok := units[lastByte(s)]; ok {
		unit, s = u, s[:len(s)-1]
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, err
	}
	return time.Duration(min(n, int(maxSleep/unit))) * unit, nil
}

func lastByte(s string) byte {
	if s == "" {
		return 0
	}
	return s[len(s)-1]
}

func whoami(g *Game, _ []string) []Line { return say(Plain, g.here().user) }

func exit(g *Game, _ []string) []Line {
	if g.atHome() {
		return say(Warn, "You are on your own machine. Type quit to leave the game.")
	}
	name := g.Host().Name
	g.sessions = g.sessions[:len(g.sessions)-1]
	return say(Dim, "Connection to "+name+" closed.")
}

// Complete extends the last word of a line, as Tab does in a shell.
func (g *Game) Complete(line string) string {
	i := strings.LastIndex(line, " ") + 1
	word := line[i:]
	options := g.wordOptions(word)
	if before := strings.TrimSpace(line[:i]); before == "" || strings.HasSuffix(before, "|") {
		options = commandNames()
	}
	var match []string
	for _, o := range options {
		if strings.HasPrefix(o, word) {
			match = append(match, o)
		}
	}
	if len(match) == 0 {
		return line
	}
	done := commonPrefix(match)
	if len(match) == 1 && !strings.HasSuffix(done, "/") {
		done += " "
	}
	return line[:i] + done
}

func commandNames() []string {
	names := []string{"browser", "contracts", "retry", "clear", "quit"}
	for n := range commands {
		names = append(names, n)
	}
	slices.Sort(names)
	return names
}

func (g *Game) wordOptions(word string) []string {
	s := g.here()
	dir := word[:strings.LastIndex(word, "/")+1]
	var out []string
	for _, n := range s.host.list(resolve(s.cwd, homeDir(s.user), dir)) {
		out = append(out, dir+n)
	}
	for _, h := range g.Known() {
		out = append(out, h.IP)
	}
	return out
}

func commonPrefix(words []string) string {
	p := words[0]
	for _, w := range words[1:] {
		for !strings.HasPrefix(w, p) {
			p = p[:len(p)-1]
		}
	}
	return p
}
