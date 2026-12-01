# Polygon — Agent Instructions

## Communication & Language
- Always communicate with the user in **Russian**.
- Keep all source code, identifiers, commit messages, and technical documentation in **English**.
- Exception: everything inside `roadmap/` is written in **Russian**.

## Project Identity
Polygon is a modular network emulation platform for distributed and opportunistic networks. Real, unmodified Linux binaries and scripts run inside isolated containers while Polygon dynamically controls topology, mobility, and radio-medium constraints underneath them.

## Engineering Discipline (Non-Negotiable)
1. **Think deeply before editing.** Analyze architecture, edge cases, and impact thoroughly before writing any line of code. Treat every addition or modification with maximum responsibility.
2. **Minimalism over volume.** Write the smallest complete, clean, production-grade implementation required. Never generate bloated boilerplate, dead code, or speculative abstractions.
3. **Zero comments in source code.** Do not write inline comments, block comments, or boilerplate docstrings in code or config files. Code must be self-documenting through clear naming, small focused functions, and clean structure.
4. **Strict architectural isolation.** Respect module boundaries and dependency directions defined in subsystem `AGENTS.md` files:
   - `core/`: Hexagonal Architecture (Ports & Adapters) in Golang.
   - `web/`: Feature-Sliced Design (FSD) in React + TypeScript + Vite.
   - `sdk/`: Minimal external control client in Golang.
5. **Confirm non-trivial changes.** When requirements are ambiguous or an architectural trade-off exists, propose the minimal option clearly and validate before implementing.

## Repository Map & Context Loading
Read only the files relevant to your active task:
- `docs/architecture.md` — System topology, hexagonal core, data plane, and extension seams.
- `docs/mvp-scope.md` — Strict boundaries of what belongs in MVP vs. future stages.
- `docs/integration.md` — Container workload model, L2 TAP vs. future Serial/BLE adapters, metrics side-channel, and SDK role.
- `docs/api.md` — HTTP REST and WebSocket JSON contract.
- `core/AGENTS.md` — Go backend rules and Hexagonal layer constraints.
- `web/AGENTS.md` — Frontend rules and FSD layer constraints.
- `sdk/AGENTS.md` — External Go SDK rules.
- `examples/AGENTS.md` — Demo workload container rules.
- `configs/scenario.example.yaml` — Minimal configuration placeholder.
- `roadmap/` — High-level stage roadmap in Russian (non-code).

## Local Development Runtime
- Host OS is macOS with **OrbStack** and Docker.
- Linux-specific networking primitives (`netns`, `TAP`, `veth`) cannot run natively on Darwin. The Go core that manipulates Linux network interfaces must run inside the OrbStack Linux runtime or a privileged Linux container with access to Docker and host network namespaces.

## Verification Loop (Mandatory Before Finishing Any Task)
A task is complete only after all relevant checks pass with zero warnings:
- Backend (`core/`): `go vet ./...` and `go test ./...`
- Frontend (`web/`): `npm run typecheck` and `npm run build`
- SDK (`sdk/go/`): `go vet ./...` and `go test ./...`

## Local Execution Strategy on macOS (OrbStack)
- Unit tests and `--mode=mock` run natively on macOS.
- Real container networking (`--mode=docker`) requires Linux `netns` and `/dev/net/tun` and must run inside a privileged Linux container on OrbStack (`--privileged --pid=host -v /var/run/docker.sock:/var/run/docker.sock -p 8080:8080`). Never write Darwin workarounds for Linux `TAP`/`netns`.
