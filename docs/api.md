# Polygon — HTTP & WebSocket API Contract (MVP)

Base URL: `http://localhost:8080/api/v1`
WebSocket: `ws://localhost:8080/ws`

All JSON field names use `camelCase`.

## Shared JSON Models

### SimulationParams
```json
{
  "chaos": 0.4,
  "speed": 6.0,
  "range": 75.0,
  "delayMs": 20,
  "dropRate": 0.05,
  "bandwidthKbps": 1000
}
```

### NodeState
```json
{
  "id": "node-1",
  "ip": "10.10.0.1",
  "pos": { "x": 42.5, "y": 110.2, "z": 0.0 },
  "status": "running"
}
```

### LinkState
```json
{
  "from": "node-1",
  "to": "node-2",
  "distance": 48.3,
  "reachable": true,
  "speedKbps": 720,
  "delayMs": 28,
  "loss": 0.08
}
```

## HTTP Endpoints

- `GET /state` -> `200 OK`
```json
{
  "status": "running",
  "world": { "width": 200, "height": 200 },
  "params": { "chaos": 0.4, "speed": 6.0, "range": 75.0, "delayMs": 20, "dropRate": 0.05, "bandwidthKbps": 1000 },
  "nodes": [],
  "links": []
}
```
- `POST /simulation/start` -> `200 OK` `{ "status": "running" }`
- `POST /simulation/pause` -> `200 OK` `{ "status": "paused" }`
- `POST /simulation/reset` -> `200 OK` `{ "status": "paused" }`
- `PATCH /simulation/params` (body: partial `SimulationParams`) -> `200 OK` (returns updated `SimulationParams`)
- `POST /nodes/{id}/ping` (body: `{ "targetIp": "10.10.0.2", "count": 3 }`) -> `202 Accepted` `{ "started": true }`. Mock ping captures the selected link state for the whole batch and writes per-packet results plus a summary to the source node log. Docker ping runs real one-packet `ping` commands through Docker Exec; command output and the final delivery summary are written to the source node log. In Docker mode, packet events come from actual Ether frames rather than additional synthetic ping results.
- `GET /nodes/{id}/logs` -> `200 OK` `{ "nodeId": "node-1", "lines": [{ "timestamp": 1700000000000, "kind": "result", "stream": "stdout", "line": "..." }] }`

## WebSocket Messages (Server -> Client)

Envelope:
```json
{
  "type": "snapshot | packet | log | status",
  "timestamp": 1700000000000,
  "payload": {}
}
```

- `snapshot` payload: same object as `GET /state`.
- `packet` payload:
```json
{
  "from": "node-1",
  "to": "node-2",
  "protocol": "icmp",
  "sizeBytes": 98,
  "delivered": true,
  "delayMs": 28
}
```
- `log` payload:
```json
{
  "nodeId": "node-1",
  "kind": "result",
  "stream": "stdout",
  "line": "PING #1 node-1->node-2 (10.10.0.2) seq=1/3: delivered rtt=28ms"
}
```
`kind` is `output` for raw process or command output, `result` for a normalized per-packet diagnostic result, or `summary` for a diagnostic batch summary. Raw ping stdout remains `output` even when it reports packet loss. In `result` entries, stdout means delivered and stderr means not delivered; Docker derives this only from the ping exit code. `202 Accepted` confirms that a batch started, not that any packet was delivered.
- `status` payload: `{ "status": "running" }`
