# Polygon — MVP Scope

## Goal
Deliver a clean, minimal, working visual demonstration of Polygon running real, isolated Linux containers communicating over an emulated dynamic network, while locking in the clean hexagonal + FSD foundation for future expansion.

## In Scope (MVP)
- **Workload Environment:** 3 to 10 isolated Docker containers running generic Linux workloads (binary or bash script). No domain-specific scenarios (no dogs, rockets, or dissertation workloads).
- **Networking:** L2 `TAP` / `netns` + Go userspace virtual ether supporting real `ICMP (ping)`, `TCP`, and `UDP`. Interactive ping execution from the UI/control plane against real containers.
- **Physics & Controls:**
  - Simple 2D chaotic / random-walk mobility inside bounded space (stored as 3D `Vec3` with `Z = 0`).
  - Live runtime adjustments: play/pause/reset, mobility chaos/speed, communication range, latency, packet drop/disruption probability.
- **Configuration:** Minimal YAML stub (`configs/scenario.example.yaml`) defining basic initial values.
- **Web Interface:**
  - Viewer route (`/`) with mode selector: **2D** (active) and **3D** (visible disabled placeholder).
  - 2D visualization: node positions, coverage zones, link overlay mode showing reachability and link speed/quality, packet transfer flashes, and link drops.
  - Separate Control Panel route (`/control`) openable in an independent browser tab, synchronized with backend state.
  - Live container log viewer per selected node.
- **SDK:** Minimal external Go Control SDK (`sdk/go`) wrapping HTTP + WebSocket interaction to illustrate external project integration.

## Explicitly Out of Scope (Deferred to Roadmap)
- Browser-based Linux kernel execution (`Unkernel` / WebAssembly).
- Non-IP device adapters (`Serial/PTY` for LoRa/Radio, `/dev/vhci` for BLE, Renode/QEMU for ESP32).
- 3D rendering engine (Three.js / Godot / Bevy).
- 3D terrain, obstacles, raycasting, OSM/GeoTIFF map imports.
- gRPC / Protobuf control API.
- eBPF / XDP data plane acceleration.
- Virtual / scaled simulation time.
- Prometheus / Grafana / Parquet analytics pipelines.
