package game

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type Status int

const (
	Playing Status = iota
	Failed
	Won
)

// Kind tells the UI how a line should look.
type Kind int

const (
	Plain Kind = iota
	Dim
	Good
	Warn
	Bad
)

type Line struct {
	Text string
	Kind Kind
}

type session struct {
	host *Host
	user string
	cwd  string
}

// Game is one attempt at a contract.
type Game struct {
	Contract Contract
	Status   Status
	Noise    float64 // 0 to MaxNoise: how alarmed the admins are

	base     Base
	home     *Host
	hosts    []*Host
	sessions []session // the last one is where commands run
	clock    time.Duration
	events   map[string]bool
	pending  func(string) []Line // set while a command waits for a password
	stdin    *string             // what the previous command piped in, if any
}

func New(b Base, c Contract) *Game {
	home := newHost(HostSpec{Name: "home", IP: b.IP, Files: b.Home, Users: map[string]string{"you": ""}})
	home.Files["/home/you/brief.txt"] = c.Brief
	g := &Game{Contract: c, base: b, home: home, events: map[string]bool{}}
	g.sessions = []session{{home, "you", homeDir("you")}}
	for _, s := range c.Hosts {
		h := newHost(s)
		h.Seen = slices.Contains(c.Targets, h.Name)
		g.hosts = append(g.hosts, h)
	}
	return g
}

func (g *Game) here() *session { return &g.sessions[len(g.sessions)-1] }

func (g *Game) atHome() bool { return len(g.sessions) == 1 }

// Host returns the machine commands run on.
func (g *Game) Host() *Host { return g.here().host }

// Known returns the hosts on the map.
func (g *Game) Known() []*Host {
	var out []*Host
	for _, h := range g.hosts {
		if h.Seen {
			out = append(out, h)
		}
	}
	return out
}

// Masked reports whether the next line is a password.
func (g *Game) Masked() bool { return g.pending != nil }

// Cancel gives up on a password prompt.
func (g *Game) Cancel() { g.pending = nil }

func (g *Game) Prompt() string {
	if g.Masked() {
		return "password: "
	}
	s := g.here()
	cwd := s.cwd
	if rest, ok := strings.CutPrefix(cwd, homeDir(s.user)); ok && (rest == "" || rest[0] == '/') {
		cwd = "~" + rest
	}
	return fmt.Sprintf("%s@%s:%s$ ", s.user, s.host.Name, cwd)
}

func (g *Game) Intro() []Line {
	return append(text(Plain, g.Contract.Brief),
		Line{"", Plain}, Line{"Stuck? Type hint, help or man <command>. Ctrl+B opens your web browser.", Dim})
}

// Exec runs one typed line, or answers a password prompt with it.
func (g *Game) Exec(line string) []Line {
	return g.watch(func() []Line { return g.dispatch(line) })
}

// watch runs an action, then reports what it cost and whether it ended the contract.
func (g *Game) watch(action func() []Line) []Line {
	clock, level := g.clock, g.Alert()
	out := action()
	out = append(out, g.reportTime(g.clock-clock)...)
	out = append(out, g.reportAlert(level)...)
	return append(out, g.checkEnd()...)
}

func (g *Game) dispatch(line string) []Line {
	if answer := g.pending; answer != nil {
		g.pending = nil
		return answer(line)
	}
	return g.runLine(line)
}

// did records an event for the guide.
func (g *Game) did(parts ...string) { g.events[strings.Join(parts, " ")] = true }

// NextStep returns the step after the last one done, so shortcuts skip ahead.
func (g *Game) NextStep() (Step, bool) {
	next := 0
	for i, s := range g.Contract.Steps {
		if g.events[s.When] {
			next = i + 1
		}
	}
	if next >= len(g.Contract.Steps) {
		return Step{}, false
	}
	return g.Contract.Steps[next], true
}

func (g *Game) GoalDone(goal Goal) bool {
	h := g.find(goal.Host)
	if goal.Type == GoalClean {
		return h.clean()
	}
	want := g.original(goal)
	for _, body := range g.home.Files {
		if body == want {
			return true
		}
	}
	return false
}

func (g *Game) original(goal Goal) string {
	for _, h := range g.Contract.Hosts {
		if h.Name == goal.Host {
			return h.Files[goal.File]
		}
	}
	return ""
}

func (g *Game) checkEnd() []Line {
	if g.Status != Playing {
		return nil
	}
	if g.Noise >= MaxNoise {
		return g.lose("The admins pulled the plug and called the police. Contract failed.")
	}
	if g.Remaining() == 0 {
		return g.lose("The deadline has passed. The client hired someone else.")
	}
	if !g.atHome() {
		return nil
	}
	for _, goal := range g.Contract.Goals {
		if !g.GoalDone(goal) {
			return nil
		}
	}
	g.Status = Won
	out := say(Good, "", fmt.Sprintf("CONTRACT COMPLETE  +$%d", g.Contract.Pay))
	out = append(out, text(Plain, g.Contract.Success)...)
	return append(out, Line{"Type contracts to pick another job.", Dim})
}

func (g *Game) lose(why string) []Line {
	g.Status = Failed
	g.pending = nil
	return say(Bad, "", why, "Type retry to start over, or contracts to pick another job.")
}

func (g *Game) find(name string) *Host {
	for _, h := range g.hosts {
		if h.is(name) {
			return h
		}
	}
	return nil
}

// reach finds a host that the current machine can talk to, and puts it on the map.
func (g *Game) reach(name string) *Host {
	h := g.find(name)
	if h == nil || !g.canReach(h) {
		return nil
	}
	h.Seen = true
	return h
}

func (g *Game) canReach(h *Host) bool { return h.reachableFrom(g.Host()) }

func (h *Host) reachableFrom(from *Host) bool {
	return h.Behind == "" || h.Behind == from.Name || h == from
}

// addressTo is the address h sees when the current machine connects to it.
func (g *Game) addressTo(h *Host) string {
	if from := g.Host(); h.Behind != "" && from.InsideIP != "" {
		return from.InsideIP
	}
	return g.Host().IP
}

func say(k Kind, lines ...string) []Line {
	out := make([]Line, len(lines))
	for i, l := range lines {
		out[i] = Line{l, k}
	}
	return out
}

func text(k Kind, s string) []Line {
	return say(k, strings.Split(strings.TrimRight(s, "\n"), "\n")...)
}

func fail(cmd string, err error) []Line { return say(Bad, cmd+": "+err.Error()) }
