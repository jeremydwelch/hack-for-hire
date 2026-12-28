package game

import (
	"fmt"
	"time"
)

// Every number a player pays or is judged by lives in this file, except how long
// each wordlist takes to crack, which is with the wordlists in base.yaml.
// DESIGN.md and the man pages quote some of them; a test checks that they agree.

const (
	MaxNoise     = 100 // the contract fails
	huntingAt    = 60
	suspiciousAt = 30
	fadePerHour  = 2 // noise lost per hour of game time
)

// cost is what an action takes: game time, noise or both.
type cost struct {
	time  time.Duration
	noise float64
}

// scanCosts is the central trade: slow scans are quiet, fast scans are loud.
var scanCosts = map[string]cost{
	"1": {4 * time.Hour, 1},
	"2": {45 * time.Minute, 3},
	"3": {10 * time.Minute, 12},
	"4": {2 * time.Minute, 25},
	"5": {time.Minute, 40},
}

const sweepFactor = 2 // scanning a whole network multiplies the cost

var (
	versionScanCost   = cost{5 * time.Minute, 5} // added by nmap -sV
	lookupCost        = cost{time: time.Minute}  // whois, dig and web pages
	loginCost         = cost{time: time.Minute}
	wrongPasswordCost = cost{noise: 6}
	hydraCost         = cost{20 * time.Minute, 45}
	deleteLogCost     = cost{noise: 15}
	smallCrackCost    = cost{time: time.Minute} // a wordlist the player made
)

func (c cost) plus(d cost) cost { return cost{c.time + d.time, c.noise + d.noise} }

func (c cost) times(n int) cost { return cost{c.time * time.Duration(n), c.noise * float64(n)} }

// note tells the player how loud an action was.
func (c cost) note() string { return fmt.Sprintf("(noise +%.0f)", c.noise) }
