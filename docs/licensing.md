# Publication, licensing and interoperability audit

Reviewed 2026-12-15 against Agentic HEAD `73b51d7`, the current working tree,
the implementation in `cmd/` and `internal/`, and the local Crush revision in
`references/crush` at `46995314c5553e96f72e73a48e8d2ab1cc8feb34`. This document
is a provenance and compliance review. It is not a legal opinion, does not
amend or interpret any license, and does not create rights or warranties.
**Review remaining third-party rights and unresolved questions before
release.** No permissions were requested externally.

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
`internal/db`, `internal/lsp` or `internal/mcp`. It does not implement an LLM
conversation/tool loop, file-editing tools, a model-provider runtime for
coding turns, LSP/MCP clients, or a repository index. Its only direct model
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
contributions under the FSL is not otherwise specified. This ambiguity should
be clarified in the project's licensing records before public release.
Contributor authority to offer original contributions under FSL should also
be confirmed rather than inferred.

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
and extracted routines. [NOTICE](../NOTICE) maps the paths and records
additional implementation references. The direct reuse entered the
pre-rewrite history in `c65fe46` and `538648f` and is present in the current
rewritten history in `b97218d` and `0fc21a6`. Crush's separately
MIT-licensed paintbrush package (Jordan Ella) is outside the matched paths
and the build. No other copied reference repository was identified. Source
comparison cannot establish independent authorship of every line.

### History rewrite and earlier claims

Current `master` is 307 commits at `73b51d7` (2026-12-15). The current initial
commit `dc5ee03` and all current branch commits use
`golune <wizard@cuck.stream>`. The current initial commit contains the
original MIT wording, which incorrectly described Crush as MIT-only and
omitted the later FSL notice. The pre-rewrite initial object `25c86e1` has
the same tree and timestamp but author `Agentic <agentic@local>`; pre-rewrite
objects `b6340e7` and `e06763a` are not ancestors of current `HEAD` and remain
available in the local object database/reflog. A local history rewrite changed
author/committer metadata and removed agent attribution trailers; it did not
change the code trees. Old commits and clones may still contain the earlier
MIT wording and notices. Existing documentation previously said that no
historical commits had been rewritten; that statement is corrected here.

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

## Components and binaries

The Linux amd64 build with Go 1.27.3 and CGO disabled reports 36 dependency
modules. The module list and exact versions are in [NOTICE](../NOTICE).
The [license bundle](../THIRD_PARTY_NOTICES.txt) contains their license
files and shipped notices, Go terms and supplemental notices from source
headers. The review covered the module cache, build metadata, selected
Go and assembly files, embedded assets and dependency documentation.
Modules appearing only in the broader module graph were not treated as
distributed runtime components. Recheck if vendoring or changing targets.

- Carry permissive copyright, permission and disclaimer texts with releases.
  Keep the Go patent grants, Unicode notices, the font's OFL and applicable
  non-endorsement conditions. No third-party component is relicensed by
  the root grant.
- [CVT v1.0.0](https://github.com/charmbracelet/cvt/tree/dc8a47660f0521d839f9c19921797ea61a0efe17)
  ships an Apache-2.0 LICENSE and a matching NOTICE. Its README license
  hyperlink points to Crush instead. The inventory follows CVT's own
  files. Confirm that discrepancy with upstream before release, carry
  both files' contents and mark any future modifications to CVT.
- [Chroma](https://github.com/alecthomas/chroma/tree/v2.14.0) credits
  Pygments conversions and includes Liberation Mono in its SVG formatter.
  The OFL text and reserved names come from that source. The license
  bundle also includes supplemental Pygments and Microsoft notices for
  Chroma and regexp2. Exact historical source imports were not identified.
  Confirm these if distributing the upstream sources or modified copies.
- The production build uses terminal glyphs. No voicebank,
  soundtrack, game footage, standalone font file or agent executable is
  shipped in the Git tree. Runtime dependencies can carry their own data.

## Visual rights review

[ARTWORK.md](../ARTWORK.md) separates the depicted characters from the
software license. The maintainer plans to publish as an individual
on GitHub, free of charge and without a commercial offering. On that basis,
the individual fan-work provisions below are relevant. Recheck if distribution
moves to an organization or involves compensation, sponsorship or promotion.

The procedural artwork is implemented in [internal/theme](../internal/theme)
and displayed by [the half-block renderer](../internal/tui/idol.go).
The character guidelines do not confer rights to any separate creative
expression owned by other artists. The compliance position for each
character is stated by article in [ARTWORK.md](../ARTWORK.md); the table below
records the assessment and remaining checks.

| Artwork and implementation | Rights assessment and next check |
|---|---|
| Hatsune Miku (`miku.go`), Rin and Len (`kagamine.go`) | The [PCL](https://piapro.jp/license/pcl), articles 3–4, permits creators to distribute their own qualifying fan works without charge or commercial purpose, bars sublicensing the character rights, and limits application to the embedded character element. Agentic's operation is assessed against each condition in [ARTWORK.md](../ARTWORK.md) Article 3, including credit display under article 3.3, third-party rights, reputation and public order. Follow the [credit guidance](https://piapro.jp/license/character_guideline). [CC BY-NC 3.0](https://piapro.net/intl/en_for_creators.html) separately covers specified official illustrations, which Agentic does not claim to distribute or relicense. |
| Portal (`kagamine.go`) | A third-party animated TV clip bearing an Adult Swim mark informed the vortex motion. The terminal spiral uses original geometry and colors. Verify provenance and any protected expression in the choreography. No rights in the clip or branding have been established, and no affiliation or endorsement is claimed. |
| Teto (`teto.go`) | Kasane Teto is credited to 線, 小山乃舞世 and TWINDRILL. [Character terms](https://kasaneteto.jp/guideline/character.html) adopt the PCL framework with Teto-specific amendments, including non-application of PCL article 3.2(1) for paid non-commercial use, separate permission for physical figures, dolls and similar works, a prohibition on works markedly contrary to public order and morals, separation of audio terms and exclusion of commercial use. Agentic's operation is assessed in [ARTWORK.md](../ARTWORK.md) Article 5. Check how the terms apply to software and any separate rights of other artists. |
| GUMI (`gumi.go`) | INTERNET Co., Ltd.'s [guidelines](https://www.ssw.co.jp/products/vocal/character_guideline.html), articles 2–3, permit non-commercial publication and distribution by individuals and fan circles only, and prohibit uses that materially harm the image, violate public order and morals or infringe third-party rights. Its [examples](https://ssw.co.jp/products/character_usecase/) include fan art, free online works and apps. Companies, other organizations, tangible items and commercial uses including promotion require separate prior permission. Agentic's operation is assessed in [ARTWORK.md](../ARTWORK.md) Article 4. |

The [20 captured terminal frames](frames.md) were generated from local
fixture runs with DejaVu Sans Mono. The screenshots contain rendered
glyphs, with no font files attached. Review the following paths under
`docs/frames/` together with README previews and prior Git revisions.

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
guidelines. Separate approval is unnecessary for uses already permitted
by the applicable terms. Identify any protected material actually reused
from third-party references and verify its permission separately.
Include editable code, compiled art, documentation, Git history, forks
and the future MIT grant in that review. Artwork restrictions may be narrower than the software permissions.
The future software grant does not expand those rights. If clearance is
unavailable, obtain permission or prepare a separately cleared distribution
with replacement art. Selecting a neutral theme still ships the other
sprites. Removing screenshots only from the latest tree leaves earlier
copies reachable. Preserve the private history pending that decision.

## Fetch artwork license review

The System theme renders its animated, gradient-colored, block-shaded 3D
distribution icon with `internal/theme/fetch.go`, adapted from
[areofyl/fetch](https://github.com/areofyl/fetch), copyright (c) 2026
areofyl. Upstream is ISC-licensed; the full ISC text and copyright notice
are retained in `LICENSE` and `third_party/fetch/LICENSE`, with provenance
in `NOTICE`. The adaptation retains attribution comments and changes only
the glue needed to render Agentic's logo strings and palette colors.

## Repository and release checks

A path and pattern scan of 182 reachable blobs through the pre-rewrite
object `b6340e7` found no tracked local reference tree, session store or
obvious matching API secrets, private keys or credential URLs. The PNGs were
checked for embedded metadata. These checks cannot exclude every secret and
did not cover the rewritten history, later Git commits or uncommitted files.
The ignored local configuration, executable and agent state still exist on
disk. Package only explicit release inputs. Avoid archiving the working
directory.

1. **Repository identity.** The configured remote is
   `git@github.com:golune/agentic.git`, while `go.mod` still declares
   `github.com/kilocode/agentic`. Verify repository and module ownership
   before publishing this as the public install path or accepting
   contributions; the earlier statement that no remote was configured is
   no longer current.
2. **History and release scan.** Check `git status --ignored --short`,
   `git ls-files -ci --exclude-standard` and the actual release archive.
   Scan all intended branches, tags, reflogs, dangling/pre-rewrite objects
   and author metadata, including old MIT-era trees, before publishing.
   Record the first public availability date of each Crush and Agentic
   version.
3. **Dependencies and notices.** Run `go mod verify`, rebuild, and compare
   `go version -m ./agentic` with NOTICE. Refresh the texts from every
   changed module's LICENSE, COPYING, NOTICE, PATENTS and embedded notices.
   Review new dependencies individually. Resolve the CVT license-link
   discrepancy and confirm Chroma/Pygments/Unicode notices before release.
4. **Required files.** Include LICENSE, NOTICE, third_party/crush/LICENSE.md,
   third_party/fetch/LICENSE and THIRD_PARTY_NOTICES.txt in source and binary
   packages. Include ARTWORK.md with the artwork. Record the release date and
   rights decisions.
5. **Unresolved legal and authority items.** Clarify the FSL licensor
   identity for original Agentic contributions; confirm contributor
   authority; assess any future commercial, sponsored, hosted or promotional
   offering against all three Competing Use prongs; preserve and explain
   historical MIT-era distributions; verify the portal reference provenance;
   and obtain any character permissions that the applicable terms require.
   None of these items is resolved merely by the README notice.
