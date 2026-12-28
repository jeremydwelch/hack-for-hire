package game

import (
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"
)

// An event is a verb and its details, such as "read crumbbox /home/baker/recipes.txt".
// Commands record events with did, and a contract step waits for one in its when.
const (
	verbWhois = "whois" // whois <domain>: read its public record
	verbDig   = "dig"   // dig <domain>: looked up its address
	verbNmap  = "nmap"  // nmap <host>: scanned it
	verbWeb   = "web"   // web <host> <page>: opened a page, in the browser or with curl
	verbHydra = "hydra" // hydra <host>: guessed a password for it
	verbJohn  = "john"  // john <user>: cracked that user's hash
	verbSSH   = "ssh"   // ssh <host>: logged in
	verbRead  = "read"  // read <host> <file>: printed or searched a file there
	verbScp   = "scp"   // scp <host> <file>: copied a file from there
	verbClean = "clean" // clean <host>: no trace left in its login log
)

// eventChecks says what must exist in a contract for each event to be possible.
// Each check covers one word after the verb.
var eventChecks = map[string][]func(c Contract, words []string) error{
	verbWhois: {whoisExists},
	verbDig:   {domainExists},
	verbNmap:  {hostExists},
	verbWeb:   {hostExists, pageExists},
	verbHydra: {hostExists},
	verbJohn:  {hashExists},
	verbSSH:   {hostExists},
	verbRead:  {hostExists, fileCanExist},
	verbScp:   {hostExists, fileCanExist},
	verbClean: {hostExists},
}

// did records an event for the guide.
func (g *Game) did(verb string, details ...string) {
	g.events[strings.Join(append([]string{verb}, details...), " ")] = true
}

// checkEvent reports why an event could never happen in a contract.
func checkEvent(c Contract, when string) error {
	words := strings.Split(when, " ")
	checks, ok := eventChecks[words[0]]
	if !ok {
		return fmt.Errorf("unknown event %q, want one of %q", words[0], slices.Sorted(maps.Keys(eventChecks)))
	}
	if len(words)-1 != len(checks) {
		return fmt.Errorf("event %q needs %d word(s) after %s", when, len(checks), words[0])
	}
	for _, check := range checks {
		if err := check(c, words[1:]); err != nil {
			return fmt.Errorf("event %q: %w", when, err)
		}
	}
	return nil
}

func (c Contract) host(name string) (HostSpec, bool) {
	i := slices.IndexFunc(c.Hosts, func(h HostSpec) bool { return h.Name == name })
	if i < 0 {
		return HostSpec{}, false
	}
	return c.Hosts[i], true
}

func hostExists(c Contract, words []string) error {
	if _, ok := c.host(words[0]); !ok {
		return fmt.Errorf("unknown host %q", words[0])
	}
	return nil
}

func whoisExists(c Contract, words []string) error {
	if _, ok := c.Whois[words[0]]; !ok {
		return fmt.Errorf("no whois record for %q", words[0])
	}
	return nil
}

func domainExists(c Contract, words []string) error {
	if !slices.ContainsFunc(c.Hosts, func(h HostSpec) bool { return h.Domain == words[0] }) {
		return fmt.Errorf("no host has the domain %q", words[0])
	}
	return nil
}

func pageExists(c Contract, words []string) error {
	h, _ := c.host(words[0])
	if _, ok := h.Web[words[1]]; !ok {
		return fmt.Errorf("no page %q on %s", words[1], h.Name)
	}
	return nil
}

func hashExists(c Contract, words []string) error {
	for _, h := range c.Hosts {
		for _, body := range h.Files {
			for _, found := range c.hashesIn(body) {
				if found.user == words[0] {
					return nil
				}
			}
		}
	}
	return fmt.Errorf("no file holds a hash for %q", words[0])
}

// fileCanExist accepts a file that is on the host from the start, or one the
// player could copy there: a file with the same name on another host.
func fileCanExist(c Contract, words []string) error {
	host, file := words[0], words[1]
	if file == AuthLog { // the first login creates it
		return nil
	}
	for _, h := range c.Hosts {
		for f := range h.Files {
			if h.Name == host && f == file {
				return nil
			}
			if h.Name != host && path.Base(f) == path.Base(file) {
				return nil
			}
		}
	}
	return fmt.Errorf("no file %q on %s, or by that name elsewhere", file, host)
}
