import { create } from 'zustand'

interface PingNodeSettings {
  sourceId: string
  targetIp: string
  count: number
  update: (settings: Partial<Omit<PingNodeSettings, 'update'>>) => void
}

export const usePingNodeSettings = create<PingNodeSettings>((set) => ({
  sourceId: '',
  targetIp: '',
  count: 3,
  update: (settings) => set(settings),
}))
