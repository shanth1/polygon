import { useEffect, useRef, useState } from 'react'
import { useSimulationConfigStore } from '@/entities/simulation-config'
import { patchSimulationParams, type SimulationParams } from '@/shared/api'
import { getErrorMessage } from '@/shared/lib'
import styles from './chaos-controls.module.css'

type ParamKey = keyof SimulationParams

interface ParameterDefinition {
  key: ParamKey
  label: string
  min: number
  max: number
  step: number
  unit: string
}

const definitions: ParameterDefinition[] = [
  { key: 'chaos', label: 'Chaos', min: 0, max: 1, step: 0.01, unit: '' },
  { key: 'speed', label: 'Mobility speed', min: 0, max: 30, step: 0.5, unit: 'u/s' },
  { key: 'range', label: 'Radio range', min: 1, max: 200, step: 1, unit: 'u' },
  { key: 'delayMs', label: 'Base delay', min: 0, max: 500, step: 1, unit: 'ms' },
  { key: 'dropRate', label: 'Packet drop', min: 0, max: 1, step: 0.01, unit: '' },
  { key: 'bandwidthKbps', label: 'Bandwidth', min: 1, max: 10000, step: 50, unit: 'kbps' },
]

interface ParameterControlProps {
  definition: ParameterDefinition
  value: number
  disabled: boolean
  onCommit: (value: number) => void
}

function ParameterControl({ definition, value, disabled, onCommit }: ParameterControlProps) {
  const [draft, setDraft] = useState(value)
  const [editing, setEditing] = useState(false)

  useEffect(() => {
    if (!editing) {
      setDraft(value)
    }
  }, [editing, value])

  const update = (next: number) => {
    setEditing(true)
    setDraft(next)
  }

  const commit = () => {
    setEditing(false)
    if (draft !== value) {
      onCommit(draft)
    }
  }

  return (
    <div className={styles.parameter}>
      <div className={styles.heading}>
        <label htmlFor={`param-${definition.key}`}>{definition.label}</label>
        <div className={styles.numberWrapper}>
          <input
            id={`param-${definition.key}`}
            className={styles.number}
            type="number"
            min={definition.min}
            max={definition.max}
            step={definition.step}
            value={Number.isFinite(draft) ? draft : ''}
            disabled={disabled}
            onChange={(event) => update(event.currentTarget.valueAsNumber)}
            onFocus={() => setEditing(true)}
            onBlur={commit}
            onKeyDown={(event) => {
              if (event.key === 'Enter') {
                event.currentTarget.blur()
              }
            }}
          />
          {definition.unit && <span>{definition.unit}</span>}
        </div>
      </div>
      <input
        className={styles.range}
        aria-label={`${definition.label} slider`}
        type="range"
        min={definition.min}
        max={Math.max(definition.max, value)}
        step={definition.step}
        value={Number.isFinite(draft) ? draft : definition.min}
        disabled={disabled}
        onChange={(event) => update(event.currentTarget.valueAsNumber)}
        onPointerUp={commit}
        onKeyUp={commit}
        onBlur={commit}
      />
    </div>
  )
}

export function ChaosControls() {
  const params = useSimulationConfigStore((state) => state.params)
  const world = useSimulationConfigStore((state) => state.world)
  const [pending, setPending] = useState<ParamKey | null>(null)
  const pendingRef = useRef<ParamKey | null>(null)
  const [error, setError] = useState<string | null>(null)

  const updateParam = async (key: ParamKey, value: number) => {
    if (!Number.isFinite(value) || pendingRef.current !== null) {
      return
    }
    pendingRef.current = key
    setPending(key)
    setError(null)
    try {
      const updated = await patchSimulationParams({ [key]: value })
      useSimulationConfigStore.getState().setParams(updated)
    } catch (requestError) {
      setError(getErrorMessage(requestError, 'Failed to update simulation parameters'))
    } finally {
      pendingRef.current = null
      setPending(null)
    }
  }

  const worldDiagonal = Math.ceil(Math.hypot(world.width, world.height))

  return (
    <div className={styles.wrapper}>
      <div className={styles.grid}>
        {definitions.map((definition) => (
          <ParameterControl
            key={definition.key}
            definition={definition.key === 'range' ? { ...definition, max: Math.max(definition.max, worldDiagonal) } : definition}
            value={params[definition.key]}
            disabled={pending !== null}
            onCommit={(value) => void updateParam(definition.key, value)}
          />
        ))}
      </div>
      <div className={styles.footer}>
        <span>{pending ? `Updating ${pending}…` : 'Changes apply to the running simulation'}</span>
        {error && <span className={styles.error} role="alert">{error}</span>}
      </div>
    </div>
  )
}
