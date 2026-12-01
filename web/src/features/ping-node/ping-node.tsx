import { useEffect, useState, type FormEvent } from 'react'
import { useNodeStore } from '@/entities/node'
import { pingNode } from '@/shared/api'
import { getErrorMessage } from '@/shared/lib'
import { Button } from '@/shared/ui'
import styles from './ping-node.module.css'

export function PingNode() {
  const nodes = useNodeStore((state) => state.nodes)
  const order = useNodeStore((state) => state.order)
  const [sourceId, setSourceId] = useState('')
  const [targetIp, setTargetIp] = useState('')
  const [count, setCount] = useState(3)
  const [pending, setPending] = useState(false)
  const [message, setMessage] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!nodes[sourceId]) {
      setSourceId(order[0] ?? '')
    }
    if (!order.some((id) => nodes[id].ip === targetIp && id !== sourceId)) {
      setTargetIp(nodes[order.find((id) => id !== sourceId) ?? '']?.ip ?? '')
    }
  }, [nodes, order, sourceId, targetIp])

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setError(null)
    setMessage(null)
    if (!sourceId || !targetIp) {
      setError('Select two different nodes')
      return
    }
    const target = order.find((id) => nodes[id].ip === targetIp)
    if (target === sourceId) {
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
      setMessage(`Ping started: ${sourceId} → ${targetIp}`)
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
        <select value={sourceId} disabled={pending || order.length === 0} onChange={(event) => setSourceId(event.target.value)}>
          {order.map((id) => <option key={id} value={id}>{id} · {nodes[id].ip}</option>)}
        </select>
      </label>
      <label className={styles.field}>
        <span>Target node</span>
        <select value={targetIp} disabled={pending || order.length < 2} onChange={(event) => setTargetIp(event.target.value)}>
          {order.filter((id) => id !== sourceId).map((id) => <option key={id} value={nodes[id].ip}>{id} · {nodes[id].ip}</option>)}
        </select>
      </label>
      <label className={styles.field}>
        <span>Packets</span>
        <input type="number" min={1} max={20} step={1} value={count} disabled={pending} onChange={(event) => setCount(event.currentTarget.valueAsNumber)} />
      </label>
      <Button type="submit" variant="primary" disabled={pending || order.length < 2}>
        {pending ? 'Starting…' : 'Run ping'}
      </Button>
      <div className={styles.feedback} aria-live="polite">
        {message && <span className={styles.success}>{message}. Results appear in the source node log.</span>}
        {error && <span className={styles.error} role="alert">{error}</span>}
      </div>
    </form>
  )
}
