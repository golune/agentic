# Agent integrations

Agentic separates **Built-in agents** from **Custom agents** everywhere an
integration is listed, selected, inspected or persisted. Built-ins ship in the
central catalogue in `internal/discovery/catalog.go`; custom integrations are
registered by the user through `/agent add` and stored in `agentic.json` under
`custom_agents`.

## Verification status

The columns below are deliberately separate:

