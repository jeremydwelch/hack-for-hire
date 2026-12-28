# Ideas

Ideas we aren't ready to build. Nothing here is a commitment. When one passes the
checklist in [DESIGN.md](DESIGN.md#before-building-a-feature), move it to
[PLAN.md](PLAN.md) and delete it here.

## Mechanics

- **Admins who act.** Once suspicious, they read logs: evidence left behind raises
  noise, and they change passwords and close holes.
- **Web logins and forms.** Break into sites through the browser, not only over
  ssh.
- **Crashing machines.** A very loud way to destroy evidence or cause a
  distraction.
- **Background jobs.** Crack hashes while working elsewhere.
- **Privilege levels.** Some files and logs need root.
- **Traps.** Tempting machines that raise the alarm.
- **Cloud targets.** Containers and leaked service tokens.

## Tool unlocks

Start with basic tools and buy better ones with contract pay. Each upgrade
replaces work the player has already done by hand, so its value is obvious.

| Job | Starting tool | Upgrade |
|---|---|---|
| Find open ports | `nc -zv`, one port at a time | `nmap` |
| Find hidden pages | Browser or `curl`, one page at a time | `gobuster` |
| Crack hashes | `john` | `hashcat` with a graphics card |
| Guess passwords | Typing them into `ssh` | `hydra` |

Spare Key would have to teach `nc` before `nmap`.

## Identity

Today evidence only matters until the contract ends. These give it a longer life,
in order, using the logs the game already has.

1. **Hidden origin.** Choose what address the target sees.

   | Connect through | Hides | Costs |
   |---|---|---|
   | Nothing | Nothing | Free |
   | VPN | Your address, from the target | A fee, and the provider may hand over its records |
   | Onion routing | Your address: no single relay knows both ends | Slow, and some sites block it |
   | A machine you broke into | You look like its owner | Break in first, clean up there too |

2. **Exposure.** Evidence adds to a lasting score for the address it points to.
   High exposure means wary targets, fewer clients and, in the end, paying for a
   new identity.
3. **Planted evidence.** Fictional rival crews each have a style: tools, working
   hours, addresses, phrases. Copy enough of it into the logs and they get the
   blame. A sloppy fake is noticed, and the rival comes looking for you.

## Bigger things

- **Story.** Link contracts through recurring clients. Maybe turn down or betray
  one.
- **Defend the network.** A follow-on game on the same engine: read logs and close
  holes against a simulated attacker.
- **PvP.** One attacks, one defends. Only once both sides are fun alone.
- **Atmosphere.** Sound and simple visual effects.
