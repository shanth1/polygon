# SDK (External Control Client) — Agent Instructions

## Purpose
Provide a minimal, idiomatic Golang client (`sdk/go`) demonstrating how an external project or test runner connects to Polygon's HTTP + WebSocket API to control simulations, adjust parameters, trigger actions, and consume telemetry.

## Boundaries
- This SDK runs **outside** simulated containers to orchestrate Polygon.
- Workloads running **inside** containers must remain unaware of this SDK; they communicate solely through standard Linux networking interfaces.
- Keep dependencies minimal (prefer Go standard library + lightweight WebSocket client).
- Mirror the contract defined in `docs/api.md`.
- Zero comments in Go source files. Keep the API surface compact, clean, and complete.
