# Agent integrations

Agentic separates **Built-in agents** from **Custom agents** everywhere an
integration is listed, selected, inspected or persisted. Built-ins ship in the
central catalogue in `internal/discovery/catalog.go`; custom integrations are
registered by the user through `/agent add` and stored in `agentic.json` under
`custom_agents`.

## Rooms

All room-capable integrations use the [same protocol](rooms.md). ACP and RPC
receive structured prompts. Native terminals require reviewed interaction.
The mixed-room tests exercise simulated transports. The binary test attaches
to an actual Linux PTY running a local shell fixture. Neither requires
credentials or proves compatibility with every version of an external CLI.

## Verification status

The columns below are deliberately separate:

- **Implemented**: launch metadata, executable discovery, protocol mode
  selection, room participation and cleanup use the shared PTY/ACP/RPC adapters.
- **Auto-tested**: the repository tests exercise catalogue completeness, mode
  resolution, launch arguments, deterministic resume templates and extraction,
  custom registration/validation/config persistence and the `/agent` workflow.
  These tests do not start upstream CLIs. They are not a claim that a vendor's
  current release implements a protocol exactly as documented.
- **Live-tested**: an actual authenticated CLI was run against the integration
  during this change. **No upstream CLI was live-tested here.** Install and
  verify each CLI with its own authentication and version before relying on
  it. Protocol compatibility depends on that installed version.

No integration is auto-installed. Built-ins that are not executable on `PATH`
remain visible in `/agent` and show their install instructions and upstream
docs in `/agent inspect <id>`. Install commands in the catalogue are guidance;
always prefer the linked upstream documentation for the current release and
platform. A missing dependency never starts a background process or makes a
network request.

## Built-in catalogue

Every primary integration has a PTY mode. Structured ACP or RPC modes are
additional selectable modes using the same executable; companion ACP
executables are discovered separately and never launched through the wrong
binary. ACP/RPC modes select models over the protocol where advertised.

| Agent | ID | Executables | Protocol modes | Deterministic PTY resume | Notes / upstream limitations |
|---|---|---|---|---|---|
| OpenAI Codex | `codex` | `codex` | PTY, `codex-rpc` (Codex app-server) | `resume [--model M] ID` | Existing integration; RPC streams reasoning, tools and usage. |
| Kilo Code | `kilo` | `kilo` | PTY, `kilo-acp` (`acp`) | `--session ID [--model M]` | Existing integration. |
| Freebuff | `freebuff` | `freebuff` | PTY | `--continue ID` | Existing integration; model selection is native. |
| Free-Pi-CLI | `free-pi-cli` | `free-pi-cli`, `free_pi_cli` | PTY | `--session ID [--model M]` | Existing integration. |
| OpenCode | `opencode` | `opencode` | PTY, `opencode-acp` (`acp`) | `--session ID [--model M]` | Existing integration. |
| Claude Code | `claude-code` | `claude`, `claude-code` | PTY | `--resume ID [--model M]` | ACP is exposed by the separate companion `claude-code-acp` (`claude-agent-acp`); the CLI has no native ACP mode. Install companion with `npm install -g @agentclientprotocol/claude-agent-acp`. |
| Gemini CLI | `gemini-cli` | `gemini`, `gemini-cli` | PTY, `gemini-cli-acp` (`--acp`) | `--resume ID [--model M]` | `--experimental-acp` was replaced by `--acp` in recent releases; verify your CLI version. |
| Crush | `crush` | `crush` | PTY | `--session ID` | Upstream ACP work is not merged in current documented releases; PTY only. Model selection uses Crush's own selector (`--model` is not assumed). |
| Pi | `pi` | `pi` | PTY | none (learned/inferred PTY fallback) | Pi has a Pi-specific JSONL RPC mode, not the Codex app-server RPC protocol, so Agentic exposes PTY rather than claiming RPC compatibility. `--model`/`--provider` are native; session continuation through `/resume`/`--continue` is interactive rather than a documented ID flag. |
| Aider | `aider` | `aider` | PTY | none (learned/inferred PTY fallback) | Aider restores the latest chat history; no specific session-ID resume flag was documented. Supports `--model`. |
| Goose | `goose` | `goose` | PTY, `goose-acp` (`acp`) | `session --resume --session-id ID` | `goose acp` is documented; verify installed Goose version. |
| Cline CLI | `cline` | `cline` | PTY, `cline-acp` (`--acp`) | `--id ID [--model M]` | Verification depends on Cline CLI version; provider is normally chosen in Cline config or `-P/--provider`, which is not a separate Agentic field. |
| Qwen Code | `qwen-code` | `qwen` | PTY, `qwen-code-acp` (`--acp`) | `--resume ID [--model M]` | Verify `qwen acp`/`--acp` in your version. |
| Kimi CLI | `kimi-cli` | `kimi` | PTY, `kimi-cli-acp` (`acp`) | `--session ID [--model M]` | Install method changes upstream; follow the linked Kimi Code CLI documentation. |
| OpenHands CLI | `openhands` | `openhands` | PTY, `openhands-acp` (`acp`) | `--resume ID` | No documented PTY `--model` flag found; use OpenHands provider/model configuration. Structured ACP can use advertised model options. |
| Continue CLI | `continue` | `cn`, `continue` | PTY | none (learned/inferred PTY fallback) | No documented ACP mode found in current CLI docs. `--resume` restores the latest session only; no specific ID resume flag was documented. `--model` supported. |
| Mistral Vibe | `mistral-vibe` | `vibe` | PTY | `--resume ID [--model M]` | ACP is exposed by the separate `mistral-vibe-acp` companion (`vibe-acp`), not the main `vibe` executable. |
| Codebuff | `codebuff` | `codebuff` | PTY | none (learned/inferred PTY fallback) | No official ACP adapter was verified. ID-based continuation is not documented; Agentic does not guess a resume command. |
| Amp | `amp` | `amp` | PTY | `amp threads continue ID` | ACP is exposed by the separate community `amp-acp` companion. Follow https://ampcode.com/docs/cli for the current installer. |
| Auggie | `auggie` | `auggie` | PTY, `auggie-acp` (`--acp`) | `--resume ID [--model M]` | Upstream docs differ between versions about `--resume` vs `--session`; verify continuation flags for your installed version. |
| Cursor CLI | `cursor-cli` | `agent`, `cursor-agent` | PTY, `cursor-cli-acp` (`acp`) | `--resume ID [--model M]` | Executable is `agent` (alias `cursor-agent`), not `cursor-cli`. |
| GitHub Copilot CLI | `github-copilot` | `copilot` | PTY, `github-copilot-acp` (`--acp`) | `--resume=ID [--model M]` (also `-r`, `--session-id`) | Verify ACP flag availability in your Copilot CLI version. |
| Factory Droid | `factory-droid` | `droid` | PTY, `factory-droid-acp` (`exec --output-format acp`) | `--resume ID [--model M]` | Droid's ACP transport is through `droid exec --output-format acp`; exec semantics may differ from interactive PTY. |
| Codewhale | `codewhale` | `codewhale` | PTY, `codewhale-acp` (`acp`) | `resume ID` | Model switching is documented primarily through `/model`; PTY does not assume `--model`. |
| Reasonix | `reasonix` | `reasonix` | PTY, `reasonix-acp` (`acp`) | `--resume ID [--model M]` | Verify installed release for ACP and resume flags. |
| jcode | `jcode` | `jcode` | PTY, `jcode-acp` (`acp`) | `--resume ID [--model M]` | Follow https://jcode.sh/docs for the current installer. |
| ForgeCode | `forgecode` | `forge`, `forgecode` | PTY | `--conversation-id ID` (also `conversation resume ID`) | No ACP mode was verified. No documented `--model` flag was found; ForgeCode uses its `:model` selector. |
| Kiro CLI | `kiro-cli` | `kiro-cli`, `kiro` | PTY, `kiro-cli-acp` (`acp`) | `chat --resume-id ID [--model M]` | Verify `kiro-cli acp` and resume flags in your release. |
| Capy | `capy` | `capy` | PTY | none (learned/inferred PTY fallback) | Capy is primarily a cloud/desktop product; no documented local interactive coding CLI or ACP protocol was verified. The catalogue entry is limited and the executable name/install path should be confirmed against Capy's current Dock documentation before use. |

### Capability notes

- **Executable discovery** is read-only: it checks executable names on `PATH`
  and common install directories without running binaries.
- **ACP** reuses the shared Agent Client Protocol adapter for initialize,
  session/new, session/load, session/set_config_option, permission requests,
  tool updates, streaming responses and graceful termination. Authentication
  dialogs and unsupported client requests are left to the native CLI or
  reported as protocol errors; Agentic does not auto-approve or inject sandbox
  override flags.
- **RPC** reuses Agentic's Codex app-server adapter. A custom agent selecting
  RPC must implement that app-server-compatible JSON-RPC protocol; other
  product-specific RPC formats are not translated.
- **PTY** runs inside the shared terminal adapter. Deterministic resume is used
  only where a safe template is registered above; everything else falls back
  to validated learned/inferred templates when utility inference is enabled.
- **Utility inference** is independent of the coding agent. Custom and
  built-in sessions receive the same configured utility model for draft
  enhancement and automatic naming.
- **Rooms** accept every registered built-in or custom protocol mode that is
  available. Structured ACP/RPC members use protocol messages; PTY members use
  reviewed terminal delivery.
- **Cleanup** uses the shared process-group termination path for PTY processes
  and protocol shutdown/close for structured sessions.
- **Efficiency**: adding entries to the catalogue creates no background
  process, timer or network request. Executables are checked only during
  explicit discovery, and protocol adapters are shared.

## Custom agents

Use `/agent add` to register a locally installed executable:

1. **Name**: display name shown in pickers.
2. **Executable**: a command on `PATH`, a path, or an absolute path. Agentic
   checks that it is a regular executable file without running it.
3. **Launch arguments**: parsed as argv without a shell. Quotes and backslash
   escapes are supported. These arguments apply to every selected protocol
   unless overridden.
4. **Protocols**: a comma-separated selection of `PTY`, `ACP` and/or `RPC`.
   Append `=arguments` for protocol-specific launch arguments, for example:

   ```text
   PTY, ACP=--acp --stdio, RPC=app-server
   ```

   An explicit empty override (`ACP=`) passes no arguments for that protocol.

The integration ID is a slug derived from the name and made unique against
built-in IDs, executable aliases, built-in mode IDs and existing custom IDs.
Invalid definitions, unsafe argument characters, missing or non-executable
binaries and protocol collisions are rejected before saving.

Other commands:

- `/agent` or `/agent list`: list Custom and Built-in entries with availability.
- `/agent inspect <id>`: show category, executable, protocols, arguments and
  install/docs guidance for unavailable built-ins.
- `/agent edit <id>`: run the same workflow with existing values prefilled; the
  stable ID is preserved.
- `/agent remove <id>`: confirm and remove a Custom integration. Built-in
  integrations and their protocol modes cannot be edited or removed.

Custom ACP integrations use the shared ACP adapter and therefore support
session restoration when the agent implements `session/load`, protocol model
selection when it advertises model configuration options, streaming/tool
events, permissions and room participation. Custom RPC integrations use the
existing app-server adapter. Custom PTY integrations participate in sessions,
rooms and persistence; deterministic resume templates are learned/inferred
(per-protocol deterministic custom resume configuration is not part of the
current `/agent add` workflow), and explicit PTY model flags are not exposed
through the four-field workflow. Running processes are not stopped by removing
their configuration; restart or recreate them after re-registering if needed.

Custom definitions live in `agentic.json`:

```json
{
  "custom_agents": [
    {
      "id": "local-agent",
      "name": "Local Agent",
      "executable": "/home/me/bin/local-agent",
      "args": ["--mode", "interactive"],
      "protocols": [
        {"protocol": "PTY"},
        {"protocol": "ACP", "args": ["--acp"]}
      ]
    }
  ]
}
```
