import { create } from 'zustand'
import type { SimulationParams, SimulationState, SimulationStatus, WorldState } from '@/shared/api'
import type { ConnectionStatus } from '@/shared/ws'

interface SimulationConfigStore {
  status: SimulationStatus
  world: WorldState
  params: SimulationParams
  connection: ConnectionStatus
  ready: boolean
  error: string | null
  applySnapshot: (state: SimulationState) => void
  setStatus: (status: SimulationStatus) => void
  setParams: (params: SimulationParams) => void
  setConnection: (connection: ConnectionStatus) => void
  setError: (error: string | null) => void
}

export const useSimulationConfigStore = create<SimulationConfigStore>((set) => ({
  status: 'paused',
  world: { width: 200, height: 200 },
  params: { chaos: 0.4, speed: 6, range: 75, delayMs: 20, dropRate: 0.05, bandwidthKbps: 1000 },
  connection: 'connecting',
  ready: false,
  error: null,
  applySnapshot: (state) => set({
    status: state.status,
    world: state.world,
    params: state.params,
    ready: true,
    error: null,
  }),
  setStatus: (status) => set({ status }),
  setParams: (params) => set({ params }),
  setConnection: (connection) => set({ connection }),
  setError: (error) => set({ error }),
}))
