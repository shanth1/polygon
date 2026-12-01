import type { NodeLogs, SimulationParams, SimulationParamsPatch, SimulationState, SimulationStatus, StartedPayload } from './contracts'

const apiBase = '/api/v1'

export class ApiError extends Error {
  readonly status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const response = await fetch(`${apiBase}${path}`, {
    ...init,
    headers: init?.body ? { 'Content-Type': 'application/json', ...init.headers } : init?.headers,
  })
  const body: unknown = await response.json().catch(() => null)
  if (!response.ok) {
    const message = typeof body === 'object' && body !== null && 'error' in body && typeof body.error === 'string'
      ? body.error
      : `Request failed with status ${response.status}`
    throw new ApiError(message, response.status)
  }
  return body as T
}

export function getState(signal?: AbortSignal): Promise<SimulationState> {
  return request<SimulationState>('/state', { signal })
}

export function startSimulation(): Promise<{ status: SimulationStatus }> {
  return request<{ status: SimulationStatus }>('/simulation/start', { method: 'POST' })
}

export function pauseSimulation(): Promise<{ status: SimulationStatus }> {
  return request<{ status: SimulationStatus }>('/simulation/pause', { method: 'POST' })
}

export function resetSimulation(): Promise<{ status: SimulationStatus }> {
  return request<{ status: SimulationStatus }>('/simulation/reset', { method: 'POST' })
}

export function patchSimulationParams(patch: SimulationParamsPatch): Promise<SimulationParams> {
  return request<SimulationParams>('/simulation/params', { method: 'PATCH', body: JSON.stringify(patch) })
}

export function pingNode(nodeId: string, targetIp: string, count: number): Promise<StartedPayload> {
  return request<StartedPayload>(`/nodes/${encodeURIComponent(nodeId)}/ping`, {
    method: 'POST',
    body: JSON.stringify({ targetIp, count }),
  })
}

export function getNodeLogs(nodeId: string, signal?: AbortSignal): Promise<NodeLogs> {
  return request<NodeLogs>(`/nodes/${encodeURIComponent(nodeId)}/logs`, { signal })
}
