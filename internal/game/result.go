package game

import "strings"

// result is what a command hands back, as in a real shell: normal output, which
// can go down a pipe, errors, which go straight to the screen, and whether it
// failed. A line's Kind only decides its colour.
type result struct {
	out    []Line
	errs   []Line
	failed bool // a non-zero exit status
}

// lines is everything the player sees.
func (r result) lines() []Line { return append(r.errs, r.out...) }

// piped is the output as the next command in a pipe reads it.
func (r result) piped() string {
	var b strings.Builder
	for _, l := range r.out {
		b.WriteString(l.Text + "\n")
	}
	return b.String()
}

// show is a success that prints something.
func show(k Kind, lines ...string) result { return result{out: say(k, lines...)} }

// bad is a failure, and warn is one that tells the player what to do instead.
func bad(msg string) result  { return result{errs: say(Bad, msg), failed: true} }
func warn(msg string) result { return result{errs: say(Warn, msg), failed: true} }

func usage(u string) result { return warn("usage: " + u) }

func fail(cmd string, err error) result { return bad(cmd + ": " + err.Error()) }
