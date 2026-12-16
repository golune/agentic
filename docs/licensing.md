> This audit describes a specific historical revision. Start with the [license guide](rights.md) for the current source tree.

# Publication, licensing and interoperability audit

Reviewed 2026-12-16 against Agentic HEAD `6fb19de`, the current tree, the
implementation in `cmd/` and `internal/`, and the local Crush revision in
`references/crush` at `46995314c5553e96f72e73a48e8d2ab1cc8feb34`. The earlier
baseline was `73b51d7`; legal commits `34fa698` and `6fb19de` followed it.
This document is a provenance and compliance review. It is not a legal
opinion, does not amend or interpret any license, and does not create rights
or warranties. **Review remaining third-party rights and unresolved
questions before release.** No permissions were requested externally.

## Interpretation and controlling terms

This audit records provenance, verified implementation facts and Agentic's
intended operation within the applicable terms. The operative legal texts —
[LICENSE](../LICENSE), [ARTWORK.md](../ARTWORK.md), [NOTICE](../NOTICE), the
pinned Crush license, the fetch ISC notice and the upstream texts cited in
[THIRD_PARTY_NOTICES.txt](../THIRD_PARTY_NOTICES.txt) — control over any
summary or description in this document. Where a statement here conflicts
with an applicable license or character term, the applicable term prevails.
Where a translation differs from an authoritative upstream text, the
authoritative text prevails. No waiver, sublicense, estoppel or expansion of
third-party rights shall be inferred from Agentic's inclusion of a reference,
a credit, a compatibility mapping or a screenshot. [ARTWORK.md](../ARTWORK.md)
states the detailed defined terms and compliance position for each character
license by article; this audit supplies the supporting code, licensing,
functional and release analysis.

## Project purpose and scope

### Verified facts

Agentic is a terminal management environment and detached process supervisor
for independently developed coding-agent programs. The repository contains:

- executable discovery that checks PATH and common installation directories
  without running candidates (`internal/discovery/discovery.go`,
  `Discovery.Discover`);
- a built-in catalogue of integrations and protocol modes
  (`internal/discovery/catalog.go`) and user-defined Custom agents
  (`internal/adapters/custom.go`, `internal/tui/agents.go`);
- process supervision and reconnectable sessions over a private Unix socket
  (`internal/supervisor/socket.go`, `supervisor.go`, `internal/session/session.go`);
- its own local state persistence in independent SQLite databases for
  session records, rooms and structured transcripts
  (`internal/store/sqlite.go`, `migrate.go`, `supervisor/persistence.go`,
  `roomstore.go`), separate from external agents' state;
- PTY integration through `creack/pty` and CVT terminal emulation
  (`internal/supervisor/supervisor.go`, `terminal.go`);
- ACP v1 and Codex-compatible app-server JSON-RPC adapters
  (`internal/supervisor/acp.go`, `codex.go`);
- shared sessions with finite queues, scheduling strategies, handoffs, budget
  limits and reviewed native-terminal delivery (`internal/supervisor/room.go`,
  `schedule.go`, `native_room.go`, `internal/session/policy.go`);
- session-scoped Git operations with explicit argv and confirmations
  (`internal/git/`, `internal/tui/git.go`, `gitview.go`), and user-requested
  worktree creation (`internal/tui/worktree.go`);
- project-local instruction and RTK helpers with previews and confirmation
  (`internal/adapters/instructions.go`, `rtk.go`);
- stateless text utility requests for draft enhancement, automatic naming and
  session-identifier extraction (`internal/utility/service.go`,
  `providers.go`);
- a Bubble Tea/Ultraviolet terminal frontend with reused Crush UI components
  (`internal/tui/`, `internal/csync/`).

### What Agentic is not

Agentic does not contain a coding-agent runtime. It has no package equivalent
to Crush's `internal/agent`, `internal/agent/tools`, `internal/permission`,
`internal/db`, `internal/lsp` or `internal/mcp`; its `internal/store`
databases hold only Agentic's own session metadata, room recipes and
structured transcripts, not Crush sessions, workspace indexes or coding
tools. It does not implement an LLM conversation/tool loop, file-editing
tools, a model-provider runtime for coding turns, LSP/MCP clients, or a
repository index. Its only direct model
HTTP calls are the stateless `/chat/completions` requests in
`internal/utility`; that package explicitly has no agent, session,
filesystem tools, tool dispatcher or executable command surface, rejects
responses containing tool calls, and is used for short text tasks.

Agentic is not a fork or replacement of Crush. It invokes Crush's existing
`crush` executable as one optional PTY integration (`internal/discovery/catalog.go`
entry `crush`; [docs/integrations.md](integrations.md)). It does not bundle,
install, patch or redistribute Crush or any other agent executable. It has no
mandatory dependency on Crush: `go.mod` imports no Crush module, and the
Crush-derived files are limited to the attributed UI/helper files listed
below.

At the same time, Agentic is not devoid of overlapping functionality. It is
a terminal chat and dashboard interface, and it reuses Crush's frame
renderer, animation clock, list/completion components, gradients and terminal
UI patterns. Its structured sessions also render conversation, Markdown,
tool output and approval UI for external ACP/RPC agents. Those overlaps are
real, but they concern the frontend and coordination layer rather than
Crush's coding-agent backend. This distinction is technically supported, not
a legal conclusion.

## FSL-1.1-MIT analysis

### Actual license language

The operative text is [LICENSE](../LICENSE), matching the upstream Crush
revision's [LICENSE.md](../third_party/crush/LICENSE.md) for the FSL portion
(SHA-256 `3faa5d4f3a51f07e4963b993f27af4b9344d7c509fa20aa856dd878788ba5f18`),
with an added Agentic copyright notice and retained fetch ISC and Kujtim
Hoxha MIT texts. The FSL terms provide:

- **Licensor.** "The party offering the Software under these Terms and
  Conditions."
- **The Software.** "Each version of the software that we make available
  under these Terms and Conditions, as indicated by our inclusion of these
  Terms and Conditions with the Software."
- **License Grant.** Subject to compliance with the License Grant, Patents,
  Redistribution and Trademark clauses, a right to use, copy, modify, create
  derivative works, publicly perform, publicly display and redistribute the
  Software for any Permitted Purpose.
- **Permitted Purpose / Competing Use.** A Permitted Purpose is any purpose
  other than a Competing Use. A Competing Use is "making the Software
  available to others in a commercial product or service that" (1)
  substitutes for the Software, (2) substitutes for any other product or
  service the licensor offers using the Software that exists as of the date
  the Software is made available, or (3) offers the same or substantially
  similar functionality as the Software. Permitted Purposes expressly
  include internal use and access, non-commercial education, non-commercial
  research, and professional services provided to a licensee using the
  Software in accordance with the terms.
- **Patents.** A patent license for Permitted Purpose uses that would
  necessarily infringe the licensor's patents, ending if the licensee asserts
  a patent infringement claim against a party over the Software.
- **Redistribution.** The terms apply to all copies, modifications and
  derivatives. Redistributors must include a copy of or link to the terms and
  must not remove copyright notices provided in or with the Software.
- **Disclaimer.** The Software is provided "as is" without warranties,
  including fitness, merchantability, title and non-infringement; liability
  for indirect, special, incidental and consequential damages is limited as
  stated.
- **Trademarks.** No right to use the licensor's trademarks, trade names,
  service marks or product names except for displaying License Details and
  identifying the origin of the Software.
- **Future MIT grant.** An additional MIT license takes effect on the second
  anniversary of the date the licensor makes each version available. The
  grant is version-specific and does not create a single conversion date for
  all material.

### Competing Use assessment

The Competing Use definition is narrower than a general prohibition on
competing software. It first requires making the Software available to
others in a **commercial product or service**, and then requires one of the
three listed relationships: substitution for the Software, substitution for
another qualifying product or service, or offering the same or substantially
similar functionality.

**Current factual position.** Agentic is currently distributed free of
charge as an independent, source-available fan project, with no paid Agentic
product, hosted service or subscription. The maintainer's stated intent is
non-commercial. On that factual premise, the threshold "commercial product or
service" is not met, so the project's current free distribution is most
naturally assessed as outside Competing Use and within the FSL's permission
to redistribute for Permitted Purposes. This is a reasoned assessment based
on the stated distribution facts, not a legal guarantee. A README disclaimer
or the maintainer's intent does not by itself establish the legal
characterization.

**Why the assessment could change.** If Agentic is sold, bundled with a paid
offering, sponsored or promoted for commercial benefit, offered as a hosted
or managed service, or otherwise made available in a commercial product or
service, the analysis changes materially. Crush is a terminal AI coding
assistant and Agentic is a terminal interface with overlapping chat,
Markdown, tool-display and TUI functionality. The third prong ("same or
substantially similar functionality") is not limited to being the identical
kind of coding agent. A commercial product containing the Crush-derived UI
components and substantial terminal-assistant functionality could be argued
to offer substantially similar functionality even if its architecture is
complementary and it does not itself run a coding-agent loop. Prongs (1) and
(2) also require a closer substitute analysis. Do not describe Agentic as
having "no overlapping functionality"; the implementation demonstrates
overlap in the frontend. Obtain legal advice and make a documented
Competing Use assessment before any commercial or promotional distribution.

**Hypothetical changes requiring a fresh assessment.** Current free,
individual, non-commercial distribution does not resolve the following:
paid distribution or paid tiers, hosted or managed service, sponsorship,
advertising or commercial promotion, donor or sponsor benefits, commercial
bundling, paid integrations, or commercial redistribution by third parties
(including
redistribution after a future MIT grant takes effect). Each changes the
commercial-use premise and requires a documented reassessment of all three
Competing Use prongs, frontend overlap, and the separate character terms.
None is automatically permitted by the architecture distinction or a README
disclaimer.

**Other limits.** Permitted Purposes are a license boundary, not a statement
that every recipient's use is permitted. Redistributors must comply with the
Redistribution clause and retain all notices. The FSL is not an OSI-approved
open-source license, and Agentic must not be described as MIT-licensed before
the applicable version-specific future grant date.

### License layers and separate material

| Layer | Material | Governing terms | Future MIT date |
|---|---|---|---|
| A | Original Agentic contributions (supervisor, sessions, rooms, discovery, adapters, utility, Git, custom agents, original themes) | FSL-1.1-MIT declared in [LICENSE](../LICENSE) and [NOTICE](../NOTICE) | Per Agentic version, measured from when that licensor made the version available |
| B | Crush-derived/adapted files listed in [NOTICE](../NOTICE) | Crush revision `46995314...` FSL-1.1-MIT; pinned copy in [third_party/crush/LICENSE.md](../third_party/crush/LICENSE.md); Kujtim Hoxha MIT notice retained | Per upstream Crush version, measured from the upstream licensor's availability date; Agentic does not reset it |
| C | Separately MIT-licensed Kujtim Hoxha material, fetch ISC adaptation, third-party Go modules, character artwork | Separate MIT, ISC, module licenses in `THIRD_PARTY_NOTICES.txt`, and character terms in [ARTWORK.md](../ARTWORK.md) | MIT already applies to Kujtim Hoxha material; fetch is ISC; character rights are separate |
| D | Independent functionality developed specifically for Agentic | Agentic's FSL notice, not a grant of rights in Crush | Per Agentic version; never averaged with upstream dates |

The root [LICENSE](../LICENSE) retains Charmbracelet's copyright notice
because it incorporates the pinned FSL text and upstream terms. That notice
must not be read as a claim that Charmbracelet owns original Agentic code,
and the added Agentic notice must not be read as a claim of ownership over
Crush material. The FSL defines "Licensor" as the party offering the Software;
for Crush-derived material the upstream licensor is Charmbracelet, Inc.,
while for original Agentic contributions the repository identifies "Agentic
Contributors." The exact legal person or entity offering original Agentic
contributions under the FSL is not otherwise specified in LICENSE.

Repository evidence examined on 2026-12-16: all 309 reachable commits at
HEAD `6fb19de` are authored and committed by `golune <wizard@cuck.stream>`,
the remote is `golune/agentic`, and no contribution agreement, CLA, DCO,
copyright assignment or legal-entity record appears in the tracked tree.
The pre-rewrite history used `Agentic <agentic@local>` metadata, so commit
authorship does not by itself establish copyright ownership or authority to
license. There are no other named authors in the reachable history, which
supports (but does not legally prove) that the maintainer controls the
current original code. The authoritative record should therefore state that
copyright ownership and contributor licensing authority remain unresolved
pending maintainer confirmation.

**Proposed clarification, not applied to LICENSE:** the maintainer should
confirm the legal person or entity and then state, for example,
"Copyright (c) 2026 <confirmed legal person or entity>, for original Agentic
contributions only. Original Agentic contributions are offered under
FSL-1.1-MIT by <confirmed legal person or entity> as Licensor." Do not adopt
this placeholder or change the `Agentic Contributors` line without that
confirmation. For future external contributions, the maintainer should
publish explicit contribution terms (such as inbound=outbound FSL with a
DCO or a signed CLA) and an attribution rule before accepting them; no such
policy exists now.

## Functional comparison: Agentic and Crush

| Aspect | Crush (`references/crush`, `46995314...`) | Agentic |
|---|---|---|
| Primary purpose | Terminal AI coding assistant | Environment that runs, manages and coordinates independently installed agents |
| Coding-agent loop | Implemented internally: `internal/agent/agent.go` (`SessionAgent.Run`), `coordinator.go`, prompt and tool packages, provider/model integration | Not implemented; launches external executables and speaks PTY, ACP v1 or Codex app-server RPC to them |
| Model/provider runtime | Coding providers, OAuth/model pickers, providers config | No coding model runtime; stateless `internal/utility` text requests to Kilo Gateway, OpenRouter or OpenAI for enhancement/naming/extraction |
| Tools and permissions | Internal tool execution, MCP/LSP, permissions, workspace/file tracking, database-backed sessions | Forwards keys/paste/mouse to PTY agents; handles ACP/RPC approval requests without approving automatically; no built-in coding tool executor |
| Session model | Own coding sessions with database/history | Supervisor process sessions, reconnectable clients, saved launch metadata, external agent resume adapters |
| Coordination | Single coding agent, including optional internal delegation tools | Multiple independent agent processes, shared rooms, six-member rooms, scheduling/handoffs, budgets and worktrees |
| UI | Full coding-agent TUI | Orchestration dashboard, session sidebar, structured/native panes and Git dashboard; reuses Crush UI components |
| Relationship | Upstream reference and optional integration | Integrates `crush` as a PTY agent; can run alongside other agents or without Crush |

The reuse relationship is limited and mapped in [NOTICE](../NOTICE): eleven
files in `internal/csync/`, `internal/tui/anim/`, `internal/tui/list/`,
`internal/tui/`, and `internal/tui/style/` are adapted from Crush. Direct
comparison confirms the list files are near copies with attribution headers,
`frame.go`, `completion.go` and `csync` include adaptations, and other files
are smaller adaptations or references. Crush's chat, permission, workspace
and agent packages depend on Crush's own database/agent/tools; Agentic's
room and protocol types are separate (`internal/supervisor/room.go`,
`acp.go`, `codex.go`). Crush's separate paintbrush package is not part of the
matched paths or the Agentic build.

This supports the distinction between:

- **Integrating an agent:** launching its executable and translating events or
  terminal input/output; Agentic does this.
- **Reimplementing agent functionality:** copying or rewriting model loops,
  tools, editing, permissions or LSP/MCP behavior; Agentic does not do this
  for Crush's coding-agent core.
- **Providing an alternative coding agent:** offering a complete coding agent
  directly; Agentic does not provide that runtime.
- **Providing an environment for multiple agents:** ownership of processes,
  sessions, coordination and dashboards around agents; Agentic does this.

The distinction is supported by the architecture, but it does not erase the
UI/frontend overlap and does not conclusively establish that a future
commercial product would be outside FSL Competing Use.

## Interoperability and coexistence verification

### Verified

- **Agents remain independent executables.** Discovery uses `exec.LookPath`
  and file checks without executing candidates
  (`internal/discovery/discovery.go`). Launch uses
  `exec.Command(p.Executable, args...)` with the agent's own executable path
  (`internal/supervisor/supervisor.go`, `launch`). Nothing is auto-installed
  or wrapped by a modified binary. Custom agents use the same path and
  explicit argv parsing without a shell (`internal/adapters/custom.go`).
- **Crush remains independently usable.** Agentic does not bundle or import
  Crush as a library or binary. A user can run `crush` directly, run it inside
  Agentic as PTY, or run it alongside other agents in separate sessions or
  rooms. Removing Agentic does not remove or alter the user's Crush
  installation; removing Crush only makes that optional integration
  unavailable.
- **Native CLI interaction is preserved in PTY mode.** PTY sessions run the
  real CLI in a pseudo-terminal and maintain a CVT terminal grid
  (`supervisor.go`, `terminal.go`). The dashboard sends keys, paste, mouse,
  scroll and resize events to the CLI, supports alternate screens and
  forwards the CLI's own dialogs and approval UI. Agentic does not parse raw
  terminal text into structured approvals or replace the CLI's login. The
  launch environment appends `AGENTIC_SESSION_ID`, `AGENTIC_AGENT_ID`,
  `TERM` and `COLORTERM`; it inherits the user's environment and working
  directory.
- **ACP and RPC use protocol interfaces.** ACP v1 over stdio advertises empty
  `clientCapabilities` so filesystem and terminal execution remain with the
  selected agent (`internal/supervisor/acp.go`; `initialize` in `codex.go`);
  it uses `session/new`, `session/load`, `session/set_config_option`,
  `session/prompt`, `session/update` and one-shot permission outcomes.
  Codex-compatible RPC uses app-server JSON-RPC (`initialize`, `turn/start`,
  `turn/interrupt`) and reuses the same process boundary. Structured modes
  are genuinely different interfaces, not emulation of Crush's internals.
- **Users are not required to migrate.** Existing private sessions, agent
  login flows, model selectors and local CLI configuration remain with the
  agents. Agentic's own settings and metadata live separately
  (`internal/config`, `internal/store`, `internal/xdg`). No step requires
  replacing an agent with Agentic.

### Limits and intended behavior

- Structured ACP/RPC selection presents Agentic's own conversation UI instead
  of the CLI's native screen. Native PTY mode remains available for CLIs that
  need their full interactive interface, including authentication and
  unsupported requests. This is a presentation choice, not a change to the
  upstream executable.
- Utility inference is a separate HTTP request for draft enhancement, titles
  or session-ID extraction; it never starts an agent turn or coding tools.
  It can disclose the draft/prompt text to the configured provider and is
  configurable (`internal/utility`, `/settings`). Users who need strict
  isolation can disable it.
- Features that intentionally create project files or repository changes
  (`/prompt`, `/insert`, `/instructions`, `/rtk`, `/git`, `/worktree`) use
  previews, confirmations or explicit commands. They can still affect files
  visible to other agents and Git; their behavior is documented in the
  README and `docs/git.md`.
- Compatibility with a vendor CLI depends on that CLI's version and
  authentication. Repository tests use fixtures and mocks; the integration
  catalogue states that no upstream CLI was live-tested in that verification
  pass. Treat protocol interoperability as implemented and tested at the
  adapter boundary, not as a live guarantee for every upstream release.

## Software provenance

The only repository in the local reference directory was
[Crush at 46995314c5553e96f72e73a48e8d2ab1cc8feb34](https://github.com/charmbracelet/crush/tree/46995314c5553e96f72e73a48e8d2ab1cc8feb34).
Its working tree was clean. The supplied license matched that revision's
[LICENSE.md](https://github.com/charmbracelet/crush/blob/46995314c5553e96f72e73a48e8d2ab1cc8feb34/LICENSE.md)
byte for byte. The [archival copy](../third_party/crush/LICENSE.md) has SHA-256
`3faa5d4f3a51f07e4963b993f27af4b9344d7c509fa20aa856dd878788ba5f18`.
The root [LICENSE](../LICENSE) adds an Agentic notice for original
contributions. It retains the upstream grants, including Kujtim Hoxha's
separate MIT text. The dates in that notice identify credited work.

Comparison of Go sources and existing attribution comments identified
11 directly reused or adapted files. The four list files retain upstream
bodies with attribution headers, while the other seven include near copies
and extracted routines. All 11 carry an attribution header naming Charm
Crush, Charmbracelet copyright 2025-2026, and FSL-1.1-MIT. Direct diff against
the pinned paths shows each list file differs only by its two-line
attribution header; added/removed-line counts including headers are 4 for
`anim.go`, 8 for `grad.go`, 9 for `clock.go`, 30 for `completion.go`, 44 for
`slices.go`, 137 for `maps.go` and 260 for `frame.go`.
[NOTICE](../NOTICE) maps the paths and records additional implementation
references. The direct reuse entered the pre-rewrite history in `c65fe46`
and `538648f` and is present in the current rewritten history in `b97218d`
and `0fc21a6`. No additional Crush-derived file was found in the current
tree; `go.mod` and `go version -m` contain no Crush module. Crush's separately
MIT-licensed paintbrush package (Jordan Ella) is outside the matched paths
and the build. No other copied reference repository was identified. Source
comparison cannot establish independent authorship of every line.

### History rewrite and earlier claims

Current `master` is 309 commits at `6fb19de` (2026-12-16); the earlier audit
baseline was `73b51d7` (307 commits). All 309 reachable commits use
`golune <wizard@cuck.stream>` as author and committer. The local object
database contains 618 commits: 309 reachable and 309 unreachable. Of the
unreachable commits, 307 have the same tree as a reachable commit; the other
two (`ea26d8d1...`, `f54821a7...`) are pre-rewrite commits with unique trees.
The pre-rewrite initial object `25c86e1` has the same tree and timestamp
`2026-12-14T18:30:04Z` as current initial `dc5ee03`, but author/committer
`Agentic <agentic@local>`. Pre-rewrite head `e06763a` has the same tree as
current `7abdb84`, but `Agentic <agentic@local>` metadata; it is not an
ancestor of `HEAD`. A local history rewrite changed author/committer metadata
and removed attribution trailers: 17 unreachable commits contain both
`Generated with Codebuff` and `Co-Authored-By: Codebuff` trailers; two other
unreachable commit messages mention the Codebuff integration without
trailers. None of the 309 reachable commits contains either trailer (two
reachable commit messages mention the Codebuff integration). It did not
change the 307 matched source trees.
`git tag -l` is empty; only `master` exists locally; reflogs record pushes of
`73b51d7`, `34fa698` and `6fb19de` to `origin/master`
(`git@github.com:golune/agentic.git`).

The current initial commit contains the original MIT wording, which
incorrectly described Crush as MIT-only and omitted the later FSL notice.
The pre-rewrite objects and reflog remain in the local repository; old
commits and clones may still contain the earlier MIT wording and notices.
Existing documentation previously said that no historical commits had been
rewritten; that statement is corrected here.

This correction does not rescind valid earlier MIT grants for independently
owned code from the MIT-era versions, nor does relabeling history cure any
notice or authority issue in previously distributed copies. Before public
release, confirm contributor authority to offer original contributions under
FSL, check past recipients and published copies, and provide corrected
notices if needed. Older Git trees, including dangling objects and
pre-rewrite history, still contain the old claims. Review whether
distributing those revisions requires additional notices or permission. Do
not rewrite history again to hide the earlier notices; document the
correction.

Crush [adopted FSL in 2025](https://github.com/charmbracelet/crush/commit/2562b0dc79221a85c5e637d0a003a2b3ba656644)
and [updated its notice in 2026](https://github.com/charmbracelet/crush/commit/8c9eb4718f0767549a13b895e61cd6b7882d7128).
The checked-out revision is dated 2026-12-12 and carries a local `nightly`
tag; neither the commit timestamp nor a moving tag proves its first public
availability date. The two-year clock runs per version from its licensor's
availability date. For example, **if** that exact Crush version was first made
available on 2026-12-12, its additional MIT grant would take effect on
2028-12-12; that date is an illustration, not a verified fact. Record
evidence of each actual release, including the first public Agentic version.
Do not use the root license edit, a fork date, a local commit date or one
blanket conversion date. No public Agentic release date is established by the
local history alone.

### Version-by-version licensing chronology

- **Original Agentic code under MIT wording (2026-12-14 18:30Z through
  23:36Z).** Commits `dc5ee03` through the parent of `240efd3` comprise 23
  reachable commits. Their `LICENSE` was MIT-only and named "Agentic
  Contributors"; the initial commit had no `NOTICE` and no FSL text. Direct
  Crush adaptation entered at `b97218d` (`c65fe46` pre-rewrite) at 18:42Z and
  continued in `0fc21a6` (`538648f`) at 19:23Z while the MIT wording still
  described Crush as MIT-licensed. That description was incorrect for
  Crush's FSL-covered material. Original code from these versions may remain
  available under MIT to recipients who obtained it under that grant,
  subject to the unresolved authority question; the grant does not override
  upstream terms for Crush-derived files.
- **FSL from `240efd3` (2026-12-14 23:36Z).** `240efd3` restored the pinned
  FSL-1.1-MIT text, retained Charmbracelet's notice and Kujtim Hoxha's MIT
  notice, and added `NOTICE`; `e814af6` (2026-12-15 16:15Z) added fetch's ISC
authorization and attribution. All later reachable versions, including
  current `6fb19de`, carry that FSL notice, the pinned Crush license, fetch
  ISC, and the third-party bundle. Documentation/legal commits `73b51d7`,
  `34fa698` and `6fb19de` followed the source work without changing source
  code.
- **Crush-derived material.** The 11 reused/adapted files remain governed by
  Charmbracelet's FSL-1.1-MIT and, where applicable, Kujtim Hoxha's separate
  MIT notice. Agentic's earlier MIT label did not relicense them. Each Crush
  version has its own two-year future MIT date from the upstream licensor's
  first availability date; that date is not established by the pinned commit
  date or `nightly` tag.
- **Separately licensed material.** Kujtim Hoxha's credited material is MIT;
  fetch is ISC; the linked Go modules have their own permissive licenses;
  Unicode data, Liberation Mono and supplemental notices retain their terms;
  character depictions are governed separately by [ARTWORK.md](../ARTWORK.md).
  The future software MIT grant does not expand those rights.
- **Historical distribution status.** No Agentic release, tag or verified
  first public availability date exists in repository records. The reflog
  records pushes, but public visibility, recipient copies and old release
  archives are not verifiable locally. Old pre-rewrite objects and forks
  could preserve the MIT-era notices; corrective notices should accompany
  any redistribution of those revisions. No retroactive date is invented
  here.

## Components and binaries

`go mod verify` passed and a clean production build succeeded with Go
1.27.3, Linux amd64 and CGO disabled. `go version -m` reports 43 dependency
modules; `go list -m all` reports 73 modules in the broader graph, of which 30
are not in the binary. The exact linked inventory is in [NOTICE](../NOTICE), and the
[license bundle](../THIRD_PARTY_NOTICES.txt) contains their license files,
Go terms, the modernc/SQLite notices and supplemental notices. The previous
audit undercounted this build at 36 modules: it omitted seven linked modules
(`github.com/dustin/go-humanize`, `github.com/google/uuid`,
`github.com/remyoudompheng/bigfft`, `modernc.org/libc`,
`modernc.org/mathutil`, `modernc.org/memory`, `modernc.org/sqlite`) and
listed `golang.org/x/sync` as v0.22.0 while the build uses v0.24.0. Those
records are corrected here and in NOTICE and THIRD_PARTY_NOTICES.txt.
The review covered the module cache, build metadata, selected Go and
assembly files, embedded assets, PNG chunks and dependency documentation.
Recheck if vendoring or changing targets.

- Carry permissive copyright, permission and disclaimer texts with releases.
  Keep the Go patent grants, Unicode notices, the font's OFL and applicable
  non-endorsement conditions. No third-party component is relicensed by
  the root grant. `golang.org/x/sync` v0.24.0 LICENSE and PATENTS are
  byte-identical to the previously retained texts; the version labels are
  corrected in the bundle.
- [CVT v1.0.0](https://github.com/charmbracelet/cvt/tree/dc8a47660f0521d839f9c19921797ea61a0efe17)
  was verified from the pinned module cache (`go mod download -json` origin
  hash `dc8a47660f0521d839f9c19921797ea61a0efe17`). Its own files are an
  Apache-2.0 LICENSE and a NOTICE copyright 2026 Charmbracelet, Inc.; its
  README line 119 hyperlinks the Crush LICENSE.md instead. The discrepancy
  is an upstream README link error, not an alternative CVT license; the
  authoritative files govern. Agentic carries both the Apache-2.0 LICENSE
  and NOTICE in THIRD_PARTY_NOTICES.txt and does not modify CVT. No upstream
  confirmation was requested; record the README link issue for a future
  upstream query.
- [Chroma](https://github.com/alecthomas/chroma/tree/v2.14.0) credits
  Pygments conversions and includes Liberation Mono in its SVG formatter.
  `go list -deps ./cmd/agentic` confirms `chroma/v2/formatters/svg` is linked,
  so the font OFL notice and reserved-font terms apply to the binary; the
  Pygments-derived styles/lexers are also linked. The bundle includes the
  source OFL text, Pygments BSD-2-Clause notice and AUTHORS. The exact
  historical Pygments import revisions are not established by Chroma
  v2.14.0 and are not claimed to have been verified. `regexp2`'s README
  confirms it is ported from the .NET Framework regular-expression engine;
  its MIT license and the Microsoft Reference Source MIT notice are
  included. Unicode License v3 and the earlier Unicode notice are included
  for the linked text-segmentation, emoji and width libraries; exact Unicode
  data versions vary by module.
- The linked modernc/SQLite chain is now fully recorded:
  `modernc.org/libc` (BSD-3-Clause plus Go, musl libc, go-netdb and
  NixOS/nixpkgs third-party notices in its `LICENSE-3RD-PARTY.md`),
  `modernc.org/memory` (BSD-3-Clause plus `LICENSE-GO`, `LICENSE-MMAP-GO`
  and `LICENSE-LOGO` attribution reference), `modernc.org/mathutil`
  (BSD-3-Clause plus mersenne LICENSE), and `modernc.org/sqlite`
  (BSD-3-Clause plus SQLite 3.54.1 public-domain dedication and the
  sqlite-vec MIT text). `modernc.org/sqlite` links `lib` and `vtab`; it does
  not import the `vec` or `vfs` packages. The sqlite module's combined
  `LICENSE-3RD-PARTY.md` also lists test-only/module-graph components such as
  Apache-2.0 `google/pprof` and MPL-2.0 `hashicorp/golang-lru`; those are not
  in `go version -m` and are not runtime components of this binary, so their
  texts are not part of the runtime bundle. The required linked texts are in
  THIRD_PARTY_NOTICES.txt.
- The Go 1.27.3 LICENSE, PATENTS and selected runtime/math source notices
  remain in THIRD_PARTY_NOTICES.txt; no new Go source notice was identified
  for this build.
- The production build uses terminal glyphs. No voicebank,
  soundtrack, game footage, standalone font file or agent executable is
  shipped in the Git tree. Runtime dependencies can carry their own data.

## Visual rights review

[ARTWORK.md](../ARTWORK.md) separates the depicted characters from the
software license. The repository is maintained as an individual project with
remote `golune/agentic`; the stated current distribution is free of charge,
without a paid product, hosted service or commercial offering. On that
factual basis, the individual fan-work provisions below are relevant;
recheck if distribution moves to an organization or involves compensation,
sponsorship, promotion or paid distribution.

The procedural artwork is implemented in [internal/theme](../internal/theme)
and displayed by [the half-block renderer](../internal/tui/idol.go).
The character guidelines do not confer rights to any separate creative
expression owned by other artists. The compliance position for each
character is stated by article in [ARTWORK.md](../ARTWORK.md); the table below
records the assessment and remaining checks.

| Artwork and implementation | Rights assessment and next check |
|---|---|
| Hatsune Miku (`miku.go`), Rin and Len (`kagamine.go`) | The authoritative Japanese [PCL](https://piapro.jp/license/pcl) (established 2009-06-04), articles 3–4, permits creators to make and distribute their own qualifying fan works without commercial purpose and without consideration of any kind, bars sublicensing character rights, and limits application to the embedded character element. The [current Crypton character guidelines](https://piapro.jp/license/character_guideline) (text dated 2026-03-10) describe four PCL credit elements (PCL permission statement, PCL URL, character name, Crypton company name) and require an individual contract for corporate use, for-profit individual use including advertising/promotion, or non-commercial use beyond hobby/school-education scale. The [Crypton FAQ](https://piapro.jp/faq) says games and other programs are not restricted beyond compliance with the PCL and guidelines. Agentic's factual operation is assessed in [ARTWORK.md](../ARTWORK.md) Article 3; all four credit elements are visible in README, ARTWORK.md, NOTICE and docs/frames.md. [CC BY-NC 3.0](https://piapro.net/intl/en_for_creators.html) separately covers specified official illustrations, which Agentic does not claim to distribute or relicense. |
| Portal (`kagamine.go`) | Historical project notes recorded an unidentified third-party animated TV clip bearing an Adult Swim mark as a motion reference. No clip title, creator, URL, frame, GIF or branding asset is retained; the file scan found no GIF path or blob in any committed tree. The implementation is procedural Go code with its own geometry, colors and particles. Whether any choreography resembles protected expression in the unidentified clip cannot be verified without the clip; no permission, affiliation or endorsement is claimed. See [ARTWORK.md](../ARTWORK.md) Article 6. |
| Teto (`teto.go`) | Kasane Teto is credited to 線, 小山乃舞世 and TWINDRILL. [Character terms](https://kasaneteto.jp/guideline/character.html) adopt the PCL framework with Teto-specific amendments: non-application of PCL article 3.2(1) for paid non-commercial use; separate permission for physical figures, dolls, doll clothing and similar works regardless of price; prohibition of works markedly contrary to public order and morals; character terms covering pictures/CG/figures/cosplay/performance while sound is separate; and exclusion of commercial use (corporate use goes through Crypton's commercial desk). The terms do not expressly mention software applications, source repositories or GitHub distribution. Agentic's factual operation is assessed in [ARTWORK.md](../ARTWORK.md) Article 5; obtain rights-holder confirmation or legal review before changed or commercial use. |
| GUMI (`gumi.go`) | INTERNET Co., Ltd.'s [guideline](https://www.ssw.co.jp/products/vocal/character_guideline.html), articles 2–3, permits non-commercial publication and distribution by individuals and fan circles, and prohibits uses that materially harm the image, violate public order and morals, infringe third-party rights or mislead as to official content. Article 3 requires separate permission for commercial use and organizational use; its tangible-object/costume provision allows qualifying non-commercial individual use within the guideline without prior inquiry. The [individual/doujin use cases](https://www.ssw.co.jp/products/character_usecase/) list free internet distribution of self-made works, self-made games and apps on app stores as possible, and require prior inquiry for corporate sponsorship/promotion arrangements even by individuals. Agentic's operation is assessed in [ARTWORK.md](../ARTWORK.md) Article 4. |

The [20 captured terminal frames](frames.md) were generated from local
fixture runs with DejaVu Sans Mono. The screenshots contain rendered glyphs,
with no font files attached. All 20 PNGs were inspected structurally: each
contains only IHDR/IDAT/IEND/bKGD chunks, with no EXIF or text metadata.
Review the following paths under `docs/frames/` together with README
previews and prior Git revisions.

- Hatsune Miku appears in `home.png`, `intro.png` and `directory.png`.
- Teto appears in `teto.png` and `teto-startup.png`.
- Rin, Len or their portal appear in `rin.png`, `len.png`, `enter.png`
  and `portal.png`.
- GUMI appears in `gumi.png`, `spread.png` and `resume.png`.
- `approval.png`, `compact.png`, `conversation.png`, `native.png`,
  `palette.png`, `shared.png`, `settings.png` and `resume-compact.png` show interface or fixture data.
  Check future captures for private paths, real prompts and third-party UI.
- No separate stock logo or icon pack was identified. The wordmark,
  notes, particles and waveform are drawn in code.

**Before publication**, record the basis for relying on the published
guidelines. Separate approval is unnecessary for uses already permitted by
the applicable terms, but Agentic has not obtained permission from any
Character Owner. The current free individual non-commercial position is a
reasoned assessment under the published terms, not a legal clearance. The
portal reference clip remains unidentified; Teto's terms do not expressly
address software repositories; and any organization, sponsorship, promotion,
paid distribution or other commercial use requires fresh assessment and,
where the terms require it, prior permission from Crypton, INTERNET and the
Teto rights holders. Include editable code, compiled art, documentation, Git
history, forks and the future MIT grant in that review. Artwork restrictions
may be narrower than the software permissions; the future software grant
does not expand those rights. If clearance is unavailable, obtain permission
or prepare a separately cleared distribution with replacement art.
Selecting a neutral theme still ships the other sprites; removing screenshots
only from the latest tree leaves earlier copies reachable. Preserve the
private history pending that decision.

## Fetch artwork license review

The System theme renders its animated, gradient-colored, block-shaded 3D
distribution icon with `internal/theme/fetch.go`, adapted from
[areofyl/fetch](https://github.com/areofyl/fetch), copyright (c) 2026
areofyl. Upstream is ISC-licensed; the full ISC text and copyright notice
are retained in `LICENSE` and `third_party/fetch/LICENSE`, with provenance
in `NOTICE`. The adaptation retains attribution comments and changes only
the glue needed to render Agentic's logo strings and palette colors.

## Repository and release checks

The 2026-12-16 scan covered 175 tracked files at HEAD, 180 unique paths
across all 309 reachable and 309 unreachable commit trees, and all 818 local
blob objects (text scan; the 20 PNGs were inspected structurally). No
private-key blocks, OpenAI/GitHub/AWS token patterns, Authorization bearer
values, credential URLs or private filesystem paths were found in tracked
or historical blob text. Pattern matches were false positives: synthetic
test URLs `https://user:pass@example.com/repo.git` and
`https://user:secret@example.com/repo.git`, and the documentation example
path `/home/me/bin/local-agent`. All 20 PNGs contain only IHDR/IDAT/IEND/bKGD
chunks, with no EXIF or text metadata. The ignored entries reported by
`git status --ignored --short` are `.freebuff/`, `agentic`, `agentic.json` and
`references/`;
`git ls-files -ci --exclude-standard` is empty. No tags or release archives
exist. These checks cannot prove the absence of every secret and do not
cover ignored local files or unfetched remote branches. Package only
explicit release inputs and avoid archiving the working directory.

1. **Repository identity, historical module path and reported agent identity incident.**
   - **Original discrepancy.** The configured remote is
     `git@github.com:golune/agentic.git`, and reachable history is authored by
     `golune`, while `go.mod` declared `github.com/kilocode/agentic` from the
     initial commit `dc5ee03` through pre-correction HEAD `6fb19de`. The 70
     Go files under `cmd/` and `internal/` used 141 import lines with the
     obsolete `github.com/kilocode/agentic/...` prefix, and build metadata
     reported `github.com/kilocode/agentic/cmd/agentic`. That module path did
     not establish ownership of or affiliation with Kilo AI or KiloCode.
   - **Correction.** On 2026-12-16, `go.mod` was changed to
     `module github.com/golune/agentic`, and all 70 affected Go files (141
     import lines) were updated to `github.com/golune/agentic/...`. `go mod
     tidy` and verification showed no unintended dependency-version changes.
     `go version -m` now reports path
     `github.com/golune/agentic/cmd/agentic`. The correction was made in the
     working tree; the pre-correction HEAD was `6fb19de`, and no new commit
     hash had been assigned when this record was written. The canonical
     repository is `https://github.com/golune/agentic` and the canonical Go
     module is `github.com/golune/agentic`. README installation instructions
     now reference that module path, and root `AGENTS.md` records the
     authoritative identity for future agents.
   - **Reported identity incident.** The maintainer reports that a coding
     agent operating within Agentic adopted a Kilo AI/KiloCode project
     identity even though the actual repository was `golune/agentic` and no
     explicit instruction directed it to work on KiloCode. No tracked agent
     logs, prompts or session metadata documenting the incident were found.
     No root-level agent instruction files appear in the tracked history
     before `AGENTS.md`. Tracked code contains no default prompt identifying
     Agentic as a Kilo AI or KiloCode project; the local ignored
     `agentic.json` has no `global_prompt`. Agentic's utility requests pass
     the working directory in a JSON `project` field, and room prompts do not
     name KiloCode.
   - **Assessment.** Verified facts: the obsolete
     `github.com/kilocode/agentic` module path and imports were visible in the
     repository and build metadata from the initial commit until this
     correction; the remote and project identity were Agentic/`golune`; and
     no explicit Kilo identity instruction exists in tracked files. A stale
     module path is a plausible contributing factor because coding agents
     commonly inspect `go.mod` and module metadata, but the available evidence
     does not prove it caused the confusion. Other plausible unverified
     factors include model prior or confabulation, stale workspace or
     provider context, or confusion with the separate Kilo Code and Kilo
     Gateway integrations. The maintainer's account is recorded as the report
     of the incident, not independently verified from logs. The incident is
     not evidence that Kilo AI, KiloCode, Freebuff, DeepSeek or any provider
     attempted to misidentify the project. It establishes no ownership,
     affiliation, endorsement, sponsorship or partnership between Agentic and
     Kilo AI or KiloCode.
   - **Legitimate Kilo references.** Kilo Code remains a supported external
     CLI integration (`internal/discovery/catalog.go`,
     `docs/integrations.md`, RTK support, `.kilocode`/`.kilo` ignore entries
     and tests), and Kilo Gateway remains a model-provider option in
     `internal/utility` and documentation. Those third-party integration
     references are preserved and do not make Agentic a Kilo AI or KiloCode
     product. The historical `kilocode/agentic` path remains only as a
     documented historical fact and as the warning in `AGENTS.md` against
     treating it as identity evidence.
2. **History and release scan.** The local scan above found no secrets or
   private paths in tracked or committed object text, but verify the actual
   release archive and `git status` again before packaging. Record the first
   public availability date of each Crush and Agentic version; no such dates
   or Git tags were found locally, though reflogs show pushes to
   `origin/master`.
3. **Dependencies and notices.** `go mod verify` passed; a clean production
   build succeeded; `go version -m` matches the 43-module inventory in
   NOTICE and the texts in THIRD_PARTY_NOTICES.txt. Re-run these checks after
   any dependency change. The modernc/libc/sqlite and supplemental notices
   are now included; the exact historical Pygments import revisions and CVT
   README hyperlink issue remain upstream verification items, not
   redistributable-license failures.
4. **Required files.** Include LICENSE, NOTICE, third_party/crush/LICENSE.md,
   third_party/fetch/LICENSE and THIRD_PARTY_NOTICES.txt in source and binary
   packages. Include ARTWORK.md with the artwork, and carry the character
   credits visibly in README and screenshot pages. Record the release date
   and rights decisions.
5. **Unresolved legal and authority items.** Clarify the FSL licensor legal
   identity for original Agentic contributions and confirm contributor
   authority; document how future external contributions are licensed and
   attributed; preserve and explain historical MIT-era distributions;
   assess any future commercial, sponsored, hosted or promotional offering
   against all three Competing Use prongs and the separate character terms;
   identify the portal reference clip or replace its motion if comparison
   shows copied expression; verify Teto software/repository scope; and obtain
   any character permissions required for changed use. None of these items is
   resolved merely by the README notice or this audit.
