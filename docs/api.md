# Polygon — HTTP & WebSocket API Contract (MVP)

Base URL: `http://localhost:8080/api/v1`
WebSocket: `ws://localhost:8080/ws`

All payloads use JSON.

## HTTP Endpoints

- `GET /state` — Full snapshot of simulation status, runtime parameters, nodes, and computed links.
- `POST /simulation/start` — Start or resume mobility and packet forwarding.
- `POST /simulation/pause` — Pause simulation ticks.
- `POST /simulation/reset` — Reset node positions and runtime counters.
- `PATCH /simulation/params` — Update live runtime parameters (`chaos`, `range`, `delayMs`, `dropRate`, `bandwidthKbps`).
- `POST /nodes/{id}/ping` — Execute an ICMP ping from node `{id}` to `{"targetIp": "10.10.0.2", "count": 1}` inside the container and stream output.
- `GET /nodes/{id}/logs` — Retrieve recent log entries for node `{id}`.

## WebSocket Messages (Server -> Client)

All events share a minimal envelope:

```json
{
  "type": "snapshot | packet | log | status",
  "timestamp": 1700000000000,
  "payload": {}
}
```

### Event Types
- `snapshot` — Periodic world update containing `nodes` (`id`, `ip`, `pos: {x, y, z}`, `status`), `links` (`from`, `to`, `distance`, `reachable`, `speedKbps`, `delayMs`, `loss`), and active `params`.
- `packet` — Real intercepted frame event (`from`, `to`, `protocol`, `sizeBytes`, `delivered`, `delayMs`) used to animate live packet flashes and drops.
- `log` — Container log line (`nodeId`, `stream`, `line`).
- `status` — Simulation lifecycle state change (`running`, `paused`, `stopped`).
