import { useState } from 'react'
import { useNodeLogStore } from '@/entities/node-log'
import { usePacketStore } from '@/entities/packet-event'
import { useSimulationConfigStore } from '@/entities/simulation-config'
import { pauseSimulation, resetSimulation, startSimulation } from '@/shared/api'
import { getErrorMessage } from '@/shared/lib'
import { Button } from '@/shared/ui'
import styles from './simulation-playback.module.css'

type PlaybackAction = 'toggle' | 'reset'

export function SimulationPlayback() {
  const status = useSimulationConfigStore((state) => state.status)
  const [pending, setPending] = useState<PlaybackAction | null>(null)
  const [error, setError] = useState<string | null>(null)

  const run = async (action: PlaybackAction) => {
    setPending(action)
    setError(null)
    try {
      if (action === 'toggle') {
        const result = status === 'running' ? await pauseSimulation() : await startSimulation()
        useSimulationConfigStore.getState().setStatus(result.status)
      } else {
        const result = await resetSimulation()
        useSimulationConfigStore.getState().setStatus(result.status)
        usePacketStore.getState().clearPackets()
        useNodeLogStore.getState().clearLogs()
      }
    } catch (requestError) {
      setError(getErrorMessage(requestError, 'Simulation command failed'))
    } finally {
      setPending(null)
    }
  }

  return (
    <div className={styles.wrapper}>
      <div className={styles.controls}>
        <Button variant="primary" onClick={() => void run('toggle')} disabled={pending !== null}>
          {pending === 'toggle' ? 'Working…' : status === 'running' ? 'Pause' : 'Start'}
        </Button>
        <Button onClick={() => void run('reset')} disabled={pending !== null}>
          {pending === 'reset' ? 'Resetting…' : 'Reset'}
        </Button>
      </div>
      {error && <p className={styles.error} role="alert">{error}</p>}
    </div>
  )
}
