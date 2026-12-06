import { create } from 'zustand'
import type { NodeState } from '@/shared/api'

export type NodeEntity = NodeState

interface NodeStore {
  nodes: Record<string, NodeEntity>
  order: string[]
  selectedId: string | null
  replaceNodes: (nodes: NodeState[]) => void
  selectNode: (id: string | null) => void
}

export const useNodeStore = create<NodeStore>((set) => ({
  nodes: {},
  order: [],
  selectedId: null,
  replaceNodes: (nodes) => set((state) => ({
    nodes: Object.fromEntries(nodes.map((node) => [node.id, node])),
    order: nodes.map((node) => node.id),
    selectedId: state.selectedId && nodes.some((node) => node.id === state.selectedId) ? state.selectedId : nodes[0]?.id ?? null,
  })),
  selectNode: (selectedId) => set({ selectedId }),
}))
