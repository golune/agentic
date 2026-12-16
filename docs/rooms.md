# Working in a room

Create a shared session from the dashboard to choose its directory. The
name field can stay blank to use utility naming after the first accepted
request. A supplied name is preserved. The shortcut `/room Review` uses the
directory where Agentic started. Use a
trusted, writable project. Add agents with `/add`, give them unique
one-word nicknames and choose a directory for each. If Builder and Nova
are the names you entered, try the following.

```text
/role Builder Implementer
/role Nova Security reviewer
/ask @Builder Identify the files needed for the migration
/relay Nova Check the proposed file list for risks
/activity @Nova
```

Wait for each turn before starting another. Roles are free text. Coordinator,
architect, implementer, reviewer, tester, researcher, documentation specialist
and security reviewer are examples. A role describes work. Set scheduling
with `/mode` and permissions with `/permissions` separately.

At 98 columns and ten rows or more, a participant rail appears beside the
open primary sidebar. F9 focuses participants. Use ↑/↓ to choose, Enter
to address or attach, ← to return to sessions and Esc to leave navigation.
Click a participant to address them. With less space or the sidebar hidden,
F9 opens the member picker. Use F3 for sessions. Tab completes names after
`/ask @`. Enter resolves an exact nickname first, then a unique prefix.
Messages and replies are visible to the room even when addressed to one agent.

| Target | Without text | With text |
|---|---|---|
| ACP | Open an addressed input | Submit through session/prompt |
| Codex-compatible RPC | Open an addressed input | Submit through turn/start |
| PTY | Focus the running terminal | Stage a reviewed turn and attach when ready |

In a terminal, check the room, member and session in the header. **F7
detaches** without closing the process. F4 returns to live output. F8 reviews
the staged prompt. Confirm only at an empty, ready agent prompt. F8 later
lets you edit and publish a reply. Silence cannot prove readiness. Direct
keystrokes reach the CLI except for [reserved controls](../README.md#controls).
A pending review can time out. Cancelling a dispatched turn may terminate
the process. F7 is the safe way to leave it running.

## Room protocol v1

The supervisor owns the queue. A user request starts a bounded cycle. Each
turn has one assignee. The private prompt includes the task, identity, role,
room directory, path to the generated guide and coordination rules.
Eligible replies travel as attributed, untrusted JSON lines in subsequent
prompts. `/context` inspects the actual handoff. Strategies that run independent
turns omit peer context. Use `/relay` for an explicit handoff. Permission
checks and approval tokens remain outside this protocol.

A participant may include one line like the following in a completed reply.

```text
ROOM {"kind":"help","to":"Nova"}
```

Write the explanation on a separate line. The first valid signal wins.
Use ack, progress, finding, help, question, response, handoff or human.
Omit the recipient for the room. Human goes to the user. Identity is bound
to the responding process. A signal adds a timeline entry and never starts
work. Help and human requests remain visible in folded cycles. PTY users
must explicitly publish the text. No automatic discovery by arbitrary CLIs
is assumed. A directed signal names its audience and does not guarantee that
the recipient will run, read it or respond. Agents cannot submit commands
by editing the journal.

### Inspect and recover

Use `/activity` for ordered metadata, or filter with one substring such as
`/activity @Nova`, `/activity review`, `/activity turn 2` or a request ID.
Use `/queue` for live scheduling and `/groups` for folding. A turn completing
means its transport finished. Verify the work before accepting the task.

The directory `.agentic/rooms/<room-id>/` contains a managed AGENTS.md,
a local Git ignore file and protocol.json. The root AGENTS.md stays intact.
The guide is regenerated on roster changes only if its checksum matches.
Preserve edits elsewhere before restoring a damaged guide. An edited guide
blocks synchronization and new work until resolved. A failed sync after a
membership change leaves the private recipe updated. Check the roster before
retrying. A missing session directory on a legacy room disables this layer.
Create a room with a designated project to enable it.

The journal has version, room, members and events. Each event includes version,
id, room, sequence, UTC time, from, to, kind and payload. Reply identifiers
correlate events to a request. Turn numbers and transport appear when known.

| Event | Meaning |
|---|---|
| request | User request admitted, addressed to the room or one member |
| assignment | Scheduled turn before dispatch |
| submitted | Accepted by the structured writer queue, receipt unconfirmed |
| review | PTY prompt awaiting the human |
| paste | Reviewed input handed to the terminal, execution unconfirmed |
| complete | Structured turn finished or reviewed PTY answer published |
| closed, cancelled, failed, interrupted | Cycle ended, stopped, failed or left open at restart |

The last 512 events are retained per room. Sequence establishes order across
clock changes. Reusing an ID within this window fails. Resubmitting the same
text creates a fresh request. Directory locks serialize cooperating writers.
A temporary file is synced and renamed, then the directory is synced.
Interrupted temporary files are ignored. Malformed records block publication.
An unfinished cycle is marked interrupted at the next room synchronization
after restart. There is no automatic resend or claim of exactly-once execution.
Private SQLite state and the local journal commit separately. A failed write
after submission appears as an error. Check the agent before retrying.

### Boundaries

- Only nicknames, roles, project location in the guide and protocol metadata
  belong here. Never include secrets in those fields. Recognizable credential
  patterns are rejected, but pattern matching cannot detect every secret.
  Prompts, replies, provider settings, approval tokens and terminal buffers
  stay out of the journal. The private transcript may contain sensitive text.
- The Linux implementation rejects path components that are symbolic links.
  Use real paths. Runtime files have private permissions on creation. The
  local ignore file leaves project Git configuration untouched. Check Git
  status if paths were tracked previously. Disbanding leaves local records
  for inspection, including past participant names.
- Shared directories require trust. Anyone with filesystem access can tamper
  with records. They confer no authorization. Use separate OS accounts or
  isolated workspaces when stronger separation is necessary.
- The scheduler serializes overlapping project roots and detects cross-room
  contention. Announce file ownership, pause on conflicts and confirm handoffs.
  Separate worktrees allow parallel edits. No file locks constrain independent
  subprocesses. Turn, iteration, concurrency, timeout and usage budgets bound
  dispatch. See [limits](../README.md#limits-handoffs-and-permissions).
