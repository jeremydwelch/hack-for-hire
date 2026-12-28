package ui

import "testing"

func TestHistoryWalksBackAndForward(t *testing.T) {
	var h history
	h.add("scan")
	h.add("probe")
	got := []string{h.prev(), h.prev(), h.prev(), h.next(), h.next()}
	want := []string{"probe", "scan", "scan", "probe", ""}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("step %d = %q, want %q", i, got[i], want[i])
		}
	}
}
