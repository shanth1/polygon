import { useEffect, useRef, useState, type UIEvent } from 'react'
import { useNodeLogStore, type LogEntry } from '@/entities/node-log'
import type { NodeEntity } from '@/entities/node'
import { getNodeLogs } from '@/shared/api'
import { getErrorMessage } from '@/shared/lib'
import { Button } from '@/shared/ui'
import styles from './node-logs-panel.module.css'

interface NodeLogsPanelProps {
  node: NodeEntity | null
}

function formatTime(timestamp: number): string {
  const date = new Date(timestamp)
  return `${date.toLocaleTimeString('en-GB', { hour12: false })}.${String(date.getMilliseconds()).padStart(3, '0')}`
}

function logTag(line: LogEntry): string {
  if (line.kind === 'result') {
    return line.stream === 'stderr' ? 'FAIL' : 'OK'
  }
  if (line.kind === 'summary') {
    return 'SUM'
  }
  return line.stream === 'stderr' ? 'ERR' : 'OUT'
}

function logTagClass(line: LogEntry): string {
  if (line.kind === 'summary') {
    return styles.summary
  }
  return line.stream === 'stderr' ? styles.stderr : styles.stream
}

export function NodeLogsPanel({ node }: NodeLogsPanelProps) {
  const nodeId = node?.id ?? ''
  const lines = useNodeLogStore((state) => state.logs[nodeId])
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const [follow, setFollow] = useState(true)
  const outputRef = useRef<HTMLDivElement>(null)

  const load = async (signal?: AbortSignal) => {
    if (!nodeId) {
      return
    }
    setLoading(true)
    setError(null)
    try {
      const result = await getNodeLogs(nodeId, signal)
      useNodeLogStore.getState().mergeLogs(nodeId, result.lines)
    } catch (requestError) {
      if (!signal?.aborted) {
        setError(getErrorMessage(requestError, 'Failed to load node logs'))
      }
    } finally {
      if (!signal?.aborted) {
        setLoading(false)
      }
    }
  }

  useEffect(() => {
    const controller = new AbortController()
    setFollow(true)
    void load(controller.signal)
    return () => controller.abort()
  }, [nodeId])

  useEffect(() => {
    if (follow && outputRef.current) {
      outputRef.current.scrollTop = outputRef.current.scrollHeight
    }
  }, [follow, lines])

  const scroll = (event: UIEvent<HTMLDivElement>) => {
    const element = event.currentTarget
    setFollow(element.scrollHeight - element.scrollTop - element.clientHeight < 32)
  }

  return (
    <section className={styles.panel}>
      <div className={styles.heading}>
        <div>
          <span className={styles.eyebrow}>MOCK DIAGNOSTIC OUTPUT</span>
          <h2>{node ? node.id : 'Node logs'}</h2>
        </div>
        <div className={styles.actions}>
          {!follow && <Button compact variant="ghost" onClick={() => setFollow(true)}>Follow</Button>}
          <Button compact variant="ghost" disabled={!nodeId || loading} onClick={() => void load()}>{loading ? 'Loading…' : 'Refresh'}</Button>
        </div>
      </div>
      {node && <div className={styles.node}><span>{node.ip}</span><span>{node.status}</span></div>}
      <div ref={outputRef} className={styles.output} role="log" onScroll={scroll}>
        {!node && <p className={styles.placeholder}>Select a node on the canvas to view its live output.</p>}
        {node && (lines?.length ?? 0) === 0 && !loading && <p className={styles.placeholder}>No output yet. Ping diagnostics are written only to the source node log.</p>}
        {lines?.map((line) => (
          <div key={line.id} className={styles.line}>
            <time>{formatTime(line.timestamp)}</time>
            <span className={logTagClass(line)}>{logTag(line)}</span>
            <code>{line.line}</code>
          </div>
        ))}
      </div>
      {error && <p className={styles.error} role="alert">{error}</p>}
    </section>
  )
}
