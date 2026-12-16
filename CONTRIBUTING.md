# Contributing to Agentic

Start from [golune/agentic](https://github.com/golune/agentic). Use Go 1.27
or newer on Linux. Build with `make build`. Keep tests independent of
personal configuration, running supervisors and provider accounts.

```sh
make fmt
make vet
AGENTIC_BIN="$PWD/agentic" go test -count=1 ./...
AGENTIC_BIN="$PWD/agentic" go test -race -count=1 ./...
```

Describe visible changes, keybindings, compatibility, and how you tested them.
For layout changes, review both compact and wide frames. Regenerate deliberate
changes with `AGENTIC_CAPTURE=1 go test ./internal/tui -run TestWorkspaceFrames -count=1`.
Keep real project paths and agent content out of captures. Test transport
changes with fixtures and state exactly which external integrations you ran.

Read [the license guide](docs/rights.md) before submitting third-party code
or assets. Retain provenance, copyright notices and license texts. Ask the
maintainer about unresolved contribution terms before submitting external
material. Never commit credentials, private logs or generated room state.
