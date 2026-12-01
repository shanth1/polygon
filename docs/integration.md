# Polygon — Integration Model

## 1. Workloads Inside Containers (Zero Lock-In)
Applications placed inside Polygon containers operate as if deployed on real Linux hardware.

### Network Discovery & Addressing
Each container receives standard environment variables at startup:
- `POLYGON_NODE_ID` (e.g., `node-1`)
- `POLYGON_NODE_IP` (e.g., `10.10.0.1`)
- `POLYGON_SUBNET` (e.g., `10.10.0.0/24`)
- `POLYGON_PEERS` (comma-separated peer IPs for simple tests; real opportunistic apps may ignore this and use L2/UDP broadcast on `10.10.0.255`)

### Transport Adaptation Strategy
Unmodified Linux software interacts with kernel interfaces rather than raw physics:
1. **IP / Ethernet (`eth0`) — Active in MVP:** `ping`, TCP, UDP, HTTP, gRPC, and broadcast protocols work out of the box through `TapAdapter`.
2. **Radio / LoRa (`/dev/ttyRADIO0`) — Future Adapter:** Polygon allocates a Linux PTY and bind-mounts it inside the container. Applications read/write raw radio frames or AT-commands to a serial device while Polygon models airtime, range, and collisions.
3. **BLE (`hci0`) — Future Adapter:** Polygon leverages Linux virtual Bluetooth (`/dev/vhci`) so standard BlueZ / BLE stacks advertise and scan peers dynamically based on proximity.

## 2. Observability & Metrics Side-Channel
Simulated network traffic (Data Plane) and diagnostic observability (Side-Channel) must never share the same path.

- **Zero-code metrics (MVP):**
  - Polygon measures all network metrics externally (packets sent/delivered/dropped, RTT/latency, active links, contact duration).
  - Container `stdout` and `stderr` are captured via Docker API and streamed directly to the UI regardless of radio connectivity.
- **Structured Application Metrics (Future Extension):**
  - Polygon may mount a dedicated Unix Domain Socket (`/run/polygon/telemetry.sock`) inside each container so applications can emit domain metrics out-of-band without polluting `eth0`.
  - An optional lightweight Node Telemetry helper can wrap this socket and degrade silently to a no-op outside Polygon.

## 3. External Project Integration (Control SDK)
External tools, test suites, or physics engines connect to Polygon from **outside** the containers via `sdk/go` over HTTP REST + WebSocket:
- Inspect simulation state and active nodes.
- Mutate simulation parameters (start/pause, range, chaos, delay, drop rate).
- Trigger diagnostic actions (such as node-to-node ping).
- Subscribe to real-time topology, packet, and log event streams.
