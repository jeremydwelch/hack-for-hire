package game

import (
	"fmt"
	"time"
)

// MaxNoise ends the contract. Noise fades by fadePerHour of game time.
const (
	MaxNoise    = 100
	fadePerHour = 2
	dayStart    = 9 * time.Hour
)

// Alert is how the admins are reacting to the noise.
type Alert int

const (
	Quiet Alert = iota
	Suspicious
	Hunting
)

func (a Alert) String() string { return [...]string{"quiet", "suspicious", "hunting"}[a] }

func (g *Game) Alert() Alert {
	switch {
	case g.Noise >= 60:
		return Hunting
	case g.Noise >= 30:
		return Suspicious
	}
	return Quiet
}

// spend passes game time, letting noise fade, and then adds the noise just made.
func (g *Game) spend(d time.Duration, noise float64) {
	g.clock += d
	g.Noise = max(0, g.Noise-fadePerHour*d.Hours())
	g.Noise = min(MaxNoise, g.Noise+noise)
}

func (g *Game) Remaining() time.Duration { return max(0, g.Contract.Deadline-g.clock) }

// Clock shows game time, starting on day 1 at 09:00.
func (g *Game) Clock() string {
	t := dayStart + g.clock
	day := int(t/(24*time.Hour)) + 1
	return fmt.Sprintf("Day %d %02d:%02d", day, int(t.Hours())%24, int(t.Minutes())%60)
}

func (g *Game) reportTime(d time.Duration) []Line {
	if d < 10*time.Minute {
		return nil
	}
	return say(Dim, fmt.Sprintf("[%s later: %s]", Span(d), g.Clock()))
}

func (g *Game) reportAlert(before Alert) []Line {
	now := g.Alert()
	if now <= before {
		return nil
	}
	if now == Hunting {
		return say(Bad, "!! The admins are hunting you. SSH now blocks password guessing.")
	}
	return say(Warn, "! Someone noticed. The admins are reading their logs.")
}

// Span prints a duration in days, hours and minutes.
func Span(d time.Duration) string {
	days, hours, mins := int(d/(24*time.Hour)), int(d.Hours())%24, int(d.Minutes())%60
	switch {
	case days > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case hours > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}
