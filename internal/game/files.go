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

func pwd(g *Game, _ []string) []Line { return say(Plain, g.here().cwd) }

func ls(g *Game, args []string) []Line {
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
		return say(Plain, s.host.list(full)...)
	}
	if _, ok := s.host.Files[full]; ok {
		return say(Plain, dir)
	}
	return say(Bad, "ls: "+dir+": "+errMissing.Error())
}

func cd(g *Game, args []string) []Line {
	s, dir := g.here(), "~"
	if len(args) > 0 {
		dir = args[0]
	}
	full := s.abs(dir)
	if s.host.isDir(full) {
		s.cwd = full
		return nil
	}
	err := errMissing
	if _, ok := s.host.Files[full]; ok {
		err = errNotDir
	}
	return say(Bad, "cd: "+dir+": "+err.Error())
}

func cat(g *Game, args []string) []Line {
	if len(args) == 0 {
		body, problem := g.input("cat", nil)
		if problem != nil {
			return problem
		}
		return say(Plain, toLines(body)...)
	}
	var out []Line
	for _, a := range args {
		body, err := g.open(a)
		if err != nil {
			out = append(out, say(Bad, "cat: "+a+": "+err.Error())...)
			continue
		}
		out = append(out, text(Plain, body)...)
	}
	return out
}

func grep(g *Game, args []string) []Line {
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
		return say(Bad, "grep: invalid pattern")
	}
	keep := func(l string) bool { return re.MatchString(l) != invert }
	if tree && len(rest) == 2 {
		return g.grepTree(keep, rest[1])
	}
	body, problem := g.input("grep", rest[1:])
	if problem != nil {
		return problem
	}
	return say(Plain, matching(keep, body)...)
}

func (g *Game) grepTree(keep func(string) bool, dir string) []Line {
	s := g.here()
	root := strings.TrimSuffix(s.abs(dir), "/")
	var names []string
	for f := range s.host.Files {
		if f == root || strings.HasPrefix(f, root+"/") {
			names = append(names, f)
		}
	}
	if len(names) == 0 {
		return say(Bad, "grep: "+dir+": "+errMissing.Error())
	}
	slices.Sort(names)
	var out []Line
	for _, f := range names {
		body, err := s.host.read(s.user, f)
		if err != nil {
			out = append(out, say(Bad, "grep: "+f+": "+err.Error())...)
			continue
		}
		for _, l := range matching(keep, body) {
			out = append(out, Line{f + ":" + l, Plain})
		}
	}
	return out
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

func rm(g *Game, args []string) []Line {
	if len(args) != 1 {
		return usage("rm <file>")
	}
	s := g.here()
	full := s.abs(args[0])
	if _, err := s.host.read(s.user, full); err != nil {
		return say(Bad, "rm: cannot remove '"+args[0]+"': "+err.Error())
	}
	delete(s.host.Files, full)
	g.noteClean(s.host)
	if full == AuthLog && !g.atHome() {
		g.spend(deleteLogCost)
		return say(Warn, "A missing log is a clue in itself. "+deleteLogCost.note())
	}
	return nil
}

var deleteScript = regexp.MustCompile(`^/(.+)/d$`)

// sed supports the one form that matters here: sed -i '/pattern/d' file.
func sed(g *Game, args []string) []Line {
	opts, rest, err := flags(args, []string{"-i"}, nil)
	if err != nil {
		return fail("sed", err)
	}
	if _, ok := opts["-i"]; !ok || len(rest) != 2 {
		return usage("sed -i '/pattern/d' <file>")
	}
	script := deleteScript.FindStringSubmatch(rest[0])
	if script == nil {
		return say(Bad, "sed: only '/pattern/d' is simulated in this game")
	}
	re, err := regexp.Compile(script[1])
	if err != nil {
		return say(Bad, "sed: invalid pattern")
	}
	s := g.here()
	full := s.abs(rest[1])
	body, err := s.host.read(s.user, full)
	if err != nil {
		return say(Bad, "sed: can't read "+rest[1]+": "+err.Error())
	}
	s.host.Files[full] = without(re, body)
	g.noteClean(s.host)
	return nil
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
