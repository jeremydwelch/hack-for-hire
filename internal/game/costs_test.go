package game

import (
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// Tuning a cost must also update the places that quote it to people.
func TestDocsQuoteTheRealCosts(t *testing.T) {
	row := func(name string, c cost) string {
		return fmt.Sprintf("| %s | %.0f min | %.0f |", name, c.time.Minutes(), c.noise)
	}
	minutes := func(speed string) string { return fmt.Sprintf("%.0fm", scanCosts[speed].time.Minutes()) }
	quotes := map[string][]string{
		"../../DESIGN.md": {
			row("Web pages and public records", lookupCost),
			row("Careful scan (`nmap -T2`)", scanCosts["2"]),
			row("Normal scan (`nmap`)", scanCosts["3"]),
			row("Fast scan (`nmap -T4`)", scanCosts["4"]),
			row("Also ask for versions (`-sV`)", versionScanCost),
			row("Log in", loginCost),
			row("Each wrong password", wrongPasswordCost),
			row("Guess passwords live (`hydra`)", hydraCost),
			row("Delete a whole login log (`rm`)", deleteLogCost),
			fmt.Sprintf("costs %d times as much", sweepFactor),
			fmt.Sprintf("fades by %d per\nhour", fadePerHour),
			fmt.Sprintf("| 0-%d | Quiet", suspiciousAt-1),
			fmt.Sprintf("| %d-%d | Suspicious", suspiciousAt, huntingAt-1),
			fmt.Sprintf("| %d-%d | Hunting", huntingAt, MaxNoise-1),
			fmt.Sprintf("| %d | You are caught", MaxNoise),
		},
		"../content/base.yaml": {
			"-T2 takes " + minutes("2"),
			"-T4 takes " + minutes("4"),
			fmt.Sprintf("Noise fades by %d an hour", fadePerHour),
		},
	}
	for file, wants := range quotes {
		body, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range wants {
			if !strings.Contains(string(body), want) {
				t.Errorf("%s should say %q", file, want)
			}
		}
	}
}

func TestCostSums(t *testing.T) {
	got := cost{10 * time.Minute, 12}.plus(cost{5 * time.Minute, 5}).times(2)
	if want := (cost{30 * time.Minute, 34}); got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}
