package game

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func sortLines(g *Game, args []string) []Line {
	opts, files, err := flags(args, []string{"-r", "-n", "-rn", "-nr"}, nil)
	if err != nil {
		return fail("sort", err)
	}
	body, problem := g.input("sort", files)
	if problem != nil {
		return problem
	}
	_, both := first(opts, "-rn", "-nr")
	_, numeric := opts["-n"]
	_, reverse := opts["-r"]
	return say(Plain, sorted(toLines(body), numeric || both, reverse || both)...)
}

func sorted(lines []string, numeric, reverse bool) []string {
	slices.SortFunc(lines, func(a, b string) int {
		order := strings.Compare(a, b)
		if numeric {
			order = cmp.Or(cmp.Compare(leadingNumber(a), leadingNumber(b)), order)
		}
		if reverse {
			return -order
		}
		return order
	})
	return lines
}

func leadingNumber(s string) int {
	s = strings.TrimLeft(s, " ")
	end := strings.IndexFunc(s, func(r rune) bool { return r < '0' || r > '9' })
	if end < 0 {
		end = len(s)
	}
	n, _ := strconv.Atoi(s[:end]) // no number counts as 0, as in sort
	return n
}

// first returns the value of the first name that is set.
func first(opts map[string]string, names ...string) (string, bool) {
	for _, n := range names {
		if v, ok := opts[n]; ok {
			return v, true
		}
	}
	return "", false
}

func uniq(g *Game, args []string) []Line {
	opts, files, err := flags(args, []string{"-c"}, nil)
	if err != nil {
		return fail("uniq", err)
	}
	body, problem := g.input("uniq", files)
	if problem != nil {
		return problem
	}
	_, count := opts["-c"]
	return say(Plain, collapse(toLines(body), count)...)
}

// collapse merges equal neighbours, which is why uniq needs sorted input.
func collapse(lines []string, count bool) []string {
	var out []string
	for i := 0; i < len(lines); {
		n := 1
		for i+n < len(lines) && lines[i+n] == lines[i] {
			n++
		}
		row := lines[i]
		if count {
			row = fmt.Sprintf("%7d %s", n, row)
		}
		out = append(out, row)
		i += n
	}
	return out
}

func wc(g *Game, args []string) []Line {
	_, files, err := flags(args, []string{"-l"}, nil)
	if err != nil {
		return fail("wc", err)
	}
	if len(args) == len(files) {
		return usage("wc -l [file]")
	}
	body, problem := g.input("wc", files)
	if problem != nil {
		return problem
	}
	return say(Plain, strconv.Itoa(len(toLines(body))))
}

func head(g *Game, args []string) []Line {
	return g.slice("head", args, func(lines []string, n int) []string { return lines[:n] })
}

func tail(g *Game, args []string) []Line {
	return g.slice("tail", args, func(lines []string, n int) []string { return lines[len(lines)-n:] })
}

func (g *Game) slice(cmd string, args []string, pick func([]string, int) []string) []Line {
	opts, files, err := flags(args, nil, []string{"-n"})
	if err != nil {
		return fail(cmd, err)
	}
	n := 10
	if v, ok := opts["-n"]; ok {
		if n, err = strconv.Atoi(v); err != nil || n < 0 {
			return say(Bad, cmd+": invalid number of lines: '"+v+"'")
		}
	}
	body, problem := g.input(cmd, files)
	if problem != nil {
		return problem
	}
	lines := toLines(body)
	return say(Plain, pick(lines, min(n, len(lines)))...)
}

func cut(g *Game, args []string) []Line {
	opts, files, err := flags(args, nil, []string{"-d", "-f"})
	if err != nil {
		return fail("cut", err)
	}
	field, err := strconv.Atoi(opts["-f"])
	if err != nil || field < 1 {
		return usage("cut -d '<separator>' -f <field number> [file]")
	}
	sep, ok := opts["-d"]
	if !ok {
		sep = "\t"
	}
	if len([]rune(sep)) != 1 {
		return say(Bad, "cut: the delimiter must be a single character")
	}
	body, problem := g.input("cut", files)
	if problem != nil {
		return problem
	}
	return say(Plain, column(toLines(body), sep, field)...)
}

// column picks one field per line. Lines without the separator pass through, as in cut.
func column(lines []string, sep string, field int) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		parts := strings.Split(l, sep)
		switch {
		case len(parts) == 1:
			out[i] = l
		case field <= len(parts):
			out[i] = parts[field-1]
		}
	}
	return out
}
