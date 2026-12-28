package game

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// split breaks a line into words, honouring quotes. Each | starts a new stage.
func split(line string) ([][]string, error) {
	stages := [][]string{nil}
	var word strings.Builder
	var quote rune
	inWord := false
	endWord := func() {
		if inWord {
			last := len(stages) - 1
			stages[last] = append(stages[last], word.String())
		}
		word.Reset()
		inWord = false
	}
	for _, r := range line {
		switch {
		case quote != 0 && r == quote:
			quote = 0
		case quote != 0:
			word.WriteRune(r)
		case r == '\'' || r == '"':
			quote, inWord = r, true
		case r == ' ' || r == '\t':
			endWord()
		case r == '|':
			endWord()
			stages = append(stages, nil)
		case strings.ContainsRune("<>&;", r):
			return nil, fmt.Errorf("%c is not simulated in this game yet", r)
		default:
			word.WriteRune(r)
			inWord = true
		}
	}
	if quote != 0 {
		return nil, errors.New("unclosed quote")
	}
	endWord()
	return stages, nil
}

// flags separates options from plain arguments. Names in valued take a value,
// written as "-l x", "-lx" or "--name=x". Single letters in plain can be
// combined, so "-ri" means "-r -i".
func flags(args, plain, valued []string) (opts map[string]string, rest []string, err error) {
	opts = map[string]string{}
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, value, hasValue := cutValue(a, valued)
		switch {
		case !strings.HasPrefix(a, "-") || a == "-":
			rest = append(rest, a)
		case slices.Contains(plain, a):
			opts[a] = ""
		case hasValue:
			opts[name] = value
		case slices.Contains(valued, a) && i+1 < len(args):
			i++
			opts[a] = args[i]
		case slices.Contains(valued, a):
			return nil, nil, fmt.Errorf("option %s needs a value", a)
		default:
			letters := expand(a)
			if !containsAll(plain, letters) {
				return nil, nil, fmt.Errorf("option %s is not simulated in this game", a)
			}
			for _, l := range letters {
				opts[l] = ""
			}
		}
	}
	return opts, rest, nil
}

// expand turns -abc into -a, -b and -c.
func expand(arg string) []string {
	var out []string
	for _, r := range arg[1:] {
		out = append(out, "-"+string(r))
	}
	return out
}

func containsAll(set, items []string) bool {
	for _, i := range items {
		if !slices.Contains(set, i) {
			return false
		}
	}
	return true
}

func cutValue(arg string, valued []string) (name, value string, ok bool) {
	for _, v := range valued {
		rest, found := strings.CutPrefix(arg, v)
		if !found || rest == "" {
			continue
		}
		if strings.HasPrefix(v, "--") {
			if rest[0] != '=' {
				continue
			}
			rest = rest[1:]
		}
		return v, rest, true
	}
	return "", "", false
}
