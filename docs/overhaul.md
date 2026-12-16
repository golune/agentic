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
- [ ] Matte surfaces, identity, dashboards and motion
- [ ] Event presentation and timestamps
- [ ] Room navigation, targeting and PTY return
- [ ] Local protocol, instructions and lifecycle
- [ ] Documentation and attribution review
- [ ] Performance comparison, visual review and validation
