# Agentic interface and collaboration work log

## Starting point · 2cd2d04

The Bubble Tea model multiplexes input, snapshots and clocks. Ultraviolet paints
cells, Glamour formats Markdown, and selection maps rendered rows back to bytes.
The model mixes PTY sizing with list layout. Room members currently occupy spare
rows after all sessions, so a long session list hides the entire roster. The
home screen reserves half its width for artwork and keeps ticking while idle.
The theme registry already supplies component overrides. Preserve that contract.

NOTICE maps the inherited list, frame, completion, clock, synchronization and
gradient helpers. Keep their licenses and tested low-level behavior. Replace
the header composition, idle policy, navigation and event presentation at the
Agentic layer. Keep transport code out of the view.

The detached supervisor serializes scheduling, socket requests and member
lifecycle. Private SQLite recipes and histories survive restart. Live queues,
turn tokens and approval decisions must never be replayed. Existing scheduling
already limits turns, checks workspace overlap and stages PTY prompts for review.
Add a session-local protocol record separate from private prompts, credentials
and recipes. Avoid duplicate transport implementations and polling.

## Design contract

Use near-black canvas, charcoal navigation and command surfaces, raised
selection with a leading cursor, bright bold titles, quiet secondary labels
and a one-cell gutter. Use text alongside status marks. Dim unavailable
actions, mark pending approvals and warnings in amber, failures in red and
completed results in green. Keep exact local time on the event header, leave
unknown times blank, separate events by one row except in compact mode.
Keep the composer above a single contextual key strip. Preserve source columns
through selection and scrolling. Modal pickers share a title, selectable rows
and an explicit return path. Dashboard tabs separate launch, resume and rooms.
Wide rooms add an adjacent participant rail. Narrow rooms reuse the member
picker. PTYs retain their entire inner viewport. Use short eased transitions
and stop the default clock when settled. Off and reduced motion remain static.

## Checklist

- [x] Inventory, isolation, design and baseline harness
- [x] Matte surfaces, identity, dashboards and motion
- [x] Event presentation and timestamps
- [x] Room navigation, targeting and PTY return
- [x] Local protocol, instructions and lifecycle
- [x] Documentation and attribution review
- [x] Performance comparison, visual review and validation

## Implementation

- The theme registry owns the matte palette. The view composes derived
  surfaces and status text through component overrides. The new mark connects
  one coordinator to three workers. See [captured frames](frames.md).
- The activity label draws a single changing cell on the workspace motion schedule.
  Retiring the spinner and its global cache removed two linked modules.
  Reduced motion leaves the state label steady.
- A common overview and filtered count serve workspace, integration,
  model, settings, resource and session pickers. Git retains its dedicated
  inspector. Its 15-second poll remains active only while the dashboard is open.
- Structured messages keep the timestamp of the first chunk. Older JSON
  rows read as zero and show no invented timestamp. Tool updates preserve
  their own start. The Markdown renderer is created only on formatted text.
- The participant rail shares layout coordinates with keyboard and mouse
  input. Native panes retain their original size contract. The supervisor
  selects a requested terminal after successful staging.
- The [room protocol](rooms.md) is split between internal/collab for
  publication and recovery and internal/supervisor for scheduling and
  transport. Private history stays in SQLite. The socket version is now 7.
  Finish live work and exit the previous supervisor before reusing its state.
  For a parallel trial give the new build independent XDG directories.

See the [desktop workspace record](desktop.md) for later design, transport and measurement changes.

## Session control and usage

- [x] Stable-ID actions, process termination and persistent removal
- [x] Snapshot-driven usage, context and rate-limit display
- [x] First-request naming for blank rooms and reviewed PTY requests
- [x] Grouped navigation, theme-aware terminal cells and custom artwork
- [x] Retire the old clock and record the [design history](rights.md#design-history)

The native prompt ticket belongs to a process generation. A confirmed
single-line request is queued once. The user still verifies readiness.
Keystrokes and terminal output never supply the title. SQLite history and
session metadata live in separate databases. A failed removal can leave
a stopped recipe without its transcript. Retry removal after fixing storage.
Room protocol files remain on disk for inspection. Detached descendants
outside the managed process group are beyond the supervisor's control.

## Measurements

One local comparison on Linux amd64, Intel Core i5-8365U, Go 1.27.3.
The baseline executable was built from 2cd2d04 before the UI edits.
Both binaries use CGO_ENABLED=0, -trimpath and -ldflags="-s -w".
The comparison includes the default-theme change. Timings vary with load.

| Metric | Baseline | Overhaul |
|---|---:|---:|
| Binary bytes | 23,728,288 | 23,691,424 |
| First skip hint, ms | 42.5 | 38.2 |
| Idle dashboard CPU / RSS MiB | 13.00% / 53.42 | 0.00% / 50.46 |
| Idle two-agent room CPU / RSS MiB | 0.25% / 55.23 | 0.00% / 54.21 |
| Streaming room CPU / RSS MiB | 19.99% / 57.13 | 17.74% / 57.45 |
| Single stream CPU / RSS MiB | 15.74% / 58.08 | 11.24% / 58.29 |
| Median input echo, ms | 13.23 | 13.22 |
| Median F7 attach / detach, ms | 12.69 / 13.88 | 12.97 / 13.32 |
| Cached session frame, µs | 470 | 496 |
| Allocations per frame | 1,105 | 688 |
| Session and room pair, ms | 1.69 | 1.77 |
| Room and PTY pair, ms | 1.44 | 1.25 |
| Goroutines in render benchmark | 3 | 3 |

```sh
python3 scripts/bench.py ./agentic
python3 scripts/bench.py ./agentic --attach
go test -run '^$' -bench Workspace -benchmem ./internal/tui
```

The Python harness samples four-second windows in a 96 × 24 Linux PTY,
combining dashboard and supervisor /proc counters. RSS includes shared pages
and excludes child agents. Zero means no ticks observed. The single stream
follows disbanding the room, so its sample includes retained allocations.
Twenty Unicode keystrokes measure echo. Ten F7 pairs measure real terminal
attachment using a shell fixture. The Go benchmark renders 120 × 32 snapshots
in process, excluding I/O. Its goroutine count covers the test process only.
The table keeps the first post-validation run. Cached rendering took 26 µs
longer and the session switch pair took 0.08 ms longer than the baseline.
Three additional runs with the same binary sources measured 356–363 µs
for cached frames and 1.37–1.39 ms for switches. These timings vary with
load. All four runs allocated 688 objects per frame. Compared with the
first overhaul build, the metadata and interface changes add 43 allocations
per frame. Compared with the original baseline, the current build still
saves 417 allocations per frame. Streaming RSS rose by less than 0.4 MiB.
Median input and attachment differences stayed below one millisecond.

## Validation and scope

Module verification, go vet, golangci-lint, manual page lint and SVG XML
validation passed. The normal and race suites ran with AGENTIC_BIN pointing to the stripped
binary. The Linux PTY test covers resize, shell interaction, repeated room
attachment, reviewed input, session reconnect and terminal restoration.
The simulated mixed room tests ACP, RPC and a terminal emulator in one
cycle, duplicate suppression, peer signals and cancellation. Journal tests
cover concurrent appends, corruption, restart, edited guides and path escape.
The first race run exposed an unlocked read in the PTY inference test.
It now samples the value under the hub mutex and waits outside the lock.
The test and mixed journal cases passed five repeated race runs.

No provider accounts were used. Real authenticated agents, hardware terminals,
SSH and multiplexer combinations still need testing. Logs contain bounded
metadata and cannot replay lost work. Agent cooperation and a trusted local
filesystem are assumed. Locks serialize journal writers and the scheduler
avoids workspace overlap, but unrelated processes can still edit files.
Journal publication is synchronous under the supervisor lock. A slow disk
can delay interactive updates. The clock still runs for selected animated
themes. The ASCII fallback covers the mark only. See [rights](rights.md)
for unresolved legal questions and retained upstream material.
