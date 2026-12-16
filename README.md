# Agentic

<details>
<summary><strong>NOTICE REGARDING PROJECT SCOPE, INTENDED PURPOSE, AND INTEROPERABILITY</strong></summary>

> Agentic is an independent, general-purpose orchestration and integration environment designed to facilitate the concurrent operation, coordination, management, and interoperability of independently developed artificial intelligence coding agents, language-model interfaces, and associated development tools.
>
> **Agentic is not itself intended to constitute, represent, or operate as a substitute for any underlying coding agent, nor is it developed for the purpose of displacing, superseding, or rendering redundant the independently developed software with which it interoperates.** Its functionality is principally concerned with providing an extensible environment through which such software may be invoked, operated, coordinated, and managed, without requiring the underlying tools to surrender their respective identities, implementations, execution models, or independent functionality.
>
> The project is expressly designed to be complementary to, rather than inherently substitutive of, the software it integrates with. Its integrations are intended to facilitate interoperability and coexistence, including the concurrent use of Agentic alongside supported third-party applications. The availability of an integration, adapter, protocol implementation, or execution interface shall not, in and of itself, be construed as an assertion that Agentic replaces, incorporates, supersedes, or assumes ownership of the independently developed software exposed through such functionality.
>
> All integrated third-party applications, agents, services, protocols, and associated intellectual property remain subject to their respective ownership, licensing arrangements, terms of use, and applicable restrictions. Agentic does not purport to relicense, acquire ownership of, or independently grant rights to third-party software merely by providing mechanisms for its integration or operation.
>
> Unless expressly stated otherwise, references to third-party products, projects, organizations, trademarks, or services are provided solely for identification, compatibility, attribution, and interoperability purposes. Such references do not imply sponsorship, endorsement, authorization, partnership, or affiliation.
>
> Nothing in this notice shall be interpreted as modifying, superseding, waiving, or expanding the terms of any applicable software license, third-party agreement, or intellectual property right. The licensing terms governing Agentic and its respective components remain controlling and independently applicable.
>
> **In summary, Agentic is intended to provide an environment for coding agents, not to become another coding agent at their expense.**

</details>

Agentic runs multiple coding CLIs in one full-screen terminal dashboard. Each session has an independent process, directory, model setting, draft and output. You can leave the dashboard and reconnect from another terminal on the same machine.

Agentic is an independent project maintained at [github.com/golune/agentic](https://github.com/golune/agentic). Its Go module is `github.com/golune/agentic`. Kilo Code and Kilo Gateway are optional third-party integrations, not the project's identity or owner.

[Captured terminal frames](docs/frames.md) · [Git integration](docs/git.md) · [Architecture audit](docs/audit.md) · [License and credits](#licensing-and-acknowledgments)

## Contents

- [Features at a glance](#features-at-a-glance) · [Build and run](#build-and-run) · [Dashboard](#dashboard) · [Start a session](#start-a-session)
- [Agents](#agents) · [Custom agents](#custom-agents) · [Controls](#controls) · [Agentic Utility Inference](#agentic-utility-inference)
- [Selecting conversation text](#selecting-conversation-text) · [Scrolling](#scrolling) · [Appearance and theming](#appearance-and-theming)
- [Commands](#commands) · [Git integration](#git-integration) · [Native prompts and RTK](#native-prompts-and-rtk) · [Shared sessions](#shared-sessions)
- [Choosing a strategy](#choosing-a-strategy) · [Limits, handoffs and permissions](#limits-handoffs-and-permissions) · [Settings and global prompts](#settings-and-global-prompts)
- [Architecture and storage](#architecture-and-storage) · [Verification and performance](#verification-and-performance) · [Licensing and acknowledgments](#licensing-and-acknowledgments)

## Features at a glance

- **Many coding agents in one dashboard.** Run multiple agents at once. Each session keeps its own process, working directory, model setting, draft and output. Switch with **F3**, detach with `/detach`, and reconnect from another terminal on the same machine.
- **Broad and extensible agent support.** Discover 30+ built-in integrations without launching them, including Codex, Kilo, Freebuff, OpenCode, Claude Code, Gemini CLI and many more. Use **PTY**, **ACP** or Codex-compatible **RPC** modes where supported. Register your own agents with `/agent add`.
- **Structured and native sessions.** Structured ACP and RPC sessions provide Markdown rendering, syntax highlighting, expandable tool output, usage reporting and approval review. PTY sessions give each CLI the full terminal, including its own dialogs, colors and slash commands.
- **Full session control.** Start, resume, rename, stop, restart, switch and inspect sessions. Change the model or working directory with a planned restart. Broadcast input, inspect CPU and memory, and keep agents running after closing the dashboard with **Ctrl+Q**.
- **Shared sessions (rooms).** Run up to six members in a room, with 16 rooms per supervisor. Mix structured agents with native terminals. Use collaborative, sequential, parallel, adversarial, supervisor, consensus or manual strategies. Configure roles, prompt scopes, budgets, round limits, approvals and detached Git worktrees.
- **Agentic Utility Inference.** Press **Ctrl+L** to rewrite a draft and **Ctrl+Z** to restore the original. Get automatic session names and a searchable provider/model picker via **Alt+L**. Free routes require explicit zero pricing, and paid or unknown-price routes require confirmation.
- **Git integration.** Every action uses the focused session's working directory. `/git status` opens an animated dashboard that refreshes only while visible. Use the `/git` namespace for inspection, staging, commits, branches, remotes, stashes, tags and recovery, with confirmations for destructive actions.
- **Native prompts and RTK.** Press **F8** to insert the global prompt prefix into an idle CLI. Use `/instructions` to create project-local `AGENTS.md`, `CLAUDE.md` or `GEMINI.md` snapshots. Preview and manage RTK setup, detection and removal per project.
- **Conversation selection and scrolling.** Select structured messages with mouse drag, double-click or triple-click. Copy soft-wrap-aware text locally or through OSC 52. Scroll structured and PTY history, with **Alt+wheel** for primary history during mouse capture.
- **Appearance and theming.** Choose character themes, a terminal-adaptive System theme with an animated 3D distribution icon, or simple dark, light and charm themes. Create shareable JSON themes with animation, effects, particle and artwork definitions. Control motion presets, frame rate and reduced motion.
- **Searchable settings and global prompts.** Edit preferences through `/settings`, including display, motion, composer, scrollback and room defaults. Set a global prompt prefix with `/prompt`.
- **Local single-binary architecture.** Run one Go binary with no browser or JavaScript runtime dependency. A detached supervisor owns processes over a private Unix socket, so dashboards can disconnect and reconnect.
- **Documentation and verification.** Read the [manual](man/agentic.1), [captured frames](docs/frames.md), [integration catalogue](docs/integrations.md), [theming guide](docs/themes.md) and [Git guide](docs/git.md). Build and test locally with the included checks and benchmark harness.

## Build and run

Use Go 1.27 or newer on Linux with a UTF-8 terminal, PTYs and Unix sockets. Install your preferred CLIs and sign in with their normal login flows.

```sh
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o agentic ./cmd/agentic
./agentic
```

For a user-local installation from the canonical repository, run `go install github.com/golune/agentic/cmd/agentic@latest`; from a checkout, `go install ./cmd/agentic` also works. Put `$(go env GOPATH)/bin` on PATH if you haven't set GOBIN. The reference checkout is optional. The application has no browser or JavaScript runtime dependency. Individual agents may have their own requirements.

Read the [manual](man/agentic.1) with `man ./man/agentic.1`. Install it with `make install-man PREFIX="$HOME/.local"`. When upgrading, finish any running work and close the old supervisor before using new room commands. It exits automatically after all agents and dashboards close.

![Agentic dashboard with fixture agents](docs/frames/home.png)

Hatsune Miku, Kagamine Rin and Kagamine Len © Crypton Future Media, Inc. 2007. These fan animations depict Crypton Future Media, Inc.'s characters under the [Piapro Character License](https://piapro.jp/license/pcl). GUMI (Megpoid) © INTERNET Co., Ltd.; character use under [INTERNET's character guidelines](https://www.ssw.co.jp/products/vocal/character_guideline.html). See [artwork terms and credits](ARTWORK.md).

Kasane Teto © 線, 小山乃舞世 and TWINDRILL. Character use under the [Kasane Teto character terms](https://kasaneteto.jp/guideline/character.html), which adapt the [Piapro Character License](https://piapro.jp/license/pcl) with Teto-specific amendments. See the [official guidance](https://kasaneteto.jp/guideline/) and [artwork terms and credits](ARTWORK.md).

## Dashboard

Press any key to skip the intro. Use **Tab** or **Shift+Tab** to switch among **Start a session**, **Resume a session** and **Shared sessions**, or click a tab. ← and → also work when the composer is empty. Each tab remembers its selection. Navigate with ↑/↓ or the mouse wheel, then press Enter or click a row. Use `/detach` to return here while a session runs.

**Resume a session** lists the name, agent, integration mode, working directory and current state of each session. Selecting a live session reattaches to its process. Selecting a stopped session starts a fresh process with the saved launch settings. An unsent welcome-screen draft stays in the composer when you change tabs. Clear it with Ctrl+C before resuming, or use it to start a structured session.

![Resume with a live session and a stopped session](docs/frames/resume.png)

### Start a session

Choose an agent and mode with ↑/↓ and Enter, or click a row. **Ctrl+N** opens the searchable launcher anywhere outside a dialog. **Ctrl+T** in the setup form cycles available modes.

1. Enter a directory, or leave it empty for the directory where you ran Agentic. Relative paths use that same base, including in `/cwd`. Use ↑/↓ and Tab to browse recent paths and subdirectories. Tab also completes the first matching folder. Spaces are literal. Use `~` or `~/` for your home. Paths are checked for read and traversal access without shell expansion.
2. Press Enter to accept the directory and choose an optional name and model ID where supported. **Ctrl+S** launches with remaining defaults.
3. Press **F3** to switch sessions. A welcome-screen prompt becomes a draft when launching a structured session.

> **Shortcut:** Try `/new codex-rpc ~/projects/api` or `/new kilo ~/projects/web client`. In a native session press **F2** and enter `new codex-rpc ~/projects/api` to run an Agentic command.

## Agents

Agentic distinguishes **Built-in agents** (integrations that ship with Agentic) from **Custom agents** (integrations registered with `/agent add`). The [integration catalogue](docs/integrations.md) lists every built-in ID, executable, protocol mode, deterministic resume adapter, install guidance, verification status and documented upstream limitation. It covers Codex, Kilo, Freebuff, Free-Pi-CLI, Capy, Crush, Goose, Pi, Aider, Cline CLI, Qwen Code, Kimi CLI, Gemini CLI, Claude Code, OpenCode, OpenHands CLI, Continue CLI, Mistral Vibe, Codebuff, Amp, Auggie, Cursor CLI, GitHub Copilot CLI, Factory Droid, Codewhale, Reasonix, jcode, ForgeCode and Kiro CLI.

Discovery checks absolute PATH directories first, then common system and user installation directories. It finds executable names without running them, starts no background process and makes no network request. Only launch binaries you trust. Unavailable built-ins stay visible in `/agent` with install instructions and official documentation links; nothing is installed automatically.

Each integration exposes every compatible protocol mode: **PTY**, **ACP** and Codex-compatible **RPC** where available. ACP and RPC modes are offered before PTY variants in the launcher. Companion ACP executables such as `claude-agent-acp` and `vibe-acp` are discovered and labelled separately so the wrong binary is never launched.

Choose **RPC** or **ACP** for Agentic's own conversation, Markdown, syntax highlighting, expandable tool output, approval review and composer. The picker offers these modes by installed executable. Compatibility depends on the CLI version and authentication. See the [integration catalogue](docs/integrations.md) for the current implemented, automatically tested and live-tested status of each agent.

## Custom agents

Register, inspect, edit or remove your own locally installed agents through one slash command family:

| Command | Effect |
|---|---|
| `/agent add` | Prompt for name, executable, launch arguments and protocols (`PTY`, `ACP`, `RPC`); one integration can expose several protocols |
| `/agent edit <id>` | Modify a Custom integration without editing JSON; its ID stays stable |
| `/agent remove <id>` | Confirm removal of a Custom integration; built-ins and built-in modes cannot be removed |
| `/agent list`, `/agent inspect <id>` | Show Built-in vs Custom, availability, protocol modes and install guidance |

For protocol-specific launch arguments use `NAME=arguments`, for example `PTY, ACP=--acp --stdio`. Launch arguments are parsed as argv without a shell. Executable availability, argument safety, protocol names and ID collisions are validated before registration. Custom integrations appear in the agent picker, sessions, rooms, learned resume handling and persistence. Custom ACP and RPC modes use the existing structured adapters; custom PTY modes use the existing terminal adapter and learned/inferred resume flow. See [Custom agents](docs/integrations.md#custom-agents) for details and limits.

**PTY** gives the CLI the entire pane, including its own input, dialogs, colors and slash commands. Type `/help` directly to the CLI. The header shows **◆ PTY** for terminal focus and **Agentic** for dashboard focus. PTY status reflects the process. Agentic does not infer reasoning or approvals from terminal text.

Structured sessions use protocol events for reasoning, generation, tool execution, completion and errors. Model lists and token or context usage appear when reported by the integration. Context percentage uses the last reported turn usage for Codex. The composer sends `//help` as literal prompt text beginning with `/help`. CLI command interpreters live in PTY mode.

In structured sessions, **Ctrl+P** opens the pending permission request. Inspect the scope with ↑/↓, then choose y to approve or n to decline. Codex command and file-change requests are supported. The [ACP permission handler](https://agentclientprotocol.com/protocol/v1/tool-calls) uses one-time options and cancels requests without a one-time allow choice. Unsupported client requests return an error. Use native mode for other interactions, including authentication. No automatic approval or sandbox override flags are added.

## Controls

| Key | Action |
|---|---|
| F2 | Agentic palette, with optional leading slash and arguments |
| F3 / F4 | Switch session / return to latest output |
| Ctrl+T / Ctrl+B | Focus sidebar or return to pane / toggle sidebar |
| Ctrl+N / Ctrl+Q | Create session / close dashboard while agents continue |
| Ctrl+L / Ctrl+Z | Enhance an Agentic draft / restore the original before further edits |
| Alt+L or Ctrl+Shift+L | Choose a utility provider and model (Shift requires keyboard protocol support) |
| Ctrl+Shift+C | Copy the highlighted conversation text where the terminal passes this key through |
| Enter / Alt+Enter | Submit / insert newline in the composer |
| / in the composer | Search commands, ↑/↓ to select, Tab to complete, Enter to run |
| Tab / Esc | Switch dashboard tabs or toggle the structured sidebar / dismiss a menu |
| F6 / Ctrl+P | Expand or collapse structured tool blocks / review approval |
| Ctrl+C | Clear composer or interrupt when empty. In PTY focus the CLI receives it |

F2, F3, F4, Ctrl+T, Ctrl+B, Ctrl+N, Ctrl+Q and the utility picker shortcuts are reserved in native focus. Ctrl+L goes directly to the native application. The sidebar collapses below 76 columns. Use F3 there. At least 80 × 24 with UTF-8 and true color is recommended.

### Agentic Utility Inference

Press **Ctrl+L** in the composer to rewrite a draft. Keep editing to discard a pending rewrite, or press Esc, Ctrl+C or Ctrl+L again to cancel. Review the result, edit it or use Ctrl+Z immediately to restore the original. Only Enter sends the draft. In a shared session the leading @mention stays with the draft.

**Alt+L** opens a searchable provider picker followed by a model picker. Type to filter, use ↑/↓ and Enter to choose. ◆ marks the current selection. The utility model is independent of the coding model. Automatic selection requires a free route with explicit zero input and output prices and no other reported charges. Agentic checks pricing before each request. Paid and unknown-price models require explicit confirmation for both tasks.

| Provider | Credentials | Automatic selection |
|---|---|---|
| [Kilo Gateway](https://kilo.ai/docs/gateway/api-reference) | KILO_API_KEY or existing Kilo login | Eligible free routes |
| OpenRouter | OPENROUTER_API_KEY | Eligible free routes |
| OpenAI | OPENAI_API_KEY for the standard endpoint | Manual only |

Agentic also recognizes matching API keys in Kilo and OpenCode's XDG data auth files. Sign in again through the CLI if a token expires. The picker indicates detected credentials. The provider validates them on request. These are stateless text requests. Agentic never starts an agent turn, provides coding tools or adds utility replies to conversation history.

**Privacy and automatic naming.** Both features default to enabled. Enhancement sends the draft, task instructions and working directory's final name to the utility provider. Naming sends up to 512 characters of the first meaningful prompt with its own instructions and the project name. Agentic does not attach files, global prompts or conversation history. Keep secrets out of drafts. Disable automatic naming before sending sensitive prompts. New unnamed standalone sessions immediately get a local title of up to seven words. If inference fails that title stays. Manual names always win. Explicit broadcasts can name sessions, but Agentic never reads raw PTY keystrokes to infer titles. Rooms retain their chosen names.

In `/settings` → **Agentic Utility**, configure the existing `agentic.json` section `utility_inference`. The picker manages `provider`, `model`, `auto_free` (default true) and `allow_paid` (default false). Set `enhance` and `auto_name` independently, adjust `timeout_seconds` (1–120, default 20) or edit `enhancement_instructions` and `naming_instructions`. Clear either instruction in the editor to restore its default.

### Selecting conversation text

Drag across structured messages in either direction. Drag above or below the conversation to scroll. Double-click a word or triple-click a logical line. Agentic copies once on release and keeps the highlight until Esc or another click. Soft wraps and message labels stay out of the clipboard. Click a tool header or press F6 to reveal more output before selecting. Native PTYs keep their own mouse handling.

Use `/selection` or **Selection / clipboard** in settings. In the `selection` section, `enabled`, `auto_copy`, `notify` and `auto_scroll` default to true. Leave `foreground` and `background` blank for theme colors or set six-digit RGB hex values. The `backend` default is `auto`. Local options include `wl-copy`, `xclip`, `xsel`, `pbcopy` and `clip.exe`. SSH and terminals without a local helper use `osc52`. Your terminal or multiplexer must permit OSC 52 writes. Agentic can confirm transmission only. If a helper fails, the selection remains available for another copy.

### Scrolling

Wheel events, including terminal-encoded trackpad gestures, and Page Up/Down scroll structured conversations and primary-screen PTY history. When a CLI requests mouse reporting, Agentic forwards pane-relative events. Alternate screens keep their own contents and receive paging keys. Without mouse reporting, wheel input on the live alternate screen has no effect.

**Alt+wheel** or **Alt+Page Up/Down** accesses primary history even during mouse capture if the outer terminal passes the modifier through. Once scrolled back, use ordinary scrolling or **F4** to follow live output. Typing into a PTY also returns to live output. The dashboard remembers positions across switches and marks new output below the viewport. Positions are local to the connected dashboard. Old rows retain their recorded line breaks, so narrowing a terminal can crop long historical rows.

## Appearance and theming

All visual styling flows through [internal/theme](internal/theme): built-in and user themes share one palette, component/style, effect and artwork model. Users do not need to edit source code. Use `/theme` to browse themes. In native focus press F2 and enter `theme kagamine` or another theme command. Changes apply immediately and carry over to startup after a clean exit.

### Built-in themes

| Command | Palette and animation |
|---|---|
| `/theme miku` | Hatsune Miku in cyan and pink, with a wink and peace sign. Default showcase |
| `/theme teto` | Crimson and brass, bouncing curls and thumbs-down gesture |
| `/theme kagamine` | Yellow, gold, amber and white. Rin and Len take turns every 5.6 seconds through a spinning portal |
| `/theme gumi` | Green, lime and orange. GUMI winks, sings into a microphone and opens her arms |
| `/theme system` | Polls the terminal colorscheme, adapts its palette and renders a gradient, block-shaded 3D fetch icon of the detected Linux distribution |
| `/theme dark`, `/theme light`, `/theme charm` | Animated waveform |

| Rin | Portal | Len |
|---|---|---|
| ![Rin](docs/frames/rin.png) | ![Golden portal](docs/frames/portal.png) | ![Len](docs/frames/len.png) |

Kagamine Rin and Kagamine Len © Crypton Future Media, Inc. 2007. Fan artwork under the [Piapro Character License](https://piapro.jp/license/pcl). See [ARTWORK.md](ARTWORK.md).

Character art appears on the dashboard at 72 × 17 or larger. Smaller layouts keep all three tabs and give the available space to the list. Reduced motion makes tab changes immediate and holds each character theme on a still frame, with Rin shown for Kagamine.

### Animations and motion

New configurations use the Hatsune Miku theme and maximal motion at up to 24 fps. The intro runs alongside discovery and connection. A single animation clock drives the character, artwork, wordmark, notes, particles, focus accents and activity indicators. Normal and maximal motion loop continuously on the dashboard. Approval review pauses decorative motion. The active terminal pane belongs to its CLI, whose animations have independent settings.

Use `/animations` for presets and frame rates, or `/animations fps 30` for a custom ceiling from 1 to 60. `normal` reduces ambient density and frame rate, `minimal` animates activity only, and `off` or `reduced` stops the clock and skips startup art in motion. Choosing a preset clears reduced motion. The corresponding JSON fields are `theme`, `animations`, `fps` and `reduced_motion`. Preferences are saved on clean exit.

### Custom themes

Create your own themes as plain JSON files in `~/.config/agentic/themes/` (or `AGENTIC_THEME_DIR`). Define semantic palette roles, per-component styles, visual effects, animated frame artwork and/or rotating 3D fetch artwork. Use `/theme reload` to scan new files and `/theme <id>` to switch live without restarting. Invalid files are skipped with a notice; missing themes fall back to `dark`. `/theme validate <file>` checks one file.

Hatsune Miku is the default showcase and reference implementation. The standalone, copyable [example theme](docs/examples/example-theme.json) (`example-theme`) demonstrates frame animation, glow, scanlines, particles, trails and per-component styling without shipping as a built-in theme. Read the complete schema, palette tokens, component names, effect options, artwork formats and authoring guide in [docs/themes.md](docs/themes.md).

Character themes use indexed color tables and 64 × 48 sprite functions in `internal/theme`. See [Teto](internal/theme/teto.go) for an example. The shared clock and half-block renderer handle motion preferences and terminal sizing.

### System theme

The System theme polls the terminal colorscheme (background, foreground and cursor), derives its palette from those colors with distribution-brand accents detected in `/etc/os-release`, and renders a gradient-colored, block-shaded 3D fetch icon based on [areofyl/fetch](https://github.com/areofyl/fetch). Fetch icons scale with the terminal in the same centered art slot as character artwork. Unknown or unavailable identities use a neutral Linux logo and palette.

## Commands

The table below describes standalone sessions. Shared room commands are listed separately below. Omit arguments to open pickers or input dialogs where applicable. Session selectors accept the ID shown in `/sessions` or a title. Use IDs when titles repeat. Paths can contain spaces and may start with `~/`.

| Command | Effect |
|---|---|
| `/new [id [directory]]`, `/agents` | Start a fresh process or browse installed agents |
| `/agent [list, add, edit, remove, inspect]` | Manage Built-in and Custom agent integrations |
| `/sessions`, `/switch [session]` | Inspect or select a session |
| `/model [id]`, `/cwd [directory]` | Change launch settings and **restart a running process** |
| `/rename [title]` | Change the sidebar title |
| `/stop [session]` | Terminate the process group, escalating after two seconds |
| `/restart [session]` | Wait for termination and start a new process |
| `/detach` | Return to the welcome screen without stopping anything |
| `/resume [session]` | Attach to a live process or relaunch a stopped one |
| `/status`, `/resources` | Inspect status or sample Linux process CPU and RSS |
| `/broadcast [text]` | Send to running PTYs and ready standalone structured agents |
| `/insert [text]` | Preview and paste the global prefix with optional text into a live terminal (F8) |
| `/instructions` | Preview a project-local copy of your global prompt |
| `/rtk [install, status, remove]` | Preview setup, inspect RTK detection or undo project setup |
| `/git [status, init, log, …]` | Open the animated Git dashboard or run a repository action for the focused session |
| `/refresh` | Rescan executable directories |
| `/theme [miku, teto, kagamine, gumi, system, dark, light, charm]`, `/settings` | Change colors or dashboard preferences |
| `/utility`, `/enhance` | Pick a utility model or enhance the current draft via F2 |
| `/selection` | Configure conversation selection and clipboard |
| `/animations [preset]` | Set motion intensity or choose a frame rate |
| `/clear` | Clear the current display and buffered history |
| `/help`, `/quit` | Browse commands or close the dashboard |

**Outside a room, broadcast enters text into each native terminal's current prompt.** Check for login and permission screens first. Agentic cannot classify a native prompt reliably. Native `--model` flags are enabled in the catalogue only where upstream documents them; other CLIs use their own selectors. ACP/RPC modes use protocol model selection where advertised. Model names, provider settings and login requirements depend on the agent.

### Git integration

Git commands always use the focused session's working directory and Git's normal repository-root discovery. They are unavailable when no session is focused, and switching sessions never carries the previous repository context forward. `/git status` opens a separate animated dashboard with its own focus; Escape closes it without sending input to the underlying PTY. The dashboard refreshes immediately, then every 15 seconds only while it is visible. Press `r` for a manual refresh.

The `/git` namespace covers inspection, initialization, staging, commits, branches, remotes, stashes, tags and recovery. Destructive operations require confirmation; discarding uncommitted changes or rewriting published history requires a second confirmation. Agentic never force-pushes, automatically resets or cleans, resolves conflicts, or changes Git identity and configuration. A successful `/git init` uses a neutral notice with the initialized path. See the [Git integration guide](docs/git.md) for the full command reference, dashboard contents, polling lifecycle and safeguards.

### Native prompts and RTK

At an empty CLI prompt press **F8**, review the global prefix and press Enter to paste it. Type your message and submit it in the agent as usual. **F2 → /insert** also accepts message text. Insertion flattens line breaks and never submits. During a scheduled PTY turn F8 retains its delivery and reply controls.

To apply instructions to direct typing across launches, select an idle agent, choose **F2 → /instructions**, inspect the path and contents, and press Enter to create the file. Restart the CLI. Agentic uses `AGENTS.md` for Freebuff, Codex, Kilo, OpenCode, Pi and Crush, `CLAUDE.md` for Claude Code and `GEMINI.md` for Gemini CLI. This is a plain-text snapshot in the working directory. Other tools and Git may see it. Edits to `/prompt` or clearing the prefix leave project files unchanged. For existing instruction files use F8 or merge your instructions manually.

#### Filter command output with RTK

Use `rtk git status`, `rtk go test ./...` or `rtk ls` for filtered output. Leave shell builtins and keywords alone. Use `rtk bypass` when you need raw output. In RTK 1.3, `rtk proxy` is the deprecated alias for that bypass. It tracks usage without filtering.

In an idle session, open **F2 → /rtk status** to check the executable, project files and known user integrations. **F2 → /rtk** previews installation in the session's working directory. Review the paths, instructions and any executable hooks before confirming. Restart the agent and follow its own trust prompts. No user-wide RTK settings are changed.

* Agentic creates `RTK.md` with the command guidance and appends a marked `@RTK.md` reference to the CLI's instruction file. The block includes a short fallback for clients that do not expand file references. A standalone `RTK.md` may go unread. These project files can be tracked by Git.
* Existing guides, references, hooks and custom inline instructions are preserved. The exact tracking-only file generated by earlier versions of `/rtk` can be replaced after preview. Review any custom `rtk proxy` advice separately. Use `/instructions` for an exact global prompt snapshot.
* Where supported, Agentic stages a native file using the installed RTK in a temporary home. It skips occupied paths and detected user integrations. Detection checks known locations and text patterns. It cannot verify whether a CLI has enabled a hook or will follow instructions.

| Agent | Additional project file |
|---|---|
| Codex | `.codex/hooks.json` (command hook) |
| Claude Code | `.claude/settings.json` (command hook) |
| Kilo | `.kilocode/rules/rtk-rules.md` (model instructions) |
| Pi | `.pi/extensions/rtk.ts` (executable extension) |

**/rtk remove** previews removal across **all agents in this directory**. It removes unchanged managed blocks, keeps unrelated edits, and preserves modified files and guides still referenced by project instructions. A migrated tracking-only file is restored. Ownership records under `socket_dir/rtk/` contain hashes and Agentic's own additions, keyed by the resolved project path. Moving the project or deleting the records prevents automatic removal. No project file is adopted merely because it mentions RTK.

### Shared sessions

Choose **Shared sessions → New shared session** or enter `/room Review`. Use `/add` to launch each member with its own directory, one-word nickname and optional model ID. Choose Kilo or OpenCode over ACP, Codex over RPC (`/add codex-rpc`), or an installed native terminal (`/add codex-pty`, `/add freebuff`). Base names prefer structured integrations when available. Existing private sessions remain separate. A room can host six members. The supervisor keeps up to 16 rooms.

### Native members in a mixed room

ACP and RPC advance automatically on protocol completion. A PTY turn holds its queue slot and workspace until you publish a reply, cancel or time out.

1. Press **F7** or use `/terminal Nova` to open a member. Sign in if needed. Verify that the live terminal is at an empty agent prompt. **F4** returns to live output. **F7** returns to chat without ending the turn.
2. At **deliver**, press **F8** to inspect the full prompt including persistent instructions and peer context. Enter sends it to the terminal. Line breaks become spaces when bracketed paste is unavailable. Handle all approvals in the native CLI. Use **F2** for Agentic commands inside a terminal.
3. Wait for the agent to finish. Press **F8** again, choose a visible line or write a reply, edit it, then review and confirm publication. Only the confirmed text enters the room. Exclude credentials, tool logs, private reasoning and approvals. The palette equivalents are `/deliver` and `/reply`.

`/participation Nova assisted` (default) suggests review after 1.5 seconds of quiet following output. Silence can also indicate an approval or a pause. `/participation Nova manual` disables the hint. Neither mode auto-shares. Native members cannot participate in token or cost limited cycles. The room timeout includes review time. Cancelling a delivered native turn interrupts and then stops its process. Use `/restore` to relaunch offline members. Direct terminal input remains outside scheduler controls.

![A shared conversation with two fixture ACP agents](docs/frames/shared.png)

For example, name the members `Builder` and `Reviewer`. Run `/role Reviewer Find regressions and suggest tests`, then ask for a migration plan. In the default collaborative mode, Reviewer sees Builder's proposal. Type `@Builder revise the plan` for a single answer or `/relay Builder address the review` to include the last answer explicitly.

**F5 Manage** opens the workspace menu. Highlight a shared session before opening it to edit that room from the dashboard. The second line shows running and queued counts, member names or active speakers. Use F3 for sessions, `/resources` for process samples, and `/settings` for preferences.

#### Choosing a strategy

Use `/mode` between cycles. Switching preserves the transcript and underlying threads. Each user message creates one finite queue. A reply cannot start a new cycle. Independent turns still have the agent's own thread history.

| Mode | Scheduling |
|---|---|
| `collaborative` | Pass earlier public answers to the next speaker in order. |
| `sequential` | Run in order without peer handoffs. |
| `parallel` | Send the same question independently to eligible members, subject to slots, workspace locks and budgets. |
| `adversarial` | Ask participants to challenge assumptions, critique proposals and offer fixes. Requests at least two passes within limits. |
| `supervisor` | Choose `/supervisor Nova`. Nova proposes assignments, workers respond, then Nova reviews. Each pass reserves both coordinator turns. |
| `consensus` | Ask participants to reconcile proposals. Finish early when every unmuted member's latest vote ends with the same exact `AGREE: conclusion` line. Report lack of agreement at the bound. |
| `manual` | Use `@name question` or `/mention`. No automatic follow-up. |

| Commands | Action |
|---|---|
| `/room [name]`, `/rooms [name]`, `/dashboard`, `/manage` | Create, browse, return home or open workspace controls. |
| `/rename`, `/duplicate`, `/archive`, `/restore`, `/delete` | Rename, copy settings offline, stop and archive, launch offline members or delete. `/disband` also deletes a room. |
| `/add [kilo or opencode]`, `/remove`, `/agents`, `/members` | Manage the roster. A second instance of the same CLI is allowed. |
| `/lead name`, `/mute name`, `/unmute name` | Change order or participation between cycles. |
| `/mention name message`, `/ask`, `/relay`, `/delegate` | Address one agent, optionally relay the last answer or assign a task. Exchanges are visible in the room. |
| `/broadcast text`, `/debate text`, `/consensus text` | Override the strategy for one cycle. Room broadcasts request one independent pass. |
| `/queue`, `/pause`, `/resume`, `/stop`, `/cancel` | Inspect or skip pending work, suspend new dispatches, continue or cancel active and pending work. |
| `/profile name`, `/nickname`, `/avatar`, `/color` | Configure a member. An avatar is one glyph. Colors accept `#RRGGBB`. |
| `/provider`, `/model` | Provider is a display label. The model ID selects the CLI model and restarts the member. Authentication and provider routing stay with the CLI. |
| `/compact`, `/groups` | Reduce message spacing or fold a discussion cycle. |
| `/globals`, `/roomprompt`, `/role`, `/agentprompt`, `/prompts` | Edit or inspect persistent prompt scopes. Member commands take a nickname followed by a value. Use `-` to clear a member field or room prompt. |
| `/context [name]`, `/limit name bytes` | Inspect the last peer payload sent to each member or override that member's byte limit. Zero inherits the room limit. |
| `/defaults`, `/budget`, `/rounds`, `/rate`, `/permissions`, `/worktree` | Configure scheduling, cost, approvals and workspace isolation. |

#### Limits, handoffs and permissions

`/defaults` edits `room_defaults` for newly created rooms. Use `/budget` or `/budget timeout 90` for an existing room. `/rounds 1` requests one pass per group message by default. The dashboard accepts 1–3 passes. A room's turn and iteration ceilings always apply. Single recipients answer once.

| Key | Default | Range and meaning |
|---|---:|---|
| turns | 18 | 1–36 requests per cycle including coordinator turns |
| iterations | 3 | 1–6 maximum passes, subject to requested rounds |
| concurrent | 3 | 1–6 simultaneous requests in a parallel room |
| timeout | 300 | 1–3600 seconds per request including approval waits |
| context | 12288 | 128–65536 bytes of attributed JSON peer data |
| retain | 0 | 0–128 earlier assistant messages beyond the current cycle |
| summary | 0 | 0–4096 bytes per extract. Zero keeps full replies. Longer extracts preserve the beginning and end. |
| tokens | 0 | 0–100000000 reported tokens per cycle. Zero disables. |
| cents | 0 | 0–10000000 estimated US cents per cycle. Zero disables. |

**Every request can incur charges and run tools.** Set a whole-number blended USD price per million tokens for each participant with `/rate Nova 5`. A cost budget requires rates. Agentic serializes metered turns, checks ACP or RPC usage after each reply and stops if usage is missing or a ceiling is reached. These are admission limits. A single call can exceed them. The estimate does not account for separate input, output, caching or tool rates.

The wire prompt orders global, room, role and member instructions before the strategy and user question. Agentic leaves provider system instructions alone. Handoffs are labeled untrusted JSON lines with the author, CLI, provider and model. The latest complete replies take priority. If the newest reply alone exceeds the limit it is shortened on a UTF-8 boundary. The inspector shows the actual peer block. Tools, approval details and reasoning events never enter this block. Pattern matching skips replies containing recognizable credentials. **Free-form answers can still disclose sensitive data.** Do not use untrusted participants or enter secrets. Native terminals can display delivered instructions.

`/permissions Nova ask` requires review of ACP and RPC permission requests with Ctrl+P. `/permissions Nova deny` refuses those requests automatically. Approval tokens are member-specific and single-use. These settings cannot restrict tools the CLI runs without asking. Coordinator proposals are data. They cannot authorize tools, change limits or run slash commands. Cancellation sends ACP cancel, Codex interrupt or native Ctrl+C, then terminates an unresponsive member's process group after two seconds, with a further two seconds before forced termination. Cancellation cannot undo writes or remote operations.

Concurrent room turns in the same Git checkout or nested paths are serialized. A conflicting turn in another room stops the new cycle. Use `/worktree ../review-copy` from an idle room to create a detached Git checkout at HEAD from Agentic's launch directory and prefill the add form. Only committed content is included. Review, merge and remove worktrees yourself. Workspace checks cannot cover unrelated processes, standalone sessions, paths outside the declared workspace or changes made by external tools.

Room definitions, profiles and prompts are stored in private `rooms.json` beside the supervisor socket. The transcript, queue, approvals and last handoffs remain in memory. Reconnect with `/rooms` while the supervisor is alive. After a supervisor restart, use `/restore` to launch fresh processes. Archive stops processes and keeps the definition. Duplicating copies the configuration without launching agents or copying chat.

### Settings and global prompts

Click **⚙ Settings** on the dashboard or below **Dashboard** in the sidebar, or open `/settings` from the composer or F2. Type to filter, then press Enter to toggle or edit. Preferences save on clean exit.

![Searchable Agentic settings](docs/frames/settings.png)

* `/prompt` edits the prefix for structured prompts, standalone broadcasts and all room turns including reviewed PTY deliveries. Try `/prompt Always include a test plan`. Clear it with `/prompt off`. Only the original user message appears in the transcript. The prefix is plain text in `global_prompt` in the local settings file. Agents receive it and may repeat or log it. Keep secrets out. Confirm standalone broadcasts when native sessions are running. A leading slash bypasses the prefix in native terminals. Direct typing stays under the CLI's control, including passwords, approval decisions and slash commands.
* Display options include sidebar visibility, optional Nerd Font gear, character artwork, Markdown, expanded tools, and usage counters.
* Motion options control the startup sequence, particles and event effects. Set `motion_ms` from 100 to 3000 for trail duration (default 850). Typing, navigation and sends trigger short trails. Reasoning, generation, tool calls, approvals, speaker changes and completion drive the header and sidebar indicators. Reduced motion disables the shared clock.
* Adjust composer height (1–10 lines), structured wheel scrolling (1–12 lines), discussion rounds, or PTY scrollback (1–10,000 lines, applied when the supervisor next starts).

## Architecture and storage

* Bubble Tea owns terminal setup, signals, alternate-screen cleanup and the single UI event loop. Ultraviolet draws clipped regions. Crush's frame renderer reuses screen buffers and serializes changed rows. The editor grows to four lines by default. Idle sessions stop scheduling frames once effects settle. Motion can be disabled entirely.
* `internal/adapters` declares protocol and launch capabilities. Supervisor protocol handlers translate ACP and Codex events into session snapshots. The UI selects a presentation by capability. Integrations are compiled in.
* A detached copy of the same binary owns processes and communicates via a private Unix socket. It inherits the environment of the dashboard that started it. It exits after five seconds with no clients or live agents. All clients viewing a PTY share its dimensions and input.
* Each PTY has one reader and a Charm CVT terminal emulator. Only the selected grid is transferred, with output bursts coalesced at roughly 32 ms. Alternate-screen agents own their internal scrollback. Structured messages use Glamour and Chroma with cached completed blocks.
* User settings live in `$XDG_CONFIG_HOME/agentic/agentic.json` (normally `~/.config/agentic/agentic.json`). The old project-local file is ignored. Session metadata, room definitions and structured transcripts persist in private SQLite databases (`sessions.db`, `rooms.db`, `history.db`) under Agentic's XDG data directory; pending approvals and drafts stay in supervisor memory. `socket_dir` defaults to `~/.local/state/agentic/run` and must be private (0700). It holds the socket and launch metadata for up to 20 recent sessions. Configure `output_buffer_max_lines` from 1 to 10,000 (default 10,000) before starting the supervisor. This bounds each PTY history ring. The live emulator is capped at 500 × 200 cells. Structured history retains up to 128 messages, roughly 256 KiB, with 64 KiB per message.
* **Restarting or relaunching creates a fresh agent process.** Recent metadata and Agentic's saved transcripts do not restore the external agent's underlying thread; agents may keep their own histories. A reboot or logout that terminates user processes ends supervision.

## Verification and performance

```sh
go fmt ./...
go vet ./...
AGENTIC_BIN="$PWD/agentic" go test -count=1 ./...
AGENTIC_BIN="$PWD/agentic" go test -race -count=1 ./...
```

Set AGENTIC_BIN after building to include the Linux PTY test of the actual binary. It checks termios restoration, alternate-screen transitions, live resize, slash routing, two mock CLIs, output and reconnect without relaunch. Unit tests cover layouts down to 1 × 1, Unicode, filtering, history limits, structured messages and permission handling.

### Orchestration benchmark

<details>
<summary>Show measurements and methodology</summary>

These measurements predate continuous dashboard animation. Expect higher dashboard CPU usage with normal or maximal motion enabled.

Medians of three alternating runs on Chimera Linux x86-64, Go 1.27.3, CGO disabled, 96 × 24 PTY, default motion. Run `python3 scripts/bench.py ./agentic` with a stripped production build. The optional harness uses Python's standard library and two local ACP fixtures. The application itself needs no Python runtime.

| Measurement | Baseline f0e9caa | Orchestration build |
|---|---:|---:|
| First skippable intro frame | 36.4 ms | 33.5 ms |
| Median key to echoed glyph | 13.14 ms | 13.19 ms |
| Dashboard idle CPU / RSS | 18.74% / 43.04 MiB | 0% / 43.34 MiB |
| Room idle CPU / RSS | 3.50% / 43.25 MiB | 0% / 44.59 MiB |
| Streaming CPU / RSS | 23.99% / 44.60 MiB | 16.49% / 45.20 MiB |

Each CPU sample spans four seconds. Linux `/proc` counters combine the dashboard and supervisor and exclude child agents. RSS includes shared pages. Zero indicates no measurable ticks in the median sample. The input test times 20 distinct Unicode characters from PTY write to terminal output. Each mock streams 60 short plain-text chunks at 50 ms intervals, in sequence. The startup timer ends at the first skip hint, before discovery is necessarily complete. These are local measurements, not estimates of provider latency or rich Markdown rendering costs.

Isolated real CLI checks covered Kilo's mouse-driven command list and Codex's alternate-screen sign-in UI. Protocol fixtures exercised model catalogs, usage, streaming and approvals. Authenticated turns, physical trackpad hardware and all other CLI versions remain unverified.

</details>

## Licensing and acknowledgments

Agentic is an independent, source-available orchestration environment currently distributed free of charge, without a paid Agentic product or hosted service. It is not itself a coding agent, and it does not bundle, replace or require the agents it integrates. Crush is one optional PTY integration: users can run Crush directly, through Agentic, or alongside other agents. Agentic does adapt some Crush UI components; those contributions and the independent supervision, discovery, room, utility, Git and local SQLite code are documented separately in the [licensing audit](docs/licensing.md).

The primary software license is **[FSL-1.1-MIT](LICENSE)**. It grants rights for a Permitted Purpose, which is any purpose other than a Competing Use. A Competing Use is making the Software available to others in a commercial product or service that substitutes for the Software, substitutes for another qualifying product or service, or offers the same or substantially similar functionality. Agentic is currently distributed free of charge with no paid Agentic product or hosted service. That is a factual description of the current distribution, not a legal conclusion that every possible use is outside Competing Use. The [FSL overview](https://fsl.software/) and the [licensing audit](docs/licensing.md) explain the distinction and the remaining uncertainties.

Each covered version receives an additional MIT grant on the second anniversary of the date its licensor made that version available. Agentic versions and upstream Crush versions have independent grant dates, and Agentic is not MIT-licensed before the applicable grant takes effect. The separate MIT grant credited to Kujtim Hoxha remains in place for the material it covers.

### Upstream work

Agentic adapts parts of [Charm's Crush](https://github.com/charmbracelet/crush/tree/46995314c5553e96f72e73a48e8d2ab1cc8feb34/internal/ui), including the frame renderer, animation clock, list and completion components, gradients and synchronization helpers. Crush also informed the editor, input routing, Markdown rendering and dialog layout. We thank Charmbracelet, Inc., Kujtim Hoxha and the Crush contributors. The [pinned upstream license](third_party/crush/LICENSE.md) is preserved with this repository.

The System theme's animated, gradient-colored, block-shaded 3D distribution icon adapts the renderer from [areofyl/fetch](https://github.com/areofyl/fetch), copyright (c) 2026 areofyl and licensed under ISC. The full ISC text is retained in [LICENSE](LICENSE) and [third_party/fetch/LICENSE](third_party/fetch/LICENSE), and the provenance is recorded in [NOTICE](NOTICE). The original project uses the same heightmap relief, extruded point cloud, perspective projection, z-buffer, Blinn-Phong lighting and sub-cell shading approach.

Agentic adds independent multi-agent supervision, reconnectable sessions, agent discovery, PTY routing and structured ACP and Codex integrations. Crush's coding-agent loop, tools, LSP/MCP and permissions remain in Crush; Agentic uses its `crush` executable only as an optional PTY integration. There is frontend and chat-presentation overlap, so this is a technical distinction rather than a legal ruling on Competing Use. Agentic is unaffiliated with the upstream projects and CLI providers; no endorsement or partnership is claimed.

### Redistribution and artwork

<details>
<summary>Redistribution requirements and character artwork terms</summary>

Keep the [license](LICENSE), [attribution and version inventory](NOTICE), [upstream license](third_party/crush/LICENSE.md) and [third-party license texts](THIRD_PARTY_NOTICES.txt) with source and binary distributions. Retain copyright notices and check the terms of each component.

Include [ARTWORK.md](ARTWORK.md) with the character themes and screenshots. The character depictions have separate terms from the software. Crypton's Piapro Character License covers qualifying non-commercial fan creations. INTERNET permits qualifying free non-commercial fan distribution of GUMI by individuals and fan circles; organizations and commercial or promotional uses need separate permission. Kasane Teto has its own terms adopting the PCL form with Teto-specific amendments. These rights do not expand when software becomes MIT-licensed.

The portal effect is procedural code. Historical notes record an unidentified third-party animated clip as a motion reference; no clip, frame or branding asset is retained in the repository or history. See [ARTWORK.md](ARTWORK.md) and the [licensing audit](docs/licensing.md).

</details>

See the [publication audit](docs/licensing.md) for the rights review and remaining checks. The animations are rendered entirely in Go.
