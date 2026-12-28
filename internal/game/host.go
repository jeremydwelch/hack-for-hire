package game

import (
	"errors"
	"maps"
	"path"
	"slices"
	"strings"
)

// AuthLog is where a host records logins.
const AuthLog = "/var/log/auth.log"

// Host is the live state of a machine during a contract.
type Host struct {
	HostSpec
	Seen    bool // shown on the map
	Scanned bool // its ports are known
	Access  bool // the player has logged in
	marks   []string
}

func newHost(s HostSpec) *Host {
	s.Files = maps.Clone(s.Files)
	if s.Files == nil {
		s.Files = map[string]string{}
	}
	return &Host{HostSpec: s}
}

func (h *Host) is(name string) bool {
	return name != "" && (name == h.Name || name == h.IP || name == h.Domain)
}

func (h *Host) runs(service string) bool {
	return slices.ContainsFunc(h.Ports, func(p Port) bool { return p.Service == service })
}

// record writes a line the player caused, and remembers it as evidence.
func (h *Host) record(line string) {
	if s := h.Files[AuthLog]; s != "" && !strings.HasSuffix(s, "\n") {
		h.Files[AuthLog] += "\n"
	}
	h.Files[AuthLog] += line + "\n"
	h.marks = append(h.marks, line)
}

// clean reports whether the player logged in and none of the evidence remains.
func (h *Host) clean() bool {
	log := h.Files[AuthLog]
	return h.Access && !slices.ContainsFunc(h.marks, func(m string) bool { return strings.Contains(log, m) })
}

var (
	errMissing = errors.New("No such file or directory")
	errIsDir   = errors.New("Is a directory")
	errNotDir  = errors.New("Not a directory")
	errDenied  = errors.New("Permission denied")
)

func (h *Host) read(user, p string) (string, error) {
	if h.isDir(p) {
		return "", errIsDir
	}
	body, ok := h.Files[p]
	if !ok {
		return "", errMissing
	}
	if user != "root" && slices.Contains(h.RootOnly, p) {
		return "", errDenied
	}
	return body, nil
}

func (h *Host) isDir(p string) bool {
	if p == "/" {
		return true
	}
	if _, ok := h.Users[path.Base(p)]; ok && p == homeDir(path.Base(p)) {
		return true
	}
	for f := range h.Files {
		if strings.HasPrefix(f, p+"/") {
			return true
		}
	}
	return false
}

// list returns the names in a directory; subdirectories end in a slash.
func (h *Host) list(dir string) []string {
	prefix := strings.TrimSuffix(dir, "/") + "/"
	names := map[string]bool{}
	for f := range h.Files {
		rest, ok := strings.CutPrefix(f, prefix)
		if !ok {
			continue
		}
		name, _, nested := strings.Cut(rest, "/")
		if nested {
			name += "/"
		}
		names[name] = true
	}
	return slices.Sorted(maps.Keys(names))
}

func homeDir(user string) string { return "/home/" + user }

// resolve turns a typed path into an absolute one.
func resolve(cwd, home, p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		p = home + p[1:]
	}
	if !strings.HasPrefix(p, "/") {
		p = cwd + "/" + p
	}
	return path.Clean(p)
}
