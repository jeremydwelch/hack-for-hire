package game

import "testing"

func TestProgress(t *testing.T) {
	a, b, c := Contract{ID: "a", Pay: 10}, Contract{ID: "b", Pay: 20}, Contract{ID: "c", Pay: 40}
	p := NewProgress()
	if !p.Unlocked([]Contract{a, b}, 0) || p.Unlocked([]Contract{a, b}, 1) {
		t.Fatal("a new player should have only the first contract")
	}
	p.Complete(a)
	p.Complete(a)
	if p.Money != 10 {
		t.Fatalf("money = %d after winning a twice, want 10", p.Money)
	}
	if !p.Unlocked([]Contract{a, b}, 1) || p.AllDone([]Contract{a, b}) {
		t.Fatal("winning a should unlock b and nothing more")
	}
	p.Complete(b)
	if reordered := []Contract{b, c, a}; !p.Unlocked(reordered, 1) || p.Unlocked(reordered, 2) {
		t.Fatal("progress did not follow the contracts when they were reordered")
	}
	if !p.AllDone([]Contract{b, a}) {
		t.Fatal("all contracts are won, but AllDone says no")
	}
}
