package game

import (
	"strings"
	"testing"
)

func TestCheckEvent(t *testing.T) {
	c := Contract{
		Whois:  map[string]string{"web.example": "x"},
		Hashes: map[string]string{"HASH": "pw"},
		Hosts: []HostSpec{
			{Name: "web", Domain: "web.example", Web: map[string]string{"/": "x"}, Files: map[string]string{"/shadow": "amy:HASH:1\nbob:!:1\n"}},
			{Name: "db", Files: map[string]string{"/data/trial.csv": "x"}},
		},
	}
	cases := map[string]string{ // event to the expected problem, empty for none
		"whois web.example":       "",
		"dig web.example":         "",
		"nmap web":                "",
		"web web /":               "",
		"hydra web":               "",
		"john amy":                "",
		"ssh db":                  "",
		"read db /data/trial.csv": "",
		"read db " + AuthLog:      "",
		"scp web /home/trial.csv": "",
		"clean db":                "",
		"":                        "unknown event",
		"raed web /shadow":        "unknown event",
		"nmap":                    "needs 1 word",
		"nmap  web":               "needs 1 word",
		"ssh web extra":           "needs 1 word",
		"ssh wbe":                 "unknown host",
		"web web /nope":           "no page",
		"whois nope.example":      "no whois record",
		"dig nope.example":        "no host has the domain",
		"john bob":                "no file holds a hash",
		"read db /dtaa/trial.csv": "no file",
		"scp web /home/trail.csv": "no file",
	}
	for when, want := range cases {
		err := checkEvent(c, when)
		if want == "" && err != nil {
			t.Errorf("%q: unexpected %v", when, err)
		}
		if want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%q: got %v, want %q", when, err, want)
		}
	}
}
