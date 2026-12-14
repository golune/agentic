# Agentic

Agentic runs multiple coding CLIs in one full-screen terminal dashboard.
Each session has an independent process, directory, model setting, draft
and output. You can leave the dashboard and reconnect from another terminal
on the same machine.

[Captured terminal frames](docs/frames.md) · [Architecture audit](docs/audit.md)

## Build and run

Use Go 1.27 or newer on Linux with a UTF-8 terminal, PTYs and Unix sockets.
Install your preferred CLIs and sign in with their normal login flows.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o agentic ./cmd/agentic
./agentic
```

For a user-local installation, run `go install ./cmd/agentic` and put
`$(go env GOPATH)/bin` on PATH if you haven't set GOBIN. The reference
checkout is optional. The application has no browser or JavaScript runtime
dependency. Individual agents may have their own requirements.

Choose an agent with ↑/↓ and Enter, or click its name. A prompt typed on the
welcome screen becomes a draft in the new session. Press Enter again when
the agent is ready. For example, launch `/new codex ~/projects/api`, then
`/new kilo ~/projects/web`. Use Tab, ↑/↓ and Enter to return to Codex.

## Agents

Discovery checks absolute PATH directories first, then common system and
user installation directories. It finds executable names without running
them. Only launch binaries you trust. The following IDs use native PTYs.

| Agent | ID | Executable |
|---|---|---|
| OpenAI Codex | codex | codex |
| Kilo Code | kilo | kilo |
| Freebuff | freebuff | freebuff |
| Free-Pi-CLI | free-pi-cli | free-pi-cli or free_pi_cli |
| Crush | crush | crush |
| OpenCode | opencode | opencode |
| Claude Code | claude-code | claude or claude-code |
| Gemini CLI | gemini-cli | gemini |
| Pi | pi | pi |
| Aider | aider | aider |
| Goose | goose | goose |

Choose **structured** in the picker for Agentic-rendered Markdown, highlighted
code, tool output, activity and approval review. These additional IDs depend
on the installed CLI supporting the corresponding protocol.

| ID | Transport |
|---|---|
| codex-rpc | Codex app-server over stdio |
| kilo-acp | Kilo Code acp over stdio |
| opencode-acp | OpenCode acp over stdio |

Native sessions preserve the CLI's own screens, commands and approval UI.
Use **Ctrl+T** to interact directly with a login, permission prompt, menu
or nested editor. Press Ctrl+T again to return. In the dashboard composer,
`//help` sends `/help` to a native agent. Structured modes send text as a
prompt and do not emulate the CLI's command interpreter.

In structured sessions, **Ctrl+P** opens the pending permission request.
Inspect the scope with ↑/↓, then choose y to approve or n to decline.
Codex command and file-change requests are supported. The
[ACP permission handler](https://agentclientprotocol.com/protocol/v1/tool-calls)
uses one-time options and cancels requests without a one-time allow choice.
Unsupported client requests return an error. Use native mode for other
interactions, including authentication. No automatic approval or sandbox
override flags are added.

## Controls

| Key | Action |
|---|---|
| Enter / Alt+Enter | Submit / insert newline |
| / at the start | Search commands, ↑/↓ to select, Tab to complete, Enter to run |
| Esc | Dismiss the menu or dialog |
| Tab | Focus sidebar or open the session picker when collapsed |
| Ctrl+B / Ctrl+N | Toggle sidebar / new session |
| PgUp, PgDown, wheel | Scroll the conversation or normal-screen PTY history |
| Ctrl+C | Clear the draft, or interrupt the selected agent when empty |
| Ctrl+Q | Close the dashboard and keep agents alive |

Direct terminal mode forwards keys and in-pane mouse events to the CLI.
Ctrl+T stays reserved. The sidebar collapses below 76 columns. A terminal
of at least 80 × 24 is recommended, especially for agents with their own UI.

## Commands

Omit arguments to open pickers or input dialogs where applicable. Session
selectors accept the ID shown in `/sessions` or a title. Use IDs when titles
repeat. Paths can contain spaces and may start with `~/`.

| Command | Effect |
|---|---|
| `/new [id [directory]]`, `/agents` | Start a fresh process or browse installed agents |
| `/sessions`, `/switch [session]` | Inspect or select a session |
| `/model [id]`, `/cwd [directory]` | Change launch settings and **restart a running process** |
| `/rename [title]` | Change the sidebar title |
| `/stop [session]` | Terminate the process group, escalating after two seconds |
| `/restart [session]` | Wait for termination and start a new process |
| `/detach` | Return to the welcome screen without stopping anything |
| `/resume [session]` | Attach to a live process or relaunch a stopped one |
| `/status`, `/resources` | Inspect status or sample Linux process CPU and RSS |
| `/broadcast [text]` | Send to all running PTYs and ready structured sessions |
| `/refresh` | Rescan executable directories |
| `/theme [dark, light, charm]`, `/settings` | Change colors or dashboard preferences |
| `/clear` | Clear the current display and buffered history |
| `/help`, `/quit` | Browse commands or close the dashboard |

**Broadcast enters text into each native terminal's current prompt.** Check
for login and permission screens first. Agentic cannot classify a native
prompt reliably. Native model flags are enabled for Codex, Kilo, Free-Pi,
OpenCode, Claude, Gemini, Pi and Aider. Other CLIs use their own selectors.
Model names and provider login requirements depend on the agent.

## Architecture and storage

* Bubble Tea owns terminal setup, signals, alternate-screen cleanup and the
  single UI event loop. Ultraviolet draws clipped regions. Crush's frame
  renderer reuses screen buffers and serializes changed rows. The editor
  grows to four lines. The activity timer stops when the selected agent is quiet.
* A detached copy of the same binary owns processes and communicates via a
  private Unix socket. It inherits the environment of the dashboard that
  started it. It exits after five seconds with no clients or live agents.
  All clients viewing a PTY share its dimensions and input.
* Each PTY has one reader and a Charm CVT terminal emulator. Only the selected
  grid is transferred, with output bursts coalesced at roughly 32 ms.
  Alternate-screen agents own their internal scrollback. Structured messages
  use Glamour and Chroma with cached completed blocks.
* User settings live in `$XDG_CONFIG_HOME/agentic/agentic.json` (normally
  `~/.config/agentic/agentic.json`). The old project-local file is ignored.
  `socket_dir` defaults to `~/.local/state/agentic/run` and must be private
  (0700). It holds the socket and launch metadata for up to 20 recent
  sessions. Configure `output_buffer_max_lines` up to 10,000. PTY scrollback
  is also limited by a 250,000-cell budget at the current width. Structured
  history retains up to 128 messages, roughly 256 KiB, with 64 KiB per message.
* Live conversations, approvals and saved drafts stay in supervisor memory.
  **Restarting or relaunching creates a fresh agent process.** Recent metadata
  does not restore the agent's underlying thread. Agents may keep their own
  histories. A reboot or logout that terminates user processes ends supervision.

## Verification and performance

```sh
go fmt ./...
go vet ./...
AGENTIC_BIN="$PWD/agentic" go test -count=1 ./...
AGENTIC_BIN="$PWD/agentic" go test -race -count=1 ./...
```

Set AGENTIC_BIN after building to include the Linux PTY test of the actual
binary. It checks termios restoration, alternate-screen transitions, live
resize, slash routing, two mock CLIs, output and reconnect without relaunch.
Unit tests cover layouts down to 1 × 1, Unicode, filtering, history limits,
structured messages and permission handling.

Measured on Chimera Linux x86-64 with Go 1.27.3, CGO disabled and a
96 × 24 PTY. The stripped static executable was 14,516,384 bytes.

| Idle state | Dashboard RSS | Supervisor RSS | CPU ticks over 6 s |
|---|---:|---:|---:|
| Welcome | 22.1 MiB | 18.3 MiB | 0 each |
| Two mock PTYs after a short exchange | 24.1 MiB | 19.9 MiB | 0 each |

Samples use Linux /proc process counters, exclude child agents and can count
shared pages in both RSS values. Zero observed ticks is a sampling limit.
Streaming, large grids and retained history cost more. Real startup smoke
tests reached Codex sign-in, Codex app-server readiness and Kilo's native
and ACP interfaces. Authenticated model turns and other CLI versions were
not verified. Mock agents exercised the conversation and approval flows.

## License

MIT. See [LICENSE](LICENSE) for the Agentic and Crush copyright notices.
The frame renderer, list, completion rows, gradients, animation and supporting
synchronization code were adapted from [Charm Crush](https://github.com/charmbracelet/crush/tree/46995314c5553e96f72e73a48e8d2ab1cc8feb34/internal/ui).
The editor, layout, dialogs and Markdown pipeline also follow that reference.
