import type { LinkState, LogKind, NodeState, PacketPayload, SimulationEvent, SimulationParams, SimulationState, SimulationStatus } from './contracts'

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null
}

function isNumber(value: unknown): value is number {
  return typeof value === 'number' && Number.isFinite(value)
}

function isString(value: unknown): value is string {
  return typeof value === 'string'
}

function isStatus(value: unknown): value is SimulationStatus {
  return value === 'running' || value === 'paused'
}

function isLogKind(value: unknown): value is LogKind {
  return value === 'output' || value === 'result' || value === 'summary'
}

function isParams(value: unknown): value is SimulationParams {
  return isRecord(value)
    && isNumber(value.chaos)
    && isNumber(value.speed)
    && isNumber(value.range)
    && isNumber(value.delayMs)
    && isNumber(value.dropRate)
    && isNumber(value.bandwidthKbps)
}

function isNode(value: unknown): value is NodeState {
  return isRecord(value)
    && isString(value.id)
    && isString(value.ip)
    && isString(value.status)
    && isRecord(value.pos)
    && isNumber(value.pos.x)
    && isNumber(value.pos.y)
    && isNumber(value.pos.z)
}

function isLink(value: unknown): value is LinkState {
  return isRecord(value)
    && isString(value.from)
    && isString(value.to)
    && isNumber(value.distance)
    && typeof value.reachable === 'boolean'
    && isNumber(value.speedKbps)
    && isNumber(value.delayMs)
    && isNumber(value.loss)
}

function isSnapshot(value: unknown): value is SimulationState {
  return isRecord(value)
    && isStatus(value.status)
    && isRecord(value.world)
    && isNumber(value.world.width)
    && isNumber(value.world.height)
    && isParams(value.params)
    && Array.isArray(value.nodes)
    && value.nodes.every(isNode)
    && Array.isArray(value.links)
    && value.links.every(isLink)
}

function isPacket(value: unknown): value is PacketPayload {
  return isRecord(value)
    && isString(value.from)
    && isString(value.to)
    && isString(value.protocol)
    && isNumber(value.sizeBytes)
    && typeof value.delivered === 'boolean'
    && isNumber(value.delayMs)
}

export function parseSimulationEvent(value: unknown): SimulationEvent | null {
  if (!isRecord(value) || !isString(value.type) || !isNumber(value.timestamp)) {
    return null
  }
  if (value.type === 'snapshot' && isSnapshot(value.payload)) {
    return { type: value.type, timestamp: value.timestamp, payload: value.payload }
  }
  if (value.type === 'packet' && isPacket(value.payload)) {
    return { type: value.type, timestamp: value.timestamp, payload: value.payload }
  }
  if (value.type === 'log' && isRecord(value.payload) && isString(value.payload.nodeId) && isLogKind(value.payload.kind) && isString(value.payload.stream) && isString(value.payload.line)) {
    return {
      type: value.type,
      timestamp: value.timestamp,
      payload: { nodeId: value.payload.nodeId, kind: value.payload.kind, stream: value.payload.stream, line: value.payload.line },
    }
  }
  if (value.type === 'status' && isRecord(value.payload) && isStatus(value.payload.status)) {
    return {
      type: value.type,
      timestamp: value.timestamp,
      payload: { status: value.payload.status },
    }
  }
  return null
}
