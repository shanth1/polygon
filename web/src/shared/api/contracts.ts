export type SimulationStatus = 'running' | 'paused'

export interface Vec3 {
  x: number
  y: number
  z: number
}

export interface SimulationParams {
  chaos: number
  speed: number
  range: number
  delayMs: number
  dropRate: number
  bandwidthKbps: number
}

export type SimulationParamsPatch = Partial<SimulationParams>

export interface NodeState {
  id: string
  ip: string
  pos: Vec3
  status: string
}

export interface LinkState {
  from: string
  to: string
  distance: number
  reachable: boolean
  speedKbps: number
  delayMs: number
  loss: number
}

export interface WorldState {
  width: number
  height: number
}

export interface SimulationState {
  status: SimulationStatus
  world: WorldState
  params: SimulationParams
  nodes: NodeState[]
  links: LinkState[]
}

export interface PacketPayload {
  from: string
  to: string
  protocol: string
  sizeBytes: number
  delivered: boolean
  delayMs: number
}

export type LogKind = 'output' | 'result' | 'summary'

export interface LogPayload {
  nodeId: string
  kind: LogKind
  stream: string
  line: string
}

export interface LogLine {
  timestamp: number
  kind: LogKind
  stream: string
  line: string
}

export interface NodeLogs {
  nodeId: string
  lines: LogLine[]
}

export interface StatusPayload {
  status: SimulationStatus
}

export interface StartedPayload {
  started: boolean
}

export type SimulationEvent =
  | { type: 'snapshot'; timestamp: number; payload: SimulationState }
  | { type: 'packet'; timestamp: number; payload: PacketPayload }
  | { type: 'log'; timestamp: number; payload: LogPayload }
  | { type: 'status'; timestamp: number; payload: StatusPayload }
