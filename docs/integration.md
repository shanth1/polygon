# Polygon — Integration Model

## 1. Workloads Inside Containers (Zero Lock-In)
Applications placed inside Polygon containers operate as if deployed on real Linux hardware. Docker mode uses the image from `nodes.image`; the image must already exist in the local Docker Engine and is not pulled automatically.

Containers are created with Docker networking disabled (`network=none`). Polygon subsequently creates `eth0` inside each container network namespace. No Polygon library, agent, or API client is required inside the workload.

### Network Discovery & Addressing
Each container receives standard environment variables at startup:
- `POLYGON_NODE_ID` (e.g., `node-1`)
- `POLYGON_NODE_IP` (e.g., `10.10.0.1`)
- `POLYGON_SUBNET` (e.g., `10.10.0.0/24`)
- `POLYGON_PEERS` (comma-separated peer IPs for simple tests; real opportunistic apps may ignore this and use L2/UDP broadcast on `10.10.0.255`)

The workload process starts before TAP attachment. Applications that require networking immediately must wait for `eth0` and its configured address instead of assuming the interface exists in their entrypoint's first instruction.

A frontend node maps directly to a deterministic Docker identity: `node-3` uses container name `polygon-node-3`, hostname `node-3`, and the IP displayed in the UI. Containers also carry `io.polygon.node` and `io.polygon.ip` labels. For example, `docker exec polygon-node-3 ping -c 3 10.10.0.4` runs a real ping from `node-3` to `node-4`.

### Transport Adaptation Strategy
Unmodified Linux software interacts with kernel interfaces rather than raw physics:
1. **IP / Ethernet (`eth0`) — Active in MVP:** `ping`, TCP, UDP, HTTP, gRPC, and broadcast protocols work through `TapAdapter`. ARP and IP packets cross the userspace Ether, which applies current reachability, delay, and loss.
2. **Radio / LoRa (`/dev/ttyRADIO0`) — Future Adapter:** Polygon allocates a Linux PTY and bind-mounts it inside the container. Applications read/write raw radio frames or AT-commands to a serial device while Polygon models airtime, range, and collisions.
3. **BLE (`hci0`) — Future Adapter:** Polygon leverages Linux virtual Bluetooth (`/dev/vhci`) so standard BlueZ / BLE stacks advertise and scan peers dynamically based on proximity.

### Diagnostic Ping
The control API executes the workload image's `ping` binary in the source container through Docker Exec. Replies and RTT come from real traffic; they are not derived from `LinkState`. The demo image includes BusyBox `ping`. Custom images must provide a compatible `ping -n -c 1 -W 1 <ip>` command. Raw command output is logged as `output`; a separate `result` entry reports delivery from the command exit code, and a final `summary` reports delivered and failed counts.

## 2. Observability & Metrics Side-Channel
Simulated network traffic (Data Plane) and diagnostic observability (Side-Channel) must never share the same path.

- **Zero-code metrics (MVP):**
  - Polygon measures network events externally as Ethernet frames pass through `Ether`.
  - Container `stdout` and `stderr` are captured through Docker Logs API, demultiplexed, retained in a bounded history, and streamed to the UI regardless of radio connectivity.
  - Diagnostic Exec output is added to the source node's log as result and summary entries.
- **Structured Application Metrics (Future Extension):**
  - Polygon may mount a dedicated Unix Domain Socket (`/run/polygon/telemetry.sock`) inside each container so applications can emit domain metrics out-of-band without polluting `eth0`.
  - An optional lightweight Node Telemetry helper can wrap this socket and degrade silently to a no-op outside Polygon.

## 3. Linux Runtime Boundary
On macOS with OrbStack, Core runs inside a privileged Linux container with host PID namespace access and the Docker socket mounted. Host PID mode refers to the Linux VM hosting Docker Engine, allowing Core to resolve sibling containers as `/proc/<pid>/ns/net`. TAP setup also requires `/dev/net/tun` and network administration privileges.

This mode deliberately grants broad access to the Docker host and is intended for a trusted development environment. Mock mode remains the native macOS option without these privileges.

## 4. External Project Integration (Control SDK)
External tools, test suites, or physics engines connect to Polygon from **outside** the containers via `sdk/go` over HTTP REST + WebSocket:
- Inspect simulation state and active nodes.
- Mutate simulation parameters (start/pause, range, chaos, delay, drop rate).
- Trigger diagnostic actions (such as node-to-node ping).
- Subscribe to real-time topology, packet, and log event streams.

Pause stops mobility updates. It does not suspend workload processes or disable their network traffic.
