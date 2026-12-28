package ui

// history is the list of typed lines and a position in it.
type history struct {
	lines []string
	pos   int
}

func (h *history) add(line string) {
	h.lines = append(h.lines, line)
	h.pos = len(h.lines)
}

func (h *history) prev() string {
	h.pos = max(0, h.pos-1)
	return h.at()
}

func (h *history) next() string {
	h.pos = min(len(h.lines), h.pos+1)
	return h.at()
}

func (h *history) at() string {
	if h.pos >= len(h.lines) {
		return ""
	}
	return h.lines[h.pos]
}
