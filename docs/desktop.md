# Agentic workspace guide and engineering record

## Baseline c01a5a3

The supervisor owns PTYs, Codex app-server and ACP v1. Bubble Tea receives
snapshots, maps input and paints Ultraviolet cells. The transcript renderer
retains logical offsets for selection. SQLite holds launch recipes separately
from history. Startup restored only twenty records. Agent-specific permission
queues projected only their first entry. The System theme ran a separate
terminal color query timer. The Git inspector polls only while open.

Keep model selection and capability checks in the existing adapters. Keep
authorization in the supervisor. Bind decisions to live random request IDs,
expire them with the transport, and save only historical outcomes. Treat
AgenticChat as a dedicated structured session with an explicit project
directory and private conversation history. Commands and cross-session actions
always originate from user interaction.

## Visual contract

Graphite uses a recessed canvas, raised navigation, lighter cards, bright
selection and small blue controls. Desktop depth comes from cell backgrounds,
a one-cell shadow and rounded edge glyphs. Keep text and hit regions stationary
during short eased color changes. Reuse the motion scheduler. Respect reduced
motion and never cover terminal content with application controls while typing.

## Checklist

- [x] Inspect baseline, upstream transports, theme and persistence boundaries
- [x] Graphite toolbar, depth, theme migration, icons and navigation
- [x] Saved library, accents, usage and ideas
- [x] Unified inbox, policy enforcement and adapter tests
- [x] AgenticChat, context and orchestration
- [x] Visual checks, benchmarks, documentation and regression tests

## Everyday workflow

Start at **Workspace**. Tab cycles between launch, resume and shared rooms.
Choose **Library** or use `/library` for pinned, recent, active, busy, archived,
chat or waiting sessions. Select a sort by name or a directory grouping,
then type to filter. F10 or right-click opens the selected session’s controls.
Use **Session color** to replace the automatically assigned accent. Older
sessions without an accent use a deterministic color from the session ID.
Pinned sessions come first in recent work. Archive stops an idle process
and keeps the transcript. Unarchive it before resuming. **Remove** stops
the managed process group and deletes the local record. Files created
by the agent and the provider’s own history can remain.

### AgenticChat

Alt+J or `/chat` opens searchable chat history. Choose **New conversation**,
then an installed ACP or Codex RPC integration. Use the model step when
offered or the CLI’s own default. The coding agent supplies tool, research
and model capabilities. The utility model is separate.

- **Standalone** starts in a fresh directory under Agentic state. This changes
  the working directory only. The agent retains its native filesystem rights.
- **Project** starts in a directory you choose. Check the project’s own
  instructions and the CLI’s trust settings before launch.
- **Open AgenticChat from here** preselects the directory and links the
  source ID. The source transcript stays separate.
- **Coordinate** authorizes one reviewed action at a time. You can inspect
  another session, stage its status in your draft, create a development
  session with the assistant’s reply as a draft, or delegate edited text
  to a structured agent. Inspect the target directory and permission mode.
  If the target is busy, one task can wait for successful turn completion.
  Cancel it in Coordinate. Process replacement, interruption, policy changes
  and failures invalidate queued work. The supervisor records outcomes.
  No timer or autonomous model loop executes tasks.

Use `/attach relative/path` for a local UTF-8 file up to 16 KiB. Agentic
opens the file under the session root and stages the text in the composer.
Review before sending. The attachment marker suppresses utility naming
on that prompt. Use `/edit` for a revised draft, `/retry` for a confirmed
new turn and `/code` for triple-backtick blocks. F6 expands tool activity.
Ctrl+C interrupts a running turn. `/clear` clears local messages. Restart
with fresh history to drop the saved agent session identifier as well.
The local transcript keeps the existing 128-message and size limits.
Providers differ in whether they can resume their own context.

### Requests and permissions

Shift+Right opens the oldest live request. Ctrl+P reviews the current
session. `/inbox` shows all sessions, a session filter when multiple
origins are waiting, and the latest 24 decisions. Use the arrow keys
to inspect details, Enter for responses and Esc to defer. The first
response defaults to **Later**. Focused native terminals keep their keys.
Close a modal before opening another. Configure shortcuts in Settings
or use `chat_key` and `inbox_key` in the user configuration.

Agentic governs **only requests delivered by the integration**. An agent
may perform operations without asking. Check its own sandbox and approval
settings. Use `/access` on a standalone structured session or chat.

| Policy | Behavior |
|---|---|
| Manual Approval | Default. Inspect and authorize one request at a time. |
| Approve for Me | Choose **Approve and remember** on an eligible request. One grant binds the session, executable, integration, directory, model, method and operation fields. Transport correlation IDs are excluded. A changed operation requires review. |
| Full-Access | Explicit confirmation enables automatic acceptance of supported permissions. Questions still need answers. Native restrictions remain. |

Reselecting a mode revokes the learned grant. A directory change resets
the policy. Rooms retain individual `/permissions` settings. A grant
matches the operation description, which cannot guarantee equivalent side
effects when files or the environment change. Treat agents as trusted
executables. Review requests again after changing integration setup.

The supervisor creates a random live token per request, checks session
ownership and rejects consumed or expired tokens. Local SQLite retains
up to 256 outcomes, including policy changes. It stores no reusable approval
tokens or question answers in the audit. The transcript filter omits messages
containing recognized credential patterns. It cannot detect arbitrary secrets.
Keep secrets out of prompts, agent output, titles, utility input and saved ideas.

| Adapter | Behavior and evidence |
|---|---|
| ACP v1 | [Tool permissions](https://agentclientprotocol.com/protocol/v1/tool-calls) use one-time options or cancellation. See the [schema](https://github.com/agentclientprotocol/agent-client-protocol/blob/main/schema/v1/schema.json) and [Codex ACP implementation](https://github.com/zed-industries/codex-acp/blob/main/src/codex_agent.rs). Exact grants require structured raw input. |
| Codex app-server | Agentic handles command and file-change approvals and bounded nonsecret questions. Only command requests with a concrete command support exact grants. See [app-server](https://developers.openai.com/codex/app-server/), [method definitions](https://github.com/openai/codex/blob/main/codex-rs/app-server-protocol/src/protocol/common.rs) and [question client](https://github.com/openai/codex/blob/main/codex-rs/app-server-test-client/src/request_user_input.rs). Other RPC dialects need their own adapters. |
| PTY | Native interaction, authentication and approvals remain with the CLI. Use F7 to detach from a room member. See [room delivery](rooms.md) for readiness and journal semantics. |

**Deny with instructions** collects the replacement text locally. Submitting
it sends an actual denial first. Agentic sends the alternative as a new
prompt only if the original turn ends successfully. Interruption or failure
discards the follow-up. Rooms require a separate explicit turn. Neither
adapter receives invented permission fields.

### Activity and suggestions

`/stats` aggregates retained session and room counters. Working time
sums measured agent turns and can overlap. A completed turn does not
prove that a development task succeeded. ACP token reports accumulate,
Codex reports thread totals, and `/status` shows available context, limits
and room estimates. Older records may have no observations. Agentic has no
general billing feed or complete historical provider ledger.

`/ideas` sends only the reviewed objective and context to the configured
utility service after confirmation. Select a provider with Alt+L if you
prefer an explicit model over automatic selection. You can refine, dismiss,
save up to 20 suggestions in local configuration, remove saved suggestions
or create a draft. Review the draft before sending. Repository contents
are never automatically gathered for suggestions.

## Verification

The production Go binary ran under Linux PTYs. The shell fixture covers
resize, detachment, reconnection and terminal restoration. The chat fixture
opens AgenticChat, sends a project prompt, reviews a mock ACP permission with
Shift+Right, selects one-time approval and checks the actual protocol response
before streaming. RPC question and policy tests use in-process fixtures.
The [gallery](frames.md) exports real renderer cells from deterministic test
data. Coverage includes all five presets at 42, 76 and 118 columns. The
comparison uses local simulations without authenticated provider accounts.

```sh
make build
AGENTIC_BIN="$PWD/agentic" go test -count=1 ./...
AGENTIC_BIN="$PWD/agentic" go test -race -count=1 ./...
make lint
go test ./internal/tui -run '^$' -bench 'Desktop|Workspace' -benchmem
python3 scripts/bench.py ./agentic
python3 scripts/bench.py ./agentic --attach
python3 scripts/bench.py ./agentic --chat
```

## Measurements

Linux amd64, Intel i5-8365U, Go 1.27.3. See the [earlier work log](overhaul.md)
for comparisons against master. Here the comparison starts at `c01a5a3`,
immediately before the desktop work. Binaries used `CGO_ENABLED=0`,
`-trimpath` and `-ldflags="-s -w"`. Live 96 × 24 PTY samples compare the
baseline to `d6094c6` before final review-menu adjustments. Size, chat
streaming and Go benchmark results use the subsequent build at `c518b19`.

| Measurement | Before | After |
|---|---:|---:|
| Binary bytes | 23,691,424 | 23,871,648 |
| First startup hint, ms | 34.4 | 36.6 |
| Idle dashboard CPU / RSS MiB | 0% / 50.84 | 0% / 50.82 |
| Idle two-agent room CPU / RSS MiB | 0% / 54.71 | 0% / 55.85 |
| Two-agent stream CPU / RSS MiB | 17.24% / 57.06 | 23.99% / 57.82 |
| One agent streaming CPU / RSS MiB | 9.99% / 57.66 | 14.49% / 58.12 |
| Median input echo, ms | 13.28 | 13.06 |
| Median F7 attach / detach, ms | 13.22 / 13.36 | 12.83 / 13.64 |
| Cached frame, µs | 454 | 460 |
| Allocations per cached frame | 688 | 714 |
| Session and room switch pair, ms | 1.570 | 1.519 |
| Room and terminal pair, ms | 1.206 | 1.185 |
| Render benchmark goroutines | 3 | 3 |

CPU and RSS sum the UI and supervisor, excluding external agents.
Each CPU sample spans four seconds. Repeating the same PTY workload
back to back gave 12.99% → 16.00% for a streaming pair and 10.49% → 4.25%
for one stream. Room RSS during that stream was 56.59 → 57.98 MiB.
Concurrent streaming remains a performance concern. The supervisor publishes
more snapshot metadata and the UI computes workspace totals on each update.
The history filter also examines persisted messages. The samples cannot
isolate the contribution of each. No idle timer was added. Git refresh
remains scoped to the open Git view.

Go results use medians of three alternating runs per revision at 120 × 32.
The initial standalone baseline frame was 360 µs and a loaded post-change
run was 631 µs. The alternating runs better account for host load.
The final Desktop run measured 521 µs for dashboard rendering, 1.22 ms for
a 1,000-session overview update, 709 µs for chat streaming, 1.11 ms for a
64-request inbox, 481 µs for motion and 613 µs for resizing. The chat PTY
sample used 55.45 MiB and 5.5% CPU during mock streaming.

## Remaining boundaries

- Authenticated ACP and Codex deployments, remote terminals and multiplexer
  combinations require further interoperability testing. Providers can
  execute outside the request channel. Native terminals have no structured
  policy enforcement.
- Scheduling covers one reviewed successor after a successful turn.
  Queued work is memory-only. There is no calendar service or automatic
  model-driven cross-session control. Research and links come from the
  selected agent. Chat editing and regeneration create new turns.
- The shared clock uses eased color changes for navigation, notifications
  and selection. Some actions share transitions. Closing a dialog returns
  immediately to the underlying view. Unicode and private glyph widths depend
  on the terminal. The ASCII option covers branding and semantic icons.
- The library loads saved metadata at startup. Very large histories may need
  paging. Runtime collaboration records and private transcripts have separate
  retention limits. See [room recovery](rooms.md) and the
  [rights review](rights.md) before distributing a release.
