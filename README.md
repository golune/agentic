# Agentic

A lightweight, unified terminal dashboard for managing multiple AI coding
agents simultaneously, written in Go.

Agentic is **not** another AI coding agent. It is a universal frontend for
existing agents (Claude Code, Codex, Crush, OpenCode, Gemini CLI, Aider,
Goose, Kilo Code, Freebuff, Free-Pi-CLI, Pi, and more). Launch several agents
concurrently, even multiple instances of the same agent, each in its own
working directory, and switch between them instantly from one polished TUI.

The visual language and interaction model are adapted from
[Crush](https://github.com/charmbracelet/crush) (Charm) — its token-based
theming, dialog overlay, list/chat rendering, animations, and input composer
— repurposed to control *other* agents instead of being one itself. Crush is
MIT-licensed; see [Attribution](#attribution).

![Agentic dashboard](docs/screenshot.png) *(screenshot placeholder — add your own)*

## Supported agents

Agentic discovers agents on `PATH` and in common installation directories
(`~/.local/bin`, `~/.cargo/bin`, `~/go/bin`, `/usr/local/bin`, …) and adapts
to each one. Detected capabilities are reported per agent, not assumed.

| Agent | Executable | Chat | PTY | Sockets | Models | Permissions | Projects |
|-------|------------|------|-----|---------|--------|-------------|----------|
| Claude Code | `claude`, `claude-code` | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ |
| Crush | `crush` | ✔ | ✔ | ✔ | ✔ | ✔ | ✔ |
| OpenAI Codex | `codex` | ✔ | ✔ | | | ✔ | ✔ |
| OpenCode | `opencode` | ✔ | ✔ | | | | ✔ |
| Gemini CLI | `gemini` | ✔ | | | ✔ | | ✔ |
| Aider | `aider` | ✔ | ✔ | | ✔ | ✔ | ✔ |
| Goose | `goose` | ✔ | ✔ | | | | ✔ |
| Kilo Code | `kilo` | ✔ | ✔ | | | | ✔ |
| Freebuff | `freebuff` | ✔ | | | | | ✔ |
| Free-Pi-CLI | `free-pi-cli`, `free_pi_cli` | ✔ | | | | | ✔ |
| Pi | `pi` | ✔ | | | | | ✔ |

Additional agents integrate through the modular adapter system
(`internal/adapters`) — implement the `Adapter` interface and register it.

### Support status

- **Fully supported**: Claude Code, Crush, Codex, OpenCode, Gemini CLI,
  Aider, Goose (PTY-backed launch, output capture, restart, resource
  sampling).
- **Experimental / discovery-only**: Freebuff, Free-Pi-CLI, Pi, Kilo Code
  (launched via the default PTY adapter; agent-specific command flags may
  need tuning — test before relying on them).

## Installation

```bash
git clone https://github.com/kilocode/agentic.git
cd agentic
make build          # produces the `agentic` binary
./agentic           # opens the dashboard
```

Requires Go 1.27+. Builds are statically-linkable where practical:

```bash
CGO_ENABLED=0 go build -o agentic ./cmd/agentic
```

Agentic targets Linux and musl (Chimera Linux friendly) and avoids external
runtimes.

## Slash commands

Typing `/` opens an interactive, searchable command menu with autocomplete
and descriptions. Ordinary text typed into the composer is sent directly to
the selected agent.

| Command | Function |
|---------|----------|
| `/agents` | Display discovered agents and capabilities |
| `/new <agent> [cwd]` | Launch a new agent session |
| `/switch [session]` | Switch between active sessions |
| `/sessions` | Display all sessions |
| `/model <model>` | Select the current agent's model |
| `/cwd <path>` | Select a working directory for the current session |
| `/rename <name>` | Rename the current session |
| `/stop [session]` | Stop an agent session |
| `/restart [session]` | Restart an agent session |
| `/detach` | Detach from the current session (keeps running) |
| `/resume <session>` | Resume an existing session |
| `/status` | Display agent activity across sessions |
| `/resources` | Display CPU and memory consumption per agent |
| `/broadcast <prompt>` | Send a prompt to selected agents |
| `/refresh` | Rediscover installed agents |
| `/theme <dark\|light\|charm>` | Change the interface theme |
| `/settings` | Open settings |
| `/clear` | Clear the current display |
| `/help` | Display available commands |
| `/quit` | Close the dashboard without stopping agents |

Commands that take an argument open an interactive selection menu when the
argument is omitted. Native slash commands of the selected agent can be
forwarded without conflicting with Agentic's own commands.

## Keybindings

| Key | Action |
|-----|--------|
| `/` | Open slash command menu |
| `↑/↓` or `k/j` | Navigate sidebar or command menu |
| `Enter` | Select session / run command / send prompt |
| `Tab` | Toggle focus between sidebar and composer |
| `Esc` | Close slash menu |
| `q` / `Ctrl-C` | Quit dashboard (agents keep running) |
| `d` (sidebar) | Delete selected session |

## Architecture

```
cmd/agentic/        application entry point (Bubble Tea program)
internal/
  adapters/         modular agent adapter interface + registry
  discovery/        agent discovery on PATH and common dirs
  session/          session model, state, bounded output buffer, pub/sub
  supervisor/       PTY-backed process supervision, Unix domain sockets
  tui/              Bubble Tea UI: sidebar, main view, composer, slash menu
  config/           configuration service (JSON)
  style/            token-based design system (Crush-inspired)
```

- **Background sessions**: agents run as independent PTY-backed processes.
  Each session gets a Unix domain socket under the state directory so the
  TUI can detach and later reconnect without stopping the agent.
- **Output buffers**: bounded per session (default 10,000 lines) to keep
  memory low.
- **Event-driven**: session state changes are published over pub/sub and
  delivered to the TUI on its own goroutine — no polling of agent output.
- **Resource sampling**: CPU/memory is read from `/proc/<pid>` on a tick
  (2s), not by querying the agent.

## Performance

- Language: Go, `CGO_ENABLED=0` friendly.
- Binary size: ~8 MB (strippable).
- Dependencies: bubbletea, lipgloss, bubbles, x/ansi, x/term, pty, uniseg,
  fuzzy — no heavy external runtimes.
- Output buffers are bounded; animations are driven by a single tick chain
  to avoid input latency.
- Memory per idle session is small (session state + bounded output ring).

Resource measurements are environment-dependent (they depend on the agents
you run). Use `/resources` to observe per-session CPU/memory sampled from
`/proc`.

## Configuration

Agentic stores config in `agentic.json` (or `--config`) and runtime state
(including sockets) under `~/.local/state/agentic`. The config file is
created on first run.

## Attribution

Agentic's design system (token theming, dialog overlay, list/chat
rendering, animations, input composer, command palette) is adapted from
[Crush](https://github.com/charmbracelet/crush) by Charm
(https://charm.land), copyright Kujtim Hoxha, licensed under the MIT
License. The Crush copyright notice is reproduced in `LICENSE`.

Agentic itself is MIT-licensed. See `LICENSE`.

## License

MIT License. See `LICENSE`.
