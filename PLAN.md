# Hack for Hire: plan

The goal, the design, the phases and what's still open. The code still uses an
earlier working title, Blast Radius. Ideas we haven't committed to are in
[IDEAS.md](IDEAS.md).

## Goal

A terminal game where you are a hacker for hire:

1. Pick **contracts** from a board and complete them.
2. Use **commands that behave like the real ones**, so someone who finishes the
   game recognises a real terminal.
3. Start easy and build up in **guided steps** to advanced hacking and scripting.

Plain terminal, simple art, a small UI for picking targets. Contracts come first;
a story linking them can come later.

Out of scope: real networking, real exploits, real companies.

## The loop

1. **Accept** a contract: client, pay, deadline, skills it teaches.
2. **Recon**: public records first, then the target itself.
3. **Get in**: leaked passwords, guessing or cracked hashes.
4. **Look around**, move to other machines, take what the client wants.
5. **Clean up**, return to your own machine, get paid.

### Noise

Anything the target could notice adds noise, from 0 to 100. It fades by 2 per
hour of game time.

| Noise | Admins | Effect |
|---|---|---|
| 0-29 | Quiet | None |
| 30-59 | Suspicious | A warning |
| 60-99 | Hunting | Password guessing over the network is blocked |
| 100 | You are caught | The contract fails |

### Time

There is no real-time clock. Each command spends game time, and waiting lowers
noise but uses up the deadline.

| Action | Game time | Noise |
|---|---|---|
| Web pages and public records | 1 min | 0 |
| Careful scan (`nmap -T2`) | 45 min | 3 |
| Normal scan (`nmap`) | 10 min | 12 |
| Fast scan (`nmap -T4`) | 2 min | 25 |
| Guess passwords live (`hydra`) | 20 min | 45 |
| Crack hashes offline (`john`, large list) | 9 h | 0 |

### Help

The side panel names the next step, `hint` explains it, and `man` explains any
command. Nobody should have to leave the game to look something up.

## Architecture

```
contracts, man pages (YAML) ──► game engine ◄── typed line, page address ── terminal UI
                                (no I/O, no real clock) ── output, state ──►
```

- **The engine never depends on the screen.** `Exec(line)` runs a command and
  `Browse(address)` loads a page. Tests use the same calls as the UI.
- **Contracts are data**, including their hosts, web pages, goals and hints.
- **The browser and the terminal share one network.** The browser always runs on
  the player's own machine, so it can't open sites inside a target's network.

## Phases

1. **Demo.** Two teaching contracts and a harder third one.
   *Done when:* people who play it say whether the loop is fun.
   - Built: noise, game time, logs to clean, hidden networks, pipes, web browser,
     network map, contracts that unlock in order.
   - Left: playtest it.
2. **Make noise matter.** The third contract can be won with no noise at all, so
   it tests the puzzle more than the tension. Bring in one mechanic from
   [IDEAS.md](IDEAS.md) to fix that. Suggested: admins who act.
   *Done when:* players have to choose between quiet and fast.
3. **MVP.** Saved progress, a use for money, and contracts up to first scripts.
   *Done when:* a beginner can go from the first scan to a small script using only
   the in-game help.

Each phase starts only if the one before it was fun.

### Contracts

| Contract | Level | Teaches | Status |
|---|---|---|---|
| Spare Key | Beginner | `nmap`, web browser, `ssh`, `scp` | Playable |
| Paper Trail | Easy | `whois`, `dig`, `robots.txt`, `grep`, clearing logs | Playable |
| Slow Burn | Hard | View source, pipes, password hashes, inside networks | Playable |
| First scripts | - | Loops and variables in shell files | Phase 3 |

## Risks

- **It's a tutorial, not a game.** Following hints isn't fun by itself. Playtest
  before adding content.
- **Too hard for beginners, too shallow for experts.** Hints are optional, and
  contracts should have more than one way in.
- **Realism creep.** Real tools have hundreds of options. Simulate only what a
  contract needs.
- **Content is slow to write.** Keep contracts as data and reuse mechanics.

## Open questions

1. Final name? The repo says Hack for Hire, the code says Blast Radius.
2. Does noise reset between contracts, or does a reputation follow the player?
3. How much should the side panel guide players after the beginner contracts?
4. How will it be released: terminal only, Steam, or playable over SSH?
5. Which license?
