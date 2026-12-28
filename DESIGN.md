# Design

The principles behind the game. Use them to decide what goes into the MVP, how a
feature should work and what to leave out. If a feature and a principle disagree,
change the feature, or change this file first and say why.

[PLAN.md](PLAN.md) says what we're building and when. [IDEAS.md](IDEAS.md) holds
what we aren't ready for.

## The game in one paragraph

You are a hacker for hire. You pick contracts from a board and complete them from a
plain terminal, with commands that look and behave like the real ones. It starts
with one easy machine and builds up, step by step, to advanced hacking and
scripting. Someone who finishes it should recognise a real terminal.

## Principles

1. **Fun first, and it teaches.** If something is realistic but dull, simplify it. If
   it's fun but teaches something false, fix it.
2. **Real commands.** Names, options and output follow the real tools. Where we
   simplify, the game says so.
3. **Quiet is slow, fast is loud.** This is the central choice. Every action costs
   time, noise or both, and a good contract makes the player pick.
4. **Never rush the player's hands.** Only the game clock moves. Tension comes from
   what the player decides, not from how fast they type.
5. **Clues beat brute force.** Force can work, but it costs more. Reading carefully is
   always rewarded, and the player can see afterwards how they could have known.
6. **Small steps.** Each contract adds a few new ideas and reuses earlier ones. Players
   do a job by hand before they get a tool or script that does it for them.
7. **Help is always there and never forced.** Nobody should have to leave the game to
   look something up, or be made to read what they already know.
8. **Actions leave traces.** What the player does shows up in the world, mostly in
   logs, and the world can respond to it.
9. **Contracts first.** Each job stands on its own. A story may link them later, but a
   contract is never just a vehicle for story.
10. **Plain terminal, simple art.** Text, a few colours, small panels. Add interface
    only when it makes a choice clearer or is how the real job is done, as with the
    web browser.
11. **All simulated.** Invented companies, people and exploits. The game never touches
    a real network, runs a real command or reads the player's files.

## The loop

1. **Accept** a contract: client, pay, deadline, skills it teaches.
2. **Recon**: public records first, then the target itself.
3. **Get in**: leaked passwords, guessing or cracked hashes.
4. **Look around**, move to other machines, take what the client wants.
5. **Clean up**, return to your own machine, get paid.

A mechanic belongs in the game if it makes one of these steps more interesting.

## Noise and time

These are the two things a player spends. Noise runs from 0 to 100 and fades by 2 per
hour of game time. Waiting lowers it but uses up the deadline.

| Noise | Admins | Effect |
|---|---|---|
| 0-29 | Quiet | None |
| 30-59 | Suspicious | A warning |
| 60-99 | Hunting | Password guessing over the network is blocked |
| 100 | You are caught | The contract fails |

| Action | Game time | Noise |
|---|---|---|
| Web pages and public records | 1 min | 0 |
| Careful scan (`nmap -T2`) | 45 min | 3 |
| Normal scan (`nmap`) | 10 min | 12 |
| Fast scan (`nmap -T4`) | 2 min | 25 |
| Also ask for versions (`-sV`) | 5 min | 5 |
| Log in | 1 min | 0 |
| Each wrong password | 0 min | 6 |
| Guess passwords live (`hydra`) | 20 min | 45 |
| Delete a whole login log (`rm`) | 0 min | 15 |
| Crack hashes offline (`john`, large list) | 9 h | 0 |

Scanning a whole network costs 2 times as much as one machine. Removing only your own
lines from a log is free.

The numbers live in `internal/game/costs.go` and are for tuning. The order is not: a
careful way must stay quieter and slower than a quick one.

## Learning path

| Level | Player learns | Contract |
|---|---|---|
| 1. Find and enter | Ports, the web browser, default passwords | Spare Key |
| 2. Recon and stealth | Public records, leaked backups, logs | Paper Trail |
| 3. Combine and move | Page source, pipes, cracking hashes, inside networks | Slow Burn |
| 4. First scripts | Loops and variables in shell files | Planned |
| 5. Privilege and cloud | Becoming root, service tokens | Idea |

Help comes in three layers. The side panel names the next step, `hint` explains it, and
`man` explains any command.

## Before building a feature

It should pass all of these. If it doesn't yet, it stays in IDEAS.md.

1. Which step of the loop does it improve?
2. What choice does it give the player, and what does each option cost?
3. What real skill or idea does it teach?
4. Can a player learn it from inside the game?
5. Which contract will use it? Build the two together.
6. What is the smallest version that shows whether it's fun?

## Before adding a contract

1. It adds no more than a few new ideas, and needs some earlier ones.
2. It has a client with a reason, and a goal that fits in one sentence.
3. There is a careful way and a loud way to win.
4. Every step has a hint, and a test wins it by following them.
5. Someone who hasn't seen it has played it.

Slow Burn doesn't pass the third check well yet: it can be won with no noise and no
hard choice. PLAN.md covers fixing that.
