# Blast Radius (working title)

A terminal game about hacking for hire. Commands look and behave like the real
ones, so you learn while you play. Everything is simulated: the game never
touches a real network or your real files.

    go run ./cmd/blast-radius         # contracts unlock in order
    go run ./cmd/blast-radius -all    # everything open, for demos

Progress is not saved between runs yet.

In a contract: `hint` shows how to do the next step, `man <command>` explains a
command, Tab completes, Ctrl+T picks a target from the map,
Ctrl+B opens the in-game web browser, Ctrl+Q quits.

- `internal/game`: the simulated network and shell. No I/O and no real clock.
- `internal/content`: contracts, man pages and wordlists as YAML.
- `internal/ui`: the Bubble Tea interface.

Scan costs are in `internal/game/network.go`, alert levels in `alert.go`.

See [DESIGN.md](DESIGN.md) for the principles and [PLAN.md](PLAN.md) for what is next.
