import { useEffect, useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import { useLinkStore } from '@/entities/link'
import { useNodeStore } from '@/entities/node'
import { useSimulationConfigStore } from '@/entities/simulation-config'
import { pingNode } from '@/shared/api'
import { getErrorMessage } from '@/shared/lib'
import { Badge, Button } from '@/shared/ui'
import { usePingNodeSettings } from './model'
import styles from './ping-node.module.css'

export function PingNode() {
  const nodes = useNodeStore((state) => state.nodes)
  const order = useNodeStore((state) => state.order)
  const selectNode = useNodeStore((state) => state.selectNode)
  const range = useSimulationConfigStore((state) => state.params.range)
  const sourceId = usePingNodeSettings((state) => state.sourceId)
  const targetIp = usePingNodeSettings((state) => state.targetIp)
  const count = usePingNodeSettings((state) => state.count)
  const updateSettings = usePingNodeSettings((state) => state.update)
  const [pending, setPending] = useState(false)
  const [message, setMessage] = useState<string | null>(null)
  const [lastRunSource, setLastRunSource] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)
  const targetId = order.find((id) => nodes[id].ip === targetIp)
  const link = useLinkStore((state) => state.links[`${sourceId}:${targetId ?? ''}`])

  useEffect(() => {
    if (!nodes[sourceId]) {
      updateSettings({ sourceId: order[0] ?? '' })
    }
    if (!order.some((id) => nodes[id].ip === targetIp && id !== sourceId)) {
      updateSettings({ targetIp: nodes[order.find((id) => id !== sourceId) ?? '']?.ip ?? '' })
    }
  }, [nodes, order, sourceId, targetIp, updateSettings])

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setError(null)
    setMessage(null)
    setLastRunSource(null)
    if (!sourceId || !targetId) {
      setError('Select two different nodes')
      return
    }
    if (targetId === sourceId) {
      setError('Source and target must differ')
      return
    }
    if (!Number.isInteger(count) || count < 1 || count > 20) {
      setError('Packet count must be an integer from 1 to 20')
      return
    }
    setPending(true)
    try {
      await pingNode(sourceId, targetIp, count)
      const linkStatus = link ? `${link.distance.toFixed(1)} u · ${link.reachable ? 'reachable' : 'out of range'} at start` : 'link state unavailable'
      setMessage(`Ping started: ${sourceId} → ${targetId} (${targetIp}) · ${linkStatus}`)
      setLastRunSource(sourceId)
    } catch (requestError) {
      setError(getErrorMessage(requestError, 'Failed to start ping'))
    } finally {
      setPending(false)
    }
  }

  return (
    <form className={styles.form} onSubmit={(event) => void submit(event)}>
      <label className={styles.field}>
        <span>Source node</span>
        <select value={sourceId} disabled={pending || order.length === 0} onChange={(event) => updateSettings({ sourceId: event.target.value })}>
          {order.map((id) => <option key={id} value={id}>{id} · {nodes[id].ip}</option>)}
        </select>
      </label>
      <label className={styles.field}>
        <span>Target node</span>
        <select value={targetIp} disabled={pending || order.length < 2} onChange={(event) => updateSettings({ targetIp: event.target.value })}>
          {order.filter((id) => id !== sourceId).map((id) => <option key={id} value={nodes[id].ip}>{id} · {nodes[id].ip}</option>)}
        </select>
      </label>
      <label className={styles.field}>
        <span>Packets</span>
        <input type="number" min={1} max={20} step={1} value={count} disabled={pending} onChange={(event) => updateSettings({ count: event.currentTarget.valueAsNumber })} />
      </label>
      <Button type="submit" variant="primary" disabled={pending || !sourceId || !targetId}>
        {pending ? 'Starting…' : 'Run ping'}
      </Button>
      <div className={styles.route}>
        <div className={styles.routeMain}>
          <span>PACKET ROUTE</span>
          <strong>{sourceId || 'Source'} ({nodes[sourceId]?.ip ?? '—'}) → {targetId || 'Target'} ({targetIp || '—'})</strong>
        </div>
        {link && <Badge label={link.reachable ? 'reachable' : 'out of range'} tone={link.reachable ? 'success' : 'danger'} />}
      </div>
      {link && (
        <div className={styles.metrics}>
          <span>Distance <strong>{link.distance.toFixed(1)} u</strong></span>
          <span>Radio range <strong>{range.toFixed(1)} u</strong></span>
          <span>Delay <strong>{link.delayMs} ms</strong></span>
          <span>Packet loss <strong>{(link.loss * 100).toFixed(1)}%</strong></span>
        </div>
      )}
      <p className={styles.note}>Docker mode runs the real ping binary inside the source container. Mock mode simulates delivery using the link state captured at launch.</p>
      {sourceId && targetIp && <code className={styles.command}>Docker CLI: docker exec polygon-{sourceId} ping -c {count} {targetIp}</code>}
      <div className={styles.feedback} aria-live="polite">
        {message && <span className={styles.success}>{message}</span>}
        {lastRunSource && <Link to="/" onClick={() => selectNode(lastRunSource)}>Open {lastRunSource} logs</Link>}
        {error && <span className={styles.error} role="alert">{error}</span>}
      </div>
    </form>
  )
}
