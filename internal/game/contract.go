// Package game simulates a small network and the shell used to break into it.
// It does no I/O and never reads a real clock: commands cost game time.
package game

import (
	"fmt"
	"time"
)

// Base is what the player's own machine has in every contract.
type Base struct {
	IP        string                   `yaml:"ip"`
	Home      map[string]string        `yaml:"home"`
	Wordlists map[string]time.Duration `yaml:"wordlists"` // how long john takes with each
	Man       map[string]string        `yaml:"man"`
}

// Contract is one job, as written in a contract file. It is never modified.
type Contract struct {
	ID       string            `yaml:"-"` // from the file name; saved progress refers to it
	Title    string            `yaml:"title"`
	Client   string            `yaml:"client"`
	Level    string            `yaml:"level"`
	Teaches  string            `yaml:"teaches"`
	Pay      int               `yaml:"pay"`
	Deadline time.Duration     `yaml:"deadline"`
	Brief    string            `yaml:"brief"`
	Success  string            `yaml:"success"`
	Targets  []string          `yaml:"targets"` // hosts on the map from the start
	Whois    map[string]string `yaml:"whois"`
	Hashes   map[string]string `yaml:"hashes"` // hash to password, for john
	Hosts    []HostSpec        `yaml:"hosts"`
	Goals    []Goal            `yaml:"goals"`
	Steps    []Step            `yaml:"steps"`
}

type HostSpec struct {
	Name     string            `yaml:"name"`
	IP       string            `yaml:"ip"`
	InsideIP string            `yaml:"inside_ip"` // its address on the network behind it
	Domain   string            `yaml:"domain"`
	Behind   string            `yaml:"behind"` // only reachable from this host
	Ports    []Port            `yaml:"ports"`
	Users    map[string]string `yaml:"users"` // name to password
	Web      map[string]string `yaml:"web"`
	Files    map[string]string `yaml:"files"`
	RootOnly []string          `yaml:"root_only"`
}

type Port struct {
	Number  int    `yaml:"number"`
	Service string `yaml:"service"`
	Version string `yaml:"version"`
}

type GoalType string

const (
	GoalSteal GoalType = "steal" // a copy of File from Host is on the player's machine
	GoalClean GoalType = "clean" // the player logged in to Host and left no trace in its log
)

type Goal struct {
	Text string   `yaml:"text"`
	Type GoalType `yaml:"type"`
	Host string   `yaml:"host"`
	File string   `yaml:"file"`
}

// Step guides the player. It is done once the event When has happened; events.go
// lists the events.
type Step struct {
	Text string `yaml:"text"`
	Hint string `yaml:"hint"`
	When string `yaml:"when"`
}

// Validate catches mistakes in a contract file that would make it unplayable.
func (c Contract) Validate() error {
	if c.Deadline <= 0 {
		return fmt.Errorf("no deadline")
	}
	if len(c.Goals) == 0 {
		return fmt.Errorf("no goals")
	}
	hosts := map[string]HostSpec{}
	for _, h := range c.Hosts {
		hosts[h.Name] = h
	}
	for _, h := range c.Hosts {
		if _, ok := hosts[h.Behind]; h.Behind != "" && !ok {
			return fmt.Errorf("%s is behind unknown host %q", h.Name, h.Behind)
		}
	}
	for _, t := range c.Targets {
		if _, ok := hosts[t]; !ok {
			return fmt.Errorf("unknown target %q", t)
		}
	}
	for _, g := range c.Goals {
		if err := checkGoal(g, hosts); err != nil {
			return fmt.Errorf("goal %q: %w", g.Text, err)
		}
	}
	for _, s := range c.Steps {
		if err := checkEvent(c, s.When); err != nil {
			return fmt.Errorf("step %q: %w", s.Text, err)
		}
	}
	return nil
}

func checkGoal(g Goal, hosts map[string]HostSpec) error {
	h, ok := hosts[g.Host]
	if !ok {
		return fmt.Errorf("unknown host %q", g.Host)
	}
	switch g.Type {
	case GoalClean:
		return nil
	case GoalSteal:
		if _, ok := h.Files[g.File]; !ok {
			return fmt.Errorf("no file %q on %s", g.File, g.Host)
		}
		return nil
	}
	return fmt.Errorf("unknown type %q", g.Type)
}
