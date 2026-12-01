import { create } from 'zustand'
import type { PacketPayload } from '@/shared/api'

export interface PacketEntity extends PacketPayload {
  id: string
  timestamp: number
}

interface PacketStore {
  packets: PacketEntity[]
  addPacket: (packet: PacketPayload, timestamp: number) => void
  prunePackets: (now: number) => void
  clearPackets: () => void
}

let packetSequence = 0

export const packetTtlMs = 3000

export const usePacketStore = create<PacketStore>((set) => ({
  packets: [],
  addPacket: (packet, timestamp) => {
    packetSequence += 1
    set((state) => ({
      packets: [...state.packets.filter((item) => timestamp - item.timestamp < packetTtlMs), {
        ...packet,
        id: `packet-${packetSequence}`,
        timestamp,
      }].slice(-128),
    }))
  },
  prunePackets: (now) => set((state) => {
    const packets = state.packets.filter((packet) => now - packet.timestamp < packetTtlMs)
    return packets.length === state.packets.length ? state : { packets }
  }),
  clearPackets: () => set({ packets: [] }),
}))
