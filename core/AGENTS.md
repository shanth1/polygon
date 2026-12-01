# Core (Go Backend) — Agent Instructions

## Stack
- Language: Go (latest stable).
- Container runtime: Docker Engine API via official Go SDK (`--network=none`).
- Data plane (MVP): Linux L2 `TAP` / `veth` + `netns` routed through a Go userspace virtual ether.
- Control plane (MVP): HTTP REST + WebSocket (JSON).
- Configuration: YAML file parsing (`configs/scenario.example.yaml`), serialized as JSON over HTTP/WS.

## Architecture: Strict Hexagonal (Ports & Adapters)
Organize `core/` strictly by dependency direction (inner layers never import outer layers):

- `cmd/polygon/` — Composition root only (wiring adapters, reading config, graceful shutdown).
- `internal/domain/` — Pure business entities and value objects (`Node`, `Vec3`, `Frame`, `LinkState`, `RadioProfile`, `SimulationParams`, `Event`). Zero external dependencies, zero I/O.
- `internal/ports/` — Minimal interfaces owned by the domain/application:
  - `NodeRuntime` (container lifecycle, env injection, exec, log streaming)
  - `MediumAdapter` (attaching/detaching node network devices, reading/writing raw frames)
  - `MobilityModel` (updating 3D node positions per tick)
  - `PropagationModel` (evaluating link reachability, speed/bandwidth, delay, drop probability)
  - `EventSink` (broadcasting state snapshots, packet events, and node logs)
- `internal/app/` — Pure orchestration use cases (`Engine`, `Ether`, `SimulationService`). Depends only on `internal/domain` and `internal/ports`.
- `internal/adapters/` — Concrete isolated implementations:
  - `runtime/docker/` — Docker SDK implementation of `NodeRuntime`.
  - `medium/tap/` — Linux L2 TAP / `netns` implementation of `MediumAdapter`.
  - `mobility/` — Chaotic/random-walk 2D/3D movement implementations.
  - `propagation/` — Distance/range/chaos link evaluation.
  - `transport/httpws/` — HTTP REST handlers and WebSocket hub.
  - `config/yaml/` — Minimal YAML scenario loader.

## Core Invariants
- Store node coordinates internally as 3D `Vec3{X, Y, Z}` even when rendered in 2D (`Z = 0`).
- Isolate `MediumAdapter` cleanly so future `SerialAdapter` (`/dev/ttyRADIO0` PTY) and `BleHciAdapter` (`/dev/vhci`) plug into the exact same `Ether` pipeline without changing domain logic.
- Inject predictable node IP (`10.10.0.x`), `POLYGON_NODE_ID`, `POLYGON_NODE_IP`, `POLYGON_SUBNET`, and `POLYGON_PEERS` into containers.
- Zero comments in Go source files. Keep functions small, cohesive, and explicit in error handling.

## Allowed Dependencies (Strict Minimalism)
- HTTP routing: standard library `net/http` (Go 1.22+ patterns). No web frameworks (no Gin, Echo, Fiber, Chi).
- WebSocket: `github.com/coder/websocket`.
- Config: `gopkg.in/yaml.v3`.
- Containers & Linux networking: `github.com/docker/docker/client`, `github.com/vishvananda/netlink`, `github.com/vishvananda/netns`, `golang.org/x/sys/unix`.

## Runtime Modes & Linux TAP Pattern
- Support `--mode=mock` (in-memory fake nodes and packets for fast native macOS development) and `--mode=docker` (real Docker containers + Linux TAP).
- For `TapAdapter` in `--mode=docker`: lock OS thread (`runtime.LockOSThread`), enter container netns via `/proc/<pid>/ns/net`, open `/dev/net/tun` with `IFF_TAP | IFF_NO_PI` named `eth0`, assign `10.10.0.X/24` and bring link UP via `netlink`, restore host netns, and keep the open `*os.File` descriptor in Go userspace to read/write raw L2 Ethernet frames directly. Do not create Linux bridges or host `veth` pairs.
