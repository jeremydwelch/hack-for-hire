# CLAUDE.md

Guidance for Claude Code sessions in this repo. [PLAN.md](PLAN.md) has the
design and what's next. [IDEAS.md](IDEAS.md) holds ideas we aren't ready to
build: don't build one until the owner moves it to PLAN.md.

## What this is

A single-player terminal game about hacking for hire. Players pick contracts and
complete them with commands that look and behave like the real ones, so they
learn while they play. Go and Bubble Tea.

Layout:

- `cmd/blast-radius`: wiring only.
- `internal/game`: the rules. A simulated network, shell, noise and game clock.
- `internal/content`: contracts, man pages and wordlists as YAML.
- `internal/ui`: contract board, terminal, network map and web browser.

## Rules of the game's design

- **Everything is simulated.** Never open a real network connection, run a real
  command or read the player's files. Hosts, companies, people and exploits are
  invented. Use reserved addresses (`192.0.2.0/24`, `198.51.100.0/24`,
  `203.0.113.0/24`, private ranges) and `.example` domains.
- **Stay faithful to the real tools.** Same names, options and output shape. If an
  option isn't simulated, say so instead of ignoring it. Man pages admit where
  the game simplifies.
- **No real-time pressure.** Commands spend game time. The player can always stop
  and think. Tension comes from noise and deadlines.
- **Quiet is slow, fast is loud.** New actions need a cost in time, noise or both.
- **Teach in small steps.** A contract adds a few new ideas and reuses old ones.
  Every step has a hint, and every command has a man page.

## Code conventions

- KISS: short functions that do one thing, composed together. Pick the plainest
  solution that works. Add a package, interface or dependency only when needed.
- `internal/game` does no I/O and never reads the real clock, so tests can play
  whole contracts instantly.
- Contracts are data. A job that uses existing commands should need no Go code.
- Test real logic. Skip tests for cosmetic changes.
- Every contract has a test that wins it by the route its hints describe.

## How we work

- Small PRs, one concern each. Merge only with the owner's permission.
- Docs say what is true now and why. Short sentences, common words.
- The owner is comfortable with Go and new to frontend: explain UI choices more
  than engine ones.
- This repo is public. No secrets or personal details.

## Build and test

```sh
go run ./cmd/blast-radius -all   # play, with every contract open
go vet ./... && go test ./...    # before every push
```

After a UI change, also look at it at 80x24, the smallest size we design for.
