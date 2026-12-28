package ui

import (
	"net/url"
	"regexp"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// Pages use a small part of HTML. Line breaks in the source are kept.
var (
	commentTag = regexp.MustCompile(`(?s)[ \t]*<!--.*?-->\n?`)
	linkTag    = regexp.MustCompile(`<a href="([^"]*)">(.*?)</a>`)
	headingTag = regexp.MustCompile(`<h1>(.*?)</h1>`)
	anyTag     = regexp.MustCompile(`</?[a-z][^>]*>`)

	linkStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("75")).Underline(true)
)

func isHTML(source string) bool { return strings.HasPrefix(source, "<") }

// links lists where a page's visible links lead, in order.
func links(source string) []string {
	if !isHTML(source) {
		return nil
	}
	var out []string
	for _, m := range linkTag.FindAllStringSubmatch(commentTag.ReplaceAllString(source, ""), -1) {
		out = append(out, m[1])
	}
	return out
}

// render shows a page as a browser would, without comments or tags.
func render(source string, chosen int) string {
	if !isHTML(source) {
		return source
	}
	page := commentTag.ReplaceAllString(source, "")
	page = headingTag.ReplaceAllStringFunc(page, func(s string) string {
		return title.Render(headingTag.FindStringSubmatch(s)[1])
	})
	n := -1
	page = linkTag.ReplaceAllStringFunc(page, func(s string) string {
		n++
		label := linkTag.FindStringSubmatch(s)[2]
		if n == chosen {
			return selected.Render(label)
		}
		return linkStyle.Render(label)
	})
	return anyTag.ReplaceAllString(page, "")
}

// follow works out the full address of a link found on a page.
func follow(from, href string) string {
	base, err := url.Parse(from)
	if err != nil {
		return href
	}
	next, err := base.Parse(href)
	if err != nil {
		return href
	}
	return next.String()
}
