# Enigma

> *"Nothing is as it seems... only that which is hidden is real."*

Memory + Orchestration + Evolution for Claude Code.
The platform that turns one developer into a team.

## Quick Start

```bash
git clone https://github.com/semmy-gh/enigma.git
cd enigma
bash install.sh
enigma init
```

## Commands

```
enigma init              Set up memory, skills, tmux session
enigma spawn <name> <path> [prompt]   Spawn an AI agent
enigma status            See all agents (health, activity, stuck detection)
enigma kill <name>       Kill an agent
enigma nudge <name>      Unstick a stuck agent
enigma memory search <q> Search across Sifr + memory files
enigma skills list       Show 41+ installed skills
enigma gen [path]        Generate CLAUDE.md from project context
```

## What It Does

Enigma wraps three systems into one CLI:

- **Sifr** — persistent memory across sessions (SQLite + FTS5)
- **OG** — multi-agent orchestration via tmux
- **Skills** — 41+ composable capabilities for Claude Code

## The Draft

Five phases, each named after a Dota hero:

| Phase | Hero | What | Duration |
|-------|------|------|----------|
| 1 | Crystal Maiden | Foundation — CLI, installer, skills | 4 weeks |
| 2 | Clockwerk | Observatory — TUI dashboard, token economics | 4 weeks |
| 3 | Tinker | Marketplace — skill registry, publish/install | 6 weeks |
| 4 | Spectre | Nightshift — background agents, personal model | 8 weeks |
| 5 | Invoker | Emergence — emergent combos, platform plays itself | ∞ |

## Requirements

- Claude Code (`claude` or `ccc`)
- tmux
- sqlite3
- bash 4+

## Current Phase

**v0.1.0 — Crystal Maiden** (Foundation)

---

*Guided-By: SeMmy*
