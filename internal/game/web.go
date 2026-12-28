package game

import (
	"errors"
	"net/url"
	"strings"
	"time"
)

var (
	errNoSite   = errors.New("could not connect to that address")
	errNotFound = errors.New("404 Not Found")
	errOver     = errors.New("this contract is over")
)

// fetch gets a page as seen from a machine, and returns its path and source.
// Reading pages looks like ordinary traffic, so it makes no noise.
func (g *Game) fetch(from *Host, address string) (page, body string, err error) {
	g.spend(time.Minute, 0)
	u, err := url.Parse(WithScheme(address))
	if err != nil || u.Scheme != "http" {
		return "", "", errNoSite
	}
	h := g.find(u.Hostname())
	if h == nil || !h.reachableFrom(from) || !h.runs("http") {
		return "", "", errNoSite
	}
	h.Seen = true
	page = u.Path
	if page == "" {
		page = "/"
	}
	body, ok := h.Web[page]
	if !ok {
		return "", "", errNotFound
	}
	g.did("web", h.Name, page)
	return page, body, nil
}

// Browse loads a page in the player's browser, which runs on their own machine
// wherever the shell is. It also returns anything the shell should report.
func (g *Game) Browse(address string) (body string, news []Line, err error) {
	if g.Status != Playing {
		return "", nil, errOver
	}
	news = g.watch(func() []Line {
		_, body, err = g.fetch(g.home, address)
		return nil
	})
	return body, news, err
}

// WithScheme adds http:// to a bare address, as browsers do.
func WithScheme(address string) string {
	if strings.Contains(address, "://") {
		return address
	}
	return "http://" + address
}
