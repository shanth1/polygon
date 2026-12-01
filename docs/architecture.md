# Polygon — System Architecture

## Overview
Polygon is a decoupled network emulation platform composed of three independent subsystems:

1. **Core (`core/`)** — Hexagonal Golang engine managing Docker containers, Linux network namespaces, virtual radio ether, spatial mobility, and telemetry streaming.
2. **Web (`web/`)** — FSD React + TypeScript application exposing a pluggable simulation visualizer (`2D` active, `3D` placeholder) and a standalone Control Panel page.
3. **SDK (`sdk/`)** — Minimal external Go client for programmatic control and telemetry consumption over HTTP + WebSocket.

## High-Level Data Flow

```text
+---------------------------------------------------------------+
|                         Polygon Core (Go)                     |
|                                                               |
|  [MobilityModel] --> [Engine / 3D World] <-- [Propagation]    |
|                              |                                |
|                              v                                |
|  [Docker Containers] <===> [MediumAdapter (L2 TAP)]           |
|   (unmodified Linux         |                                 |
|    binaries/scripts)        v                                 |
|                      [Userspace Ether]                        |
|                              |                                |
|                              v                                |
|                    [HTTP REST + WS Hub]                       |
+------------------------------|--------------------------------+
                               |
              +----------------+----------------+
              v                                 v
      [Web UI (FSD)]                     [External SDK (Go)]
   - /viewer (2D / 3D stub)            - Simulation control
   - /control (separate tab)           - Live event stream
```

## Core Design Principles

### 1. Transparent L2 Virtual Ether (Userspace Go)
- Containers run with `--network=none`.
- Polygon injects a virtual L2 interface (`TAP` / `veth`) into each container's `netns` and assigns predictable subnet IPs.
- All raw Ethernet frames flow through Polygon's Go userspace `Ether`, which evaluates reachability, latency, throughput/speed, and packet drop per sender-receiver pair.
- Operating at L2 enables ARP, ICMP (`ping`), TCP, UDP, and broadcast discovery natively without touching application code.
- Userspace forwarding is chosen deliberately over eBPF/XDP for MVP simplicity, clean broadcast cloning per neighbor, and future wireless collision/half-duplex modeling.

### 2. Extensible Medium Ports (Future-Proofing)
The domain `Ether` processes medium-agnostic frames (`SenderID`, `MediumType`, `Payload`, `Meta`). Hardware-specific Linux transports live strictly behind `MediumAdapter`:
- **MVP:** `TapAdapter` (`eth0` — IP/ICMP/TCP/UDP).
- **Future:** `SerialAdapter` (Linux PTY mounted as `/dev/ttyRADIO0` — raw LoRa/RF modems).
- **Future:** `BleHciAdapter` (Linux `/dev/vhci` — native BlueZ/BLE advertising & scanning).

### 3. 3D-Ready World, Pluggable Visualizers
- Coordinates are always 3D (`Vec3{X, Y, Z}`) in `core/`.
- In 2D mode, `Z = 0` and the frontend renders through an isolated 2D viewport widget.
- Adding a 3D renderer (Three.js / Godot / Bevy) requires zero changes to `core/`.

### 4. Clean Separation of Control & Telemetry
- Control commands (start, pause, update chaos/range/delay/drop, trigger ping) go through HTTP REST.
- Real-time world snapshots, packet flashes, link states, and container logs stream over WebSocket.
- Protocol Buffers / gRPC are intentionally deferred until high-frequency external physics control is introduced.
