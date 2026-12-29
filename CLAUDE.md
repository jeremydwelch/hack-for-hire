# CLAUDE.md

Guidance for Claude Code sessions in this repo.

- [DESIGN.md](DESIGN.md): the principles. Read it before planning or building a
  feature or contract, and run its checklist. If a request conflicts with a
  principle, say so before building.
- [PLAN.md](PLAN.md): what we're building, in what order.
- [IDEAS.md](IDEAS.md): ideas we aren't ready to build. Don't build one until the
  owner moves it to PLAN.md.

## What this is

A single-player terminal game about hacking for hire. Players pick contracts and
complete them with commands that look and behave like the real ones, so they
learn while they play. Go and Bubble Tea.

Layout:

- `cmd/hack-for-hire`: wiring only.
- `internal/game`: the rules. A simulated network, shell, noise and game clock.
- `internal/content`: contracts, man pages and wordlists as YAML.
- `internal/ui`: contract board, terminal, network map and web browser.

## Building within the design

- Never open a real network connection, run a real command or read the player's
  files.
- Use reserved addresses (`192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`,
  private ranges) and `.example` domains.
- If an option of a real tool isn't simulated, say so instead of ignoring it.
- Every command needs a man page, and every contract step needs a hint.
- A step's `when` is one of the events listed in `internal/game/events.go`.
- Every cost lives in `internal/game/costs.go`. When a cost or rule changes, update
  DESIGN.md in the same PR.

## Code conventions

- KISS: short functions that do one thing, composed together. Pick the plainest
  solution that works. Add a package, interface or dependency only when needed.
- `internal/game` does no I/O and never reads the real clock, so tests can play
  whole contracts instantly.
- Contracts are data. A job that uses existing commands should need no Go code.
- Test real logic. Skip tests for cosmetic changes.
- Every contract has a walkthrough beside it (`01-spare-key.yaml`,
  `01-spare-key.md`) that follows the route its hints describe. Tests play the
  commands in its code blocks and must win.

## How we work

- Small PRs, one concern each. Merge only with the owner's permission.
- Docs say what is true now and why. Short sentences, common words.
- The owner is comfortable with Go and new to frontend: explain UI choices more
  than engine ones.
- This repo is public. No secrets or personal details.

## Build and test

```sh
make play      # play, with every contract open
make verify    # everything CI runs: gofmt, go mod tidy, build, vet, tests
```

Run `make verify` before every push. CI runs it on every PR.

After a UI change, also look at it at 80x24, the smallest size we design for.
