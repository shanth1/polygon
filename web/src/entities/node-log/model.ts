import { create } from 'zustand'
import type { LogLine } from '@/shared/api'

export interface LogEntry extends LogLine {
  id: string
  nodeId: string
}

interface NodeLogStore {
  logs: Record<string, LogEntry[]>
  appendLog: (line: LogLine & { nodeId: string }) => void
  mergeLogs: (nodeId: string, lines: LogLine[]) => void
  clearLogs: () => void
}

let logSequence = 0

function signature(line: LogLine): string {
  return `${line.timestamp}:${line.kind}:${line.stream}:${line.line}`
}

function limit(lines: LogEntry[]): LogEntry[] {
  return lines.slice(-500)
}

function insert(lines: LogEntry[], line: LogEntry): LogEntry[] {
  const result = [...lines, line]
  if (lines.length > 0 && lines[lines.length - 1].timestamp > line.timestamp) {
    result.sort((left, right) => left.timestamp - right.timestamp)
  }
  return limit(result)
}

export const useNodeLogStore = create<NodeLogStore>((set) => ({
  logs: {},
  appendLog: (line) => {
    logSequence += 1
    set((state) => ({
      logs: {
        ...state.logs,
        [line.nodeId]: insert(state.logs[line.nodeId] ?? [], { ...line, id: `live-${logSequence}` }),
      },
    }))
  },
  mergeLogs: (nodeId, lines) => set((state) => {
    const current = state.logs[nodeId] ?? []
    const counts = new Map<string, number>()
    current.forEach((line) => counts.set(signature(line), (counts.get(signature(line)) ?? 0) + 1))
    const seen = new Map<string, number>()
    const additions: LogEntry[] = []
    lines.forEach((line) => {
      const key = signature(line)
      const occurrence = (seen.get(key) ?? 0) + 1
      seen.set(key, occurrence)
      if (occurrence > (counts.get(key) ?? 0)) {
        additions.push({ ...line, nodeId, id: `history-${key}-${occurrence}` })
      }
    })
    const merged = [...current, ...additions].sort((left, right) => left.timestamp - right.timestamp)
    return { logs: { ...state.logs, [nodeId]: limit(merged) } }
  }),
  clearLogs: () => set({ logs: {} }),
}))
