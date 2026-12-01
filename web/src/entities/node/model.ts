import { create } from 'zustand'
import type { NodeState } from '@/shared/api'

export type NodeEntity = NodeState

interface NodeStore {
  nodes: Record<string, NodeEntity>
  order: string[]
  replaceNodes: (nodes: NodeState[]) => void
}

export const useNodeStore = create<NodeStore>((set) => ({
  nodes: {},
  order: [],
  replaceNodes: (nodes) => set({
    nodes: Object.fromEntries(nodes.map((node) => [node.id, node])),
    order: nodes.map((node) => node.id),
  }),
}))
