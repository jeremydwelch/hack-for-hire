# Hack for Hire

A terminal game about hacking for hire. Commands look and behave like the real
ones, so you learn while you play. Everything is simulated: the game never
touches a real network or your real files.

    go run ./cmd/hack-for-hire         # contracts unlock in order
    go run ./cmd/hack-for-hire -all    # everything open, for demos

Progress is not saved between runs yet.

In a contract: `hint` shows how to do the next step, `man <command>` explains a
command, Tab completes, Ctrl+T picks a target from the map,
Ctrl+B opens the in-game web browser, Ctrl+Q quits.

- `internal/game`: the simulated network and shell. No I/O and no real clock.
- `internal/content`: contracts, man pages and wordlists as YAML.
  Each contract has a walkthrough beside it, e.g. `contracts/01-spare-key.md`
  (spoilers).
- `internal/ui`: the Bubble Tea interface.

What each action costs, and the alert levels, are in `internal/game/costs.go`.

See [DESIGN.md](DESIGN.md) for the principles and [PLAN.md](PLAN.md) for what is next.
