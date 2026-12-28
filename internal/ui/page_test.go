package ui

import (
	"slices"
	"strings"
	"testing"
)

const testPage = `<h1>Shop</h1>
<!-- old: <a href="/secret">x</a> -->
<p>See <a href="/a">apples</a> or <a href="b">pears</a>.</p>
`

func TestRenderHidesCommentsAndTags(t *testing.T) {
	got := render(testPage, 0)
	if strings.Contains(got, "secret") || strings.Contains(got, "<") {
		t.Fatalf("render leaked source: %q", got)
	}
	for _, want := range []string{"Shop", "apples", "pears"} {
		if !strings.Contains(got, want) {
			t.Errorf("render lost %q: %q", want, got)
		}
	}
}

func TestPlainFilesAreShownAsTheyAre(t *testing.T) {
	const file = "a <b> c\n"
	if got := render(file, 0); got != file {
		t.Fatalf("got %q", got)
	}
}

func TestLinksSkipComments(t *testing.T) {
	if got := links(testPage); !slices.Equal(got, []string{"/a", "b"}) {
		t.Fatalf("got %q", got)
	}
}

func TestFollow(t *testing.T) {
	cases := map[string]string{
		"/x":            "http://site/x",
		"y":             "http://site/dir/y",
		"http://other/": "http://other/",
	}
	for href, want := range cases {
		if got := follow("http://site/dir/page", href); got != want {
			t.Errorf("follow(%q) = %q, want %q", href, got, want)
		}
	}
}
