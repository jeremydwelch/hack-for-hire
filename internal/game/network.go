package game

import (
	"errors"
	"fmt"
	"net/netip"
	"path"
	"slices"
	"strings"
	"time"
)

func whois(g *Game, args []string) []Line {
	if len(args) != 1 {
		return usage("whois <domain>")
	}
	g.spend(time.Minute, 0)
	record, ok := g.Contract.Whois[args[0]]
	if !ok {
		return say(Bad, "No match for domain "+args[0]+".")
	}
	g.did("whois", args[0])
	return text(Plain, record)
}

func dig(g *Game, args []string) []Line {
	_, rest, err := flags(args, nil, nil)
	if err != nil {
		return fail("dig", err)
	}
	if len(rest) != 1 {
		return usage("dig <domain>")
	}
	g.spend(time.Minute, 0)
	h := g.find(rest[0])
	if h == nil || h.Domain != rest[0] {
		return say(Bad, ";; no answer for "+rest[0])
	}
	h.Seen = true
	g.did("dig", h.Domain)
	return say(Plain, ";; ANSWER SECTION:", fmt.Sprintf("%s.  3600  IN  A  %s", h.Domain, h.IP))
}

// scanCost is the central trade: slow scans are quiet, fast scans are loud.
var scanCost = map[string]struct {
	time  time.Duration
	noise float64
}{
	"1": {4 * time.Hour, 1},
	"2": {45 * time.Minute, 3},
	"3": {10 * time.Minute, 12},
	"4": {2 * time.Minute, 25},
	"5": {time.Minute, 40},
}

func nmap(g *Game, args []string) []Line {
	opts, rest, err := flags(args, []string{"-sV"}, []string{"-T"})
	if err != nil {
		return fail("nmap", err)
	}
	if len(rest) != 1 {
		return usage("nmap [-sV] [-T1..-T5] <host or network>")
	}
	timing, given := opts["-T"]
	if !given {
		timing = "3"
	}
	cost, ok := scanCost[timing]
	if !ok {
		return say(Bad, "nmap: timing must be -T1 to -T5")
	}
	hosts, err := g.scanTargets(rest[0])
	if err != nil {
		return fail("nmap", err)
	}
	_, versions := opts["-sV"]
	if versions {
		cost.time += 5 * time.Minute
		cost.noise += 5
	}
	if strings.Contains(rest[0], "/") { // sweeping a network costs double
		cost.time *= 2
		cost.noise *= 2
	}
	g.spend(cost.time, cost.noise)
	if len(hosts) == 0 {
		return say(Plain, "Nmap done: 0 hosts up")
	}
	var out []Line
	for _, h := range hosts {
		h.Seen, h.Scanned = true, true
		g.did("nmap", h.Name)
		out = append(out, scanReport(h, versions)...)
	}
	return append(out, Line{fmt.Sprintf("Nmap done: %d host(s) up  (noise +%.0f)", len(hosts), cost.noise), Dim})
}

func (g *Game) scanTargets(target string) ([]*Host, error) {
	if !strings.Contains(target, "/") {
		if h := g.reach(target); h != nil {
			return []*Host{h}, nil
		}
		return nil, nil
	}
	network, err := netip.ParsePrefix(target)
	if err != nil {
		return nil, fmt.Errorf("bad network %q", target)
	}
	var out []*Host
	for _, h := range g.hosts {
		ip, err := netip.ParseAddr(h.IP)
		if err == nil && network.Contains(ip) && g.canReach(h) {
			out = append(out, h)
		}
	}
	return out, nil
}

func scanReport(h *Host, versions bool) []Line {
	out := say(Good, fmt.Sprintf("Nmap scan report for %s (%s)", h.Name, h.IP))
	out = append(out, Line{"PORT      STATE  SERVICE", Dim})
	for _, p := range h.Ports {
		row := fmt.Sprintf("%-9s open   %-8s", fmt.Sprintf("%d/tcp", p.Number), p.Service)
		if versions {
			row += " " + p.Version
		}
		out = append(out, Line{strings.TrimRight(row, " "), Plain})
	}
	return out
}

func curl(g *Game, args []string) []Line {
	opts, rest, err := flags(args, []string{"-s", "-O"}, nil)
	if err != nil {
		return fail("curl", err)
	}
	if len(rest) != 1 {
		return usage("curl [-O] http://<host>/<path>")
	}
	page, body, err := g.fetch(g.Host(), rest[0])
	if err != nil {
		return fail("curl", err)
	}
	if _, saveIt := opts["-O"]; !saveIt {
		return text(Plain, body)
	}
	if strings.HasSuffix(page, "/") {
		return say(Bad, "curl: (23) that page has no file name to save as")
	}
	if err := g.save(".", path.Base(page), body); err != nil {
		return fail("curl", err)
	}
	return say(Good, "Saved "+path.Base(page))
}

// login asks for a password and calls then once it is right.
func (g *Game) login(target string, then func(h *Host, user string) []Line) []Line {
	user, name, ok := strings.Cut(target, "@")
	if !ok || user == "" {
		return say(Bad, "say who to log in as: user@host")
	}
	g.spend(time.Minute, 0)
	h := g.reach(name)
	if h == nil {
		return say(Bad, "ssh: connect to host "+name+" port 22: Connection timed out")
	}
	if !h.runs("ssh") {
		return say(Bad, "ssh: connect to host "+name+" port 22: Connection refused")
	}
	g.pending = g.checkPassword(h, user, 3, then)
	return nil
}

func (g *Game) checkPassword(h *Host, user string, tries int, then func(*Host, string) []Line) func(string) []Line {
	return func(typed string) []Line {
		if want, ok := h.Users[user]; ok && typed == want {
			h.Access = true
			h.record(fmt.Sprintf("sshd: Accepted password for %s from %s", user, g.addressTo(h)))
			return then(h, user)
		}
		h.record(fmt.Sprintf("sshd: Failed password for %s from %s", user, g.addressTo(h)))
		g.spend(0, 6)
		if tries == 1 {
			return say(Bad, user+"@"+h.Name+": Permission denied (publickey,password).")
		}
		g.pending = g.checkPassword(h, user, tries-1, then)
		return say(Bad, "Permission denied, please try again. (noise +6)")
	}
}

func ssh(g *Game, args []string) []Line {
	if len(args) != 1 {
		return usage("ssh <user>@<host>")
	}
	return g.login(args[0], func(h *Host, user string) []Line {
		g.sessions = append(g.sessions, session{h, user, homeDir(user)})
		g.did("ssh", h.Name)
		return say(Good, "Welcome to "+h.Name+".")
	})
}

func scp(g *Game, args []string) []Line {
	if len(args) != 2 {
		return usage("scp <user>@<host>:<file> <where to save it>")
	}
	target, file, ok := strings.Cut(args[0], ":")
	if !ok {
		return say(Warn, "scp: only copying from another machine is simulated: scp user@host:file .")
	}
	return g.login(target, func(h *Host, user string) []Line {
		full := resolve(homeDir(user), homeDir(user), file)
		body, err := h.read(user, full)
		if err != nil {
			return say(Bad, "scp: "+file+": "+err.Error())
		}
		if err := g.save(args[1], path.Base(full), body); err != nil {
			return say(Bad, "scp: "+args[1]+": "+err.Error())
		}
		g.did("scp", h.Name, full)
		return say(Good, fmt.Sprintf("%s  100%%  %d bytes", path.Base(full), len(body)))
	})
}

const (
	hydraTime  = 20 * time.Minute
	hydraNoise = 45
)

func hydra(g *Game, args []string) []Line {
	opts, rest, err := flags(args, nil, []string{"-l", "-P"})
	if err != nil {
		return fail("hydra", err)
	}
	if opts["-l"] == "" || opts["-P"] == "" || len(rest) != 1 || !strings.HasPrefix(rest[0], "ssh://") {
		return usage("hydra -l <user> -P <wordlist> ssh://<host>")
	}
	words, err := g.wordlist(opts["-P"])
	if err != nil {
		return say(Bad, "hydra: "+opts["-P"]+": "+err.Error())
	}
	h := g.reach(strings.TrimPrefix(rest[0], "ssh://"))
	if h == nil || !h.runs("ssh") {
		return say(Bad, "hydra: could not connect to "+rest[0])
	}
	if g.Alert() == Hunting {
		return say(Bad, "hydra: connection refused. The admins are blocking password guessing.")
	}
	user := opts["-l"]
	g.spend(hydraTime, hydraNoise)
	h.record(fmt.Sprintf("sshd: %d failed passwords for %s from %s", len(words), user, g.addressTo(h)))
	if pass, ok := h.Users[user]; ok && slices.Contains(words, pass) {
		g.did("hydra", h.Name)
		return say(Good, fmt.Sprintf("[22][ssh] host: %s  login: %s  password: %s  (noise +%d)", h.IP, user, pass, hydraNoise))
	}
	return say(Warn, fmt.Sprintf("0 valid passwords found  (noise +%d)", hydraNoise))
}

func john(g *Game, args []string) []Line {
	opts, rest, err := flags(args, nil, []string{"--wordlist"})
	if err != nil {
		return fail("john", err)
	}
	if !g.atHome() {
		return say(Bad, "john: command not found (it is on your own machine)")
	}
	if opts["--wordlist"] == "" || len(rest) != 1 {
		return usage("john --wordlist=<wordlist> <file with hashes>")
	}
	words, err := g.wordlist(opts["--wordlist"])
	if err != nil {
		return say(Bad, "john: "+opts["--wordlist"]+": "+err.Error())
	}
	body, err := g.open(rest[0])
	if err != nil {
		return say(Bad, "john: "+rest[0]+": "+err.Error())
	}
	hashes := g.hashesIn(body)
	if len(hashes) == 0 {
		return say(Bad, "No password hashes loaded")
	}
	g.spend(min(g.crackTime(opts["--wordlist"]), g.Remaining()), 0)
	return g.crack(hashes, words)
}

type userHash struct{ user, hash string }

func (g *Game) hashesIn(body string) []userHash {
	var out []userHash
	for _, l := range strings.Split(body, "\n") {
		fields := strings.Split(l, ":")
		if len(fields) < 2 {
			continue
		}
		if _, ok := g.Contract.Hashes[fields[1]]; ok {
			out = append(out, userHash{fields[0], fields[1]})
		}
	}
	return out
}

func (g *Game) crack(hashes []userHash, words []string) []Line {
	var out []Line
	for _, h := range hashes {
		pass := g.Contract.Hashes[h.hash]
		if slices.Contains(words, pass) {
			g.did("john", h.user)
			out = append(out, Line{fmt.Sprintf("%-16s (%s)", pass, h.user), Good})
		}
	}
	return append(out, Line{fmt.Sprintf("%d of %d hashes cracked", len(out), len(hashes)), Plain})
}

func (g *Game) crackTime(list string) time.Duration {
	if d, ok := g.base.Wordlists[g.here().abs(list)]; ok {
		return d
	}
	return time.Minute
}

// wordlist reads one word per line; lines starting with # are notes.
func (g *Game) wordlist(p string) ([]string, error) {
	body, err := g.open(p)
	if err != nil {
		return nil, err
	}
	var words []string
	for _, w := range strings.Fields(stripNotes(body)) {
		words = append(words, w)
	}
	if len(words) == 0 {
		return nil, errors.New("empty wordlist")
	}
	return words, nil
}

func stripNotes(body string) string {
	var keep []string
	for _, l := range strings.Split(body, "\n") {
		if !strings.HasPrefix(l, "#") {
			keep = append(keep, l)
		}
	}
	return strings.Join(keep, "\n")
}
