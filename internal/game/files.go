package game

import (
	"path"
	"regexp"
	"slices"
	"strings"
)

func (s *session) abs(p string) string { return resolve(s.cwd, homeDir(s.user), p) }

// open reads a file as the current user and notes that the player saw it.
func (g *Game) open(p string) (string, error) {
	s := g.here()
	full := s.abs(p)
	body, err := s.host.read(s.user, full)
	if err == nil {
		g.did(verbRead, s.host.Name, full)
	}
	return body, err
}

func pwd(g *Game, _ []string) result { return show(Plain, g.here().cwd) }

func ls(g *Game, args []string) result {
	_, rest, err := flags(args, nil, nil)
	if err != nil {
		return fail("ls", err)
	}
	s, dir := g.here(), "."
	if len(rest) > 0 {
		dir = rest[0]
	}
	full := s.abs(dir)
	if s.host.isDir(full) {
		return show(Plain, s.host.list(full)...)
	}
	if _, ok := s.host.Files[full]; ok {
		return show(Plain, dir)
	}
	return bad("ls: " + dir + ": " + errMissing.Error())
}

func cd(g *Game, args []string) result {
	s, dir := g.here(), "~"
	if len(args) > 0 {
		dir = args[0]
	}
	full := s.abs(dir)
	if s.host.isDir(full) {
		s.cwd = full
		return result{}
	}
	err := errMissing
	if _, ok := s.host.Files[full]; ok {
		err = errNotDir
	}
	return bad("cd: " + dir + ": " + err.Error())
}

func cat(g *Game, args []string) result {
	if len(args) == 0 {
		body, problem := g.input("cat", nil)
		if problem.failed {
			return problem
		}
		return show(Plain, toLines(body)...)
	}
	var r result
	for _, a := range args {
		body, err := g.open(a)
		if err != nil {
			r.errs = append(r.errs, Line{"cat: " + a + ": " + err.Error(), Bad})
			r.failed = true
			continue
		}
		r.out = append(r.out, text(Plain, body)...)
	}
	return r
}

func grep(g *Game, args []string) result {
	opts, rest, err := flags(args, []string{"-r", "-i", "-v"}, nil)
	if err != nil {
		return fail("grep", err)
	}
	if len(rest) == 0 {
		return usage("grep [-r] [-i] [-v] <pattern> [file or directory]")
	}
	_, tree := opts["-r"]
	_, anyCase := opts["-i"]
	_, invert := opts["-v"]
	pattern := rest[0]
	if anyCase {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return bad("grep: invalid pattern")
	}
	keep := func(l string) bool { return re.MatchString(l) != invert }
	if tree && len(rest) == 2 {
		return g.grepTree(keep, rest[1])
	}
	body, problem := g.input("grep", rest[1:])
	if problem.failed {
		return problem
	}
	return found(matching(keep, body))
}

// found reports matches. Finding none counts as a failure, as in grep.
func found(lines []string) result {
	return result{out: say(Plain, lines...), failed: len(lines) == 0}
}

func (g *Game) grepTree(keep func(string) bool, dir string) result {
	s := g.here()
	root := strings.TrimSuffix(s.abs(dir), "/")
	var names []string
	for f := range s.host.Files {
		if f == root || strings.HasPrefix(f, root+"/") {
			names = append(names, f)
		}
	}
	if len(names) == 0 {
		return bad("grep: " + dir + ": " + errMissing.Error())
	}
	slices.Sort(names)
	var lines []string
	var errs []Line
	for _, f := range names {
		body, err := s.host.read(s.user, f)
		if err != nil {
			errs = append(errs, Line{"grep: " + f + ": " + err.Error(), Bad})
			continue
		}
		for _, l := range matching(keep, body) {
			lines = append(lines, f+":"+l)
		}
	}
	r := found(lines)
	r.errs, r.failed = errs, r.failed || len(errs) > 0
	return r
}

func matching(keep func(string) bool, body string) []string {
	var out []string
	for _, l := range toLines(body) {
		if keep(l) {
			out = append(out, l)
		}
	}
	return out
}

func rm(g *Game, args []string) result {
	if len(args) != 1 {
		return usage("rm <file>")
	}
	s := g.here()
	full := s.abs(args[0])
	if _, err := s.host.read(s.user, full); err != nil {
		return bad("rm: cannot remove '" + args[0] + "': " + err.Error())
	}
	delete(s.host.Files, full)
	g.noteClean(s.host)
	if full == AuthLog && !g.atHome() {
		g.spend(deleteLogCost)
		return result{errs: say(Warn, "A missing log is a clue in itself. "+deleteLogCost.note())}
	}
	return result{}
}

var deleteScript = regexp.MustCompile(`^/(.+)/d$`)

// sed supports the one form that matters here: sed -i '/pattern/d' file.
func sed(g *Game, args []string) result {
	opts, rest, err := flags(args, []string{"-i"}, nil)
	if err != nil {
		return fail("sed", err)
	}
	if _, ok := opts["-i"]; !ok || len(rest) != 2 {
		return usage("sed -i '/pattern/d' <file>")
	}
	script := deleteScript.FindStringSubmatch(rest[0])
	if script == nil {
		return bad("sed: only '/pattern/d' is simulated in this game")
	}
	re, err := regexp.Compile(script[1])
	if err != nil {
		return bad("sed: invalid pattern")
	}
	s := g.here()
	full := s.abs(rest[1])
	body, err := s.host.read(s.user, full)
	if err != nil {
		return bad("sed: can't read " + rest[1] + ": " + err.Error())
	}
	s.host.Files[full] = without(re, body)
	g.noteClean(s.host)
	return result{}
}

// noteClean records that the player's traces are gone from h, however they did it.
func (g *Game) noteClean(h *Host) {
	if h.clean() {
		g.did(verbClean, h.Name)
	}
}

func without(re *regexp.Regexp, body string) string {
	var b strings.Builder
	for _, l := range strings.SplitAfter(body, "\n") {
		if !re.MatchString(strings.TrimSuffix(l, "\n")) {
			b.WriteString(l)
		}
	}
	return b.String()
}

// save writes a file on the current machine; dest may be a directory.
func (g *Game) save(dest, name, body string) error {
	s := g.here()
	full := s.abs(dest)
	if s.host.isDir(full) {
		full = path.Join(full, name)
	}
	if !s.host.isDir(path.Dir(full)) {
		return errMissing
	}
	s.host.Files[full] = body
	return nil
}
