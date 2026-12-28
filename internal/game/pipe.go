package game

import "strings"

// runLine runs a command, or several joined by pipes. As in a real shell, the
// last one decides whether the line failed.
func (g *Game) runLine(line string) result {
	stages, err := split(line)
	if err != nil {
		return fail("sh", err)
	}
	if len(stages) == 1 && len(stages[0]) == 0 {
		return result{}
	}
	if problem := g.checkStages(stages); problem.failed {
		return problem
	}
	defer func() { g.stdin = nil }()
	var last result
	var errs []Line
	for _, args := range stages {
		last = commands[args[0]].run(g, args[1:])
		errs = append(errs, last.errs...)
		piped := last.piped()
		g.stdin = &piped
	}
	last.errs = errs
	return last
}

// checkStages finds mistakes before anything runs.
func (g *Game) checkStages(stages [][]string) result {
	for i, args := range stages {
		if len(args) == 0 {
			return bad("sh: syntax error near |")
		}
		cmd, ok := commands[args[0]]
		switch {
		case !ok:
			return bad(args[0] + ": command not found")
		case g.Status != Playing && !cmd.always:
			return warn("This contract is over. Type retry or contracts.")
		case i > 0 && !cmd.filter:
			return bad(args[0] + ": does not read from a pipe (try help)")
		case len(stages) > 1 && cmd.asks:
			return bad(args[0] + ": asks for a password, so it can't be piped here")
		}
	}
	return result{}
}

// input returns what a filter should read: a named file, or else the pipe.
func (g *Game) input(cmd string, files []string) (string, result) {
	if len(files) > 1 {
		return "", bad(cmd + ": one file at a time in this game")
	}
	if len(files) == 1 {
		body, err := g.open(files[0])
		if err != nil {
			return "", bad(cmd + ": " + files[0] + ": " + err.Error())
		}
		return body, result{}
	}
	if g.stdin == nil {
		return "", warn(cmd + ": give it a file, or pipe something into it")
	}
	return *g.stdin, result{}
}

// toLines splits a body into lines, with none for an empty body.
func toLines(body string) []string {
	if body == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(body, "\n"), "\n")
}
