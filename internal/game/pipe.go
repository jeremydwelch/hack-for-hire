package game

import "strings"

// runLine runs a command, or several joined by pipes.
func (g *Game) runLine(line string) []Line {
	stages, err := split(line)
	if err != nil {
		return fail("sh", err)
	}
	if len(stages) == 1 && len(stages[0]) == 0 {
		return nil
	}
	if problem := g.checkStages(stages); problem != nil {
		return problem
	}
	defer func() { g.stdin = nil }()
	var errs []Line
	for i, args := range stages {
		out := commands[args[0]].run(g, args[1:])
		if i == len(stages)-1 {
			return append(errs, out...)
		}
		var piped string
		piped, out = divide(out)
		g.stdin = &piped
		errs = append(errs, out...)
	}
	return errs
}

// checkStages finds mistakes before anything runs.
func (g *Game) checkStages(stages [][]string) []Line {
	for i, args := range stages {
		if len(args) == 0 {
			return say(Bad, "sh: syntax error near |")
		}
		cmd, ok := commands[args[0]]
		switch {
		case !ok:
			return say(Bad, args[0]+": command not found")
		case g.Status != Playing && !cmd.always:
			return say(Warn, "This contract is over. Type retry or contracts.")
		case i > 0 && !cmd.filter:
			return say(Bad, args[0]+": does not read from a pipe (try help)")
		case len(stages) > 1 && cmd.asks:
			return say(Bad, args[0]+": asks for a password, so it can't be piped here")
		}
	}
	return nil
}

// divide splits output into what goes down the pipe and the errors, which
// go straight to the screen, as they do in a real shell.
func divide(out []Line) (piped string, errs []Line) {
	var b strings.Builder
	for _, l := range out {
		if l.Kind == Bad || l.Kind == Warn {
			errs = append(errs, l)
			continue
		}
		b.WriteString(l.Text + "\n")
	}
	return b.String(), errs
}

// input returns what a filter should read: a named file, or else the pipe.
func (g *Game) input(cmd string, files []string) (string, []Line) {
	if len(files) > 1 {
		return "", say(Bad, cmd+": one file at a time in this game")
	}
	if len(files) == 1 {
		body, err := g.open(files[0])
		if err != nil {
			return "", say(Bad, cmd+": "+files[0]+": "+err.Error())
		}
		return body, nil
	}
	if g.stdin == nil {
		return "", say(Warn, cmd+": give it a file, or pipe something into it")
	}
	return *g.stdin, nil
}

// toLines splits a body into lines, with none for an empty body.
func toLines(body string) []string {
	if body == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(body, "\n"), "\n")
}
