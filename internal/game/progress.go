package game

// Progress is what a player keeps between contracts. It refers to contracts by
// ID, so adding or reordering them doesn't change what a player has done.
type Progress struct {
	Done  map[string]bool
	Money int
}

func NewProgress() *Progress { return &Progress{Done: map[string]bool{}} }

// Complete records a win. A contract pays only the first time.
func (p *Progress) Complete(c Contract) {
	if p.Done[c.ID] {
		return
	}
	p.Done[c.ID] = true
	p.Money += c.Pay
}

// Unlocked reports whether contract i can be played: each needs the one before.
func (p *Progress) Unlocked(contracts []Contract, i int) bool {
	return i == 0 || p.Done[contracts[i-1].ID]
}

func (p *Progress) AllDone(contracts []Contract) bool {
	for _, c := range contracts {
		if !p.Done[c.ID] {
			return false
		}
	}
	return true
}
