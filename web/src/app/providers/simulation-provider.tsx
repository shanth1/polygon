import { useEffect, type ReactNode } from 'react'
import { useLinkStore } from '@/entities/link'
import { useNodeLogStore } from '@/entities/node-log'
import { useNodeStore } from '@/entities/node'
import { usePacketStore } from '@/entities/packet-event'
import { useSimulationConfigStore } from '@/entities/simulation-config'
import { getState, parseSimulationEvent, type SimulationState } from '@/shared/api'
import { createWebSocketClient } from '@/shared/ws'

function applySnapshot(state: SimulationState) {
  useSimulationConfigStore.getState().applySnapshot(state)
  useNodeStore.getState().replaceNodes(state.nodes)
  useLinkStore.getState().replaceLinks(state.links)
}

function webSocketUrl(): string {
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
  return `${protocol}//${window.location.host}/ws`
}

export function SimulationProvider({ children }: { children: ReactNode }) {
  useEffect(() => {
    let active = true
    let receivedSnapshot = false
    const controller = new AbortController()
    const client = createWebSocketClient({
      url: webSocketUrl(),
      onStatus: (status) => {
        if (active) {
          useSimulationConfigStore.getState().setConnection(status)
        }
      },
      onMalformedMessage: () => {
        if (active) {
          useSimulationConfigStore.getState().setError('Received an invalid telemetry event')
        }
      },
      onMessage: (value) => {
        if (!active) {
          return
        }
        const event = parseSimulationEvent(value)
        if (!event) {
          useSimulationConfigStore.getState().setError('Received an invalid telemetry event')
          return
        }
        if (event.type === 'snapshot') {
          receivedSnapshot = true
          applySnapshot(event.payload)
        } else if (event.type === 'packet') {
          usePacketStore.getState().addPacket(event.payload, event.timestamp)
        } else if (event.type === 'log') {
          useNodeLogStore.getState().appendLog({ ...event.payload, timestamp: event.timestamp })
        } else {
          useSimulationConfigStore.getState().setStatus(event.payload.status)
        }
      },
    })
    void getState(controller.signal).then((state) => {
      if (active && !receivedSnapshot) {
        applySnapshot(state)
      }
    }).catch((error: unknown) => {
      if (active && !controller.signal.aborted) {
        useSimulationConfigStore.getState().setError(error instanceof Error ? error.message : 'Failed to load simulation state')
      }
    })
    const pruneTimer = setInterval(() => usePacketStore.getState().prunePackets(Date.now()), 500)
    return () => {
      active = false
      controller.abort()
      clearInterval(pruneTimer)
      client.close()
    }
  }, [])

  return children
}
