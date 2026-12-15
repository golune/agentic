# Agentic

Agentic runs multiple coding CLIs in one full-screen terminal dashboard.
Each session has an independent process, directory, model setting, draft
and output. You can leave the dashboard and reconnect from another terminal
on the same machine.

[Captured terminal frames](docs/frames.md) · [Architecture audit](docs/audit.md) · [License and credits](#licensing-and-acknowledgments)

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

Read the [manual](man/agentic.1) with `man ./man/agentic.1`. Install it
with `make install-man PREFIX="$HOME/.local"`. When upgrading, finish any
running work and close the old supervisor before using new room commands.
It exits automatically after all agents and dashboards close.

![Agentic dashboard with fixture agents](docs/frames/home.png)

Hatsune Miku, Kagamine Rin and Kagamine Len © Crypton Future Media, Inc.
2007. Character use under the [Piapro Character License](https://piapro.jp/license/pcl).
GUMI © INTERNET Co., Ltd. See [artwork terms and credits](ARTWORK.md).

## Dashboard

Press any key to skip the intro. Use **Tab** or **Shift+Tab** to switch
among **Start a session**, **Resume a session** and **Shared sessions**,
or click a tab.
← and → also work when the composer is empty. Each tab remembers its
selection. Navigate with ↑/↓ or the mouse wheel, then press Enter or
click a row. Use `/detach` to return here while a session runs.

**Resume a session** lists the name, agent, integration mode, working
directory and current state of each session. Selecting a live session
reattaches to its process. Selecting a stopped session starts a fresh
process with the saved launch settings. An unsent welcome-screen draft
stays in the composer when you change tabs. Clear it with Ctrl+C before
resuming, or use it to start a structured session.

![Resume with a live session and a stopped session](docs/frames/resume.png)

### Start a session

Choose an agent and mode with ↑/↓ and
Enter, or click a row. **Ctrl+N** opens the searchable launcher anywhere
outside a dialog. **Ctrl+T** in the setup form cycles available modes.

1. Enter a directory, or leave it empty for the directory where you ran
   Agentic. Relative paths use that same base, including in `/cwd`.
   Use ↑/↓ and Tab to browse recent paths and subdirectories. Tab also
   completes the first matching folder. Spaces are literal. Use `~` or
   `~/` for your home. Paths are checked for read and traversal access
   without shell expansion.
2. Press Enter to accept the directory and choose an optional name and
   model ID where supported. **Ctrl+S** launches with remaining defaults.
3. Press **F3** to switch sessions. A welcome-screen prompt becomes a
   draft when launching a structured session.

For a shortcut, try `/new codex-rpc ~/projects/api` or
`/new kilo ~/projects/web client`. In a native session press **F2** and
enter `new codex-rpc ~/projects/api` to run an Agentic command.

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

Choose **RPC** or **ACP** for Agentic's own conversation, Markdown, syntax
highlighting, expandable tool output, approval review and composer. The
picker offers these modes by installed executable. Compatibility depends
on the CLI version and authentication.

| ID | Transport |
|---|---|
| codex-rpc | Codex app-server over stdio |
| kilo-acp | Kilo Code acp over stdio |
| opencode-acp | OpenCode acp over stdio |

**PTY** gives the CLI the entire pane, including its own input, dialogs,
colors and slash commands. Type `/help` directly to the CLI. The header
shows **◆ PTY** for terminal focus and **Agentic** for dashboard focus.
PTY status reflects the process. Agentic does not infer reasoning or
approvals from terminal text.

Structured sessions use protocol events for reasoning, generation, tool
execution, completion and errors. Model lists and token or context usage
appear when reported by the integration. Context percentage uses the
last reported turn usage for Codex. The composer sends `//help` as literal
prompt text beginning with `/help`. CLI command interpreters live in PTY mode.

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
| F2 | Agentic palette, with optional leading slash and arguments |
| F3 / F4 | Switch session / return to latest output |
| Ctrl+T / Ctrl+B | Focus sidebar or return to pane / toggle sidebar |
| Ctrl+N / Ctrl+Q | Create session / close dashboard while agents continue |
| Enter / Alt+Enter | Submit / insert newline in the composer |
| / in the composer | Search commands, ↑/↓ to select, Tab to complete, Enter to run |
| Tab / Esc | Switch dashboard tabs or toggle the structured sidebar / dismiss a menu |
| F6 / Ctrl+P | Expand or collapse structured tool blocks / review approval |
| Ctrl+C | Clear composer or interrupt when empty. In PTY focus the CLI receives it |

F2, F3, F4, Ctrl+T, Ctrl+B, Ctrl+N and Ctrl+Q are reserved in native focus.
The sidebar collapses below 76 columns. Use F3 there. At least 80 × 24 with
UTF-8 and true color is recommended.

### Scrolling

Wheel events, including terminal-encoded trackpad gestures, and Page Up/Down
scroll structured conversations and primary-screen PTY history. When a CLI
requests mouse reporting, Agentic forwards pane-relative events. Alternate
screens keep their own contents and receive paging keys. Without mouse
reporting, wheel input on the live alternate screen has no effect.

**Alt+wheel** or **Alt+Page Up/Down** accesses primary history even during
mouse capture if the outer terminal passes the modifier through. Once
scrolled back, use ordinary scrolling or **F4** to follow live output.
Typing into a PTY also returns to live output. The dashboard remembers
positions across switches and marks new output below the viewport.
Positions are local to the connected dashboard. Old rows retain their
recorded line breaks, so narrowing a terminal can crop long historical rows.

### Appearance

Use `/theme` to browse themes. In native focus press F2 and enter
`theme kagamine` or another theme command. Changes apply immediately
and carry over to startup after a clean exit.

| Command | Palette and animation |
|---|---|
| `/theme miku` | Hatsune Miku in cyan and pink, with a wink and peace sign. Default |
| `/theme teto` | Crimson and brass, bouncing curls and thumbs-down gesture |
| `/theme kagamine` | Yellow, gold, amber and white. Rin and Len take turns every 5.6 seconds through a spinning portal |
| `/theme gumi` | Green, lime and orange. GUMI winks, sings into a microphone and opens her arms |
| `/theme dark`, `/theme light`, `/theme charm` | Animated waveform |

| Rin | Portal | Len |
|---|---|---|
| ![Rin](docs/frames/rin.png) | ![Golden portal](docs/frames/portal.png) | ![Len](docs/frames/len.png) |

Character art appears on the dashboard at 72 × 17 or larger. Smaller
layouts keep all three tabs and give the available space to the list. Reduced
motion makes tab changes immediate and holds each character theme on
a still frame, with Rin shown for Kagamine.

New configurations use the Hatsune Miku theme and maximal motion at up to 24 fps.
The intro runs alongside discovery and connection. A single animation clock
drives the character, wordmark, notes, particles, focus accents and activity
indicators. Approval review pauses decorative motion. The active terminal
pane belongs to its CLI, whose animations have independent settings.

Use `/animations` for presets and frame rates, or `/animations fps 30`
for a custom ceiling from 1 to 60. `normal` reduces ambient density and
frame rate, `minimal` animates activity only, and `off` or `reduced`
stops the clock and skips startup art in motion. Choosing a preset clears
reduced motion. The corresponding JSON fields are `theme`, `animations`,
`fps` and `reduced_motion`. Preferences are saved on clean exit.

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
| `/broadcast [text]` | Send to running PTYs and ready standalone structured agents |
| `/refresh` | Rescan executable directories |
| `/theme [miku, teto, kagamine, gumi, dark, light, charm]`, `/settings` | Change colors or dashboard preferences |
| `/animations [preset]` | Set motion intensity or choose a frame rate |
| `/clear` | Clear the current display and buffered history |
| `/help`, `/quit` | Browse commands or close the dashboard |

**Broadcast enters text into each native terminal's current prompt.** Check
for login and permission screens first. Agentic cannot classify a native
prompt reliably. Native model flags are enabled for Codex, Kilo, Free-Pi,
OpenCode, Claude, Gemini, Pi and Aider. Other CLIs use their own selectors.
Model names and provider login requirements depend on the agent.

### Shared sessions

Choose **Shared sessions → New shared session** or enter `/room Review`.
Then run `/add` twice. Pick Kilo Code or OpenCode in ACP mode, choose each
working directory, give each agent a one-word nickname and optionally set
a model ID. The same CLI can participate more than once. Each member starts
a fresh process with its own thread. Existing private sessions stay separate.

![A shared conversation with two fixture ACP agents](docs/frames/shared.png)

For example, add `Builder` and `Reviewer`, then send
“Propose a migration plan and check it for compatibility problems.”
Builder answers first. Reviewer receives your question and Builder’s answer.
Use `/relay Builder Address the review comments` to send the latest answer
back to Builder. Click a member in the sidebar to ask just that member.

| Command | Action |
|---|---|
| `/room [name]`, `/rooms [name]` | Create a room, browse shared sessions or open a named room |
| `/add [kilo or opencode]`, `/members` | Launch a dedicated ACP member or inspect names, agents, models, states and directories |
| `/lead [name]` | Move a member to the front of the speaking order |
| `/ask [name [question]]` | Request one answer, visible to the room |
| `/relay [name [question]]` | Include the latest assistant answer with a question to one member |
| `/rounds [1–3]` | Set passes per group message for this dashboard, default 1 |
| `/cancel` | Interrupt the current agent and cancel queued replies |
| `/remove [name]` | Stop and remove one agent while idle |
| `/disband` | Confirm stopping every member and deleting the room |
| `/dashboard` | Return to Start without stopping agents |

**Every pass can incur provider charges and run tools.** Members reply in
order. Six agents and three rounds allow up to 18 calls per group message.
A single recipient answers once. Each turn carries up to 12 KiB of prior
assistant replies from that group message. Agentic excludes reasoning,
tools and permission requests from automatic handoffs. An assistant may
still quote sensitive content in its reply. Choose trusted agents and
workspaces. Members can edit the same files if given the same directory.
Use Ctrl+P to review approvals, including which member requested them.

Rooms live in the supervisor's memory. Reopen a running room with `/rooms`
after reconnecting. A supervisor restart loses rooms and live history.
There can be 16 rooms, each with up to six members. A failed turn stops
the queue. Use `/remove` and `/add` to replace an offline member.
The chat shows each nickname, CLI and configured or reported model ID,
including a provider when the ID contains one. Unknown models show
`default`. Native terminals and Codex app-server sessions run independently.

### Settings and global prompts

Click **⚙ Settings** on the dashboard or below **Dashboard** in the sidebar,
or open `/settings` from the composer or F2. Type to filter, then press
Enter to toggle or edit. Preferences save on clean exit.

![Searchable Agentic settings](docs/frames/settings.png)

* `/prompt` edits the prefix for ACP and Codex app-server prompts, including
  each room handoff and structured broadcasts. Try `/prompt Always include a test plan`.
  Clear it with `/prompt off`. Only the original user message appears in
  the transcript. The prefix is plain text in `global_prompt` in the local
  settings file. Agents receive it and may repeat or log it. Keep secrets out.
  Native keyboard input and PTY broadcasts are unchanged.
* Display options include sidebar visibility, optional Nerd Font gear,
  character artwork, Markdown, expanded tools, and usage counters.
* Motion options control the startup sequence, particles and event effects.
  Typing, navigation and sends trigger short trails. Reasoning, generation,
  tool calls, approvals, speaker changes and completion drive the header and
  sidebar indicators. Reduced motion disables the shared clock.
* Adjust composer height (1–10 lines), structured wheel scrolling (1–12
  lines), discussion rounds, or PTY scrollback (1–10,000 lines, applied
  when the supervisor next starts).

## Architecture and storage

* Bubble Tea owns terminal setup, signals, alternate-screen cleanup and the
  single UI event loop. Ultraviolet draws clipped regions. Crush's frame
  renderer reuses screen buffers and serializes changed rows. The editor
  grows to four lines by default. Idle session chrome runs at most six times per
  second. Motion can be disabled entirely.
* `internal/adapters` declares protocol and launch capabilities. Supervisor
  protocol handlers translate ACP and Codex events into session snapshots.
  The UI selects a presentation by capability. Integrations are compiled in.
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
  sessions. Configure `output_buffer_max_lines` from 1 to 10,000 (default
  10,000) before starting the supervisor. This bounds each PTY history
  ring. The live emulator is capped at 500 × 200 cells. Structured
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
96 × 24 PTY. The stripped static executable was 14,696,608 bytes.

| Six-second sample | Dashboard RSS | Supervisor RSS | CPU ticks, dashboard / supervisor |
|---|---:|---:|---:|
| Welcome, maximal at 24 fps | 25.4 MiB | 17.6 MiB | 114 / 0 |
| Welcome, motion off | 25.8 MiB | 17.6 MiB | 0 / 0 |
| Two idle mock PTYs, motion off | 25.3 MiB | 23.1 MiB | 0 / 0 |

Linux /proc measurements exclude child agents. RSS includes shared pages.
114 ticks at 100 Hz is 19% of one CPU core over six seconds. Zero ticks is
a sampling limit. Streaming and large grids or histories can cost more.

Isolated real CLI checks covered Kilo's mouse-driven command list and
Codex's alternate-screen sign-in UI. Protocol fixtures exercised model
catalogs, usage, streaming and approvals. Authenticated turns, physical
trackpad hardware and all other CLI versions remain unverified.

## Adding character themes

Add a palette and picker label to the [theme catalog](internal/theme/theme.go).
For character art, supply an indexed color table and a function that draws
a 64 × 48 sprite from elapsed seconds and the intro flag. Index zero is
transparent. See [Teto](internal/theme/teto.go) for an example. The catalog
drives validation, selection and rendering. The shared clock and half-block
renderer handle motion preferences and terminal sizing.

## Licensing and acknowledgments

Agentic is an independent, source-available project maintained for free,
non-commercial distribution. There is no paid Agentic product or hosted
service. Agent providers may charge separately.

The primary software license is **[FSL-1.1-MIT](LICENSE)**. It permits
use, modification and redistribution for permitted purposes, including
internal use. It restricts competing commercial offerings. The project's
non-commercial intent does not impose an additional ban on commercial use.
The [FSL overview](https://fsl.software/) explains the distinction.

Each covered version receives an additional MIT grant on the second
anniversary of the date its licensor made that version available. Agentic
releases do not change the dates for upstream code. The separate MIT grant
credited to Kujtim Hoxha remains in place for the material it covers.

### Upstream work

Agentic adapts parts of [Charm's Crush](https://github.com/charmbracelet/crush/tree/46995314c5553e96f72e73a48e8d2ab1cc8feb34/internal/ui),
including the frame renderer, animation clock, list and completion components,
gradients and synchronization helpers. Crush also informed the editor,
input routing, Markdown rendering and dialog layout. We thank Charmbracelet,
Inc., Kujtim Hoxha and the Crush contributors. The [pinned upstream
license](third_party/crush/LICENSE.md) is preserved with this repository.

Agentic adds independent multi-agent supervision, reconnectable sessions,
agent discovery, PTY routing and structured ACP and Codex integrations.
Agentic is unaffiliated with the upstream projects and CLI providers.

### Redistribution and artwork

Keep the [license](LICENSE), [attribution and version inventory](NOTICE),
[upstream license](third_party/crush/LICENSE.md) and
[third-party license texts](THIRD_PARTY_NOTICES.txt) with source and binary
distributions. Retain copyright notices and check the terms of each component.

Include [ARTWORK.md](ARTWORK.md) with the character themes and screenshots.
The character depictions have separate terms from the software. Crypton's
Piapro Character License covers qualifying non-commercial fan creations.
INTERNET permits qualifying free fan distribution of GUMI by individuals
and fan circles. Organizations need separate permission. These rights
do not expand when software becomes MIT-licensed.

See the [publication audit](docs/licensing.md) for the rights review and
remaining checks. The animations are rendered entirely in Go.
