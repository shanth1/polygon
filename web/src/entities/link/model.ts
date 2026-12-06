import { create } from 'zustand'
import type { LinkState } from '@/shared/api'

export interface LinkEntity extends LinkState {
  id: string
  pairId: string
}

interface LinkStore {
  links: Record<string, LinkEntity>
  selectedId: string | null
  overlayVisible: boolean
  replaceLinks: (links: LinkState[]) => void
  selectLink: (id: string | null) => void
  setOverlayVisible: (visible: boolean) => void
}

export function getLinkPairId(from: string, to: string): string {
  return from < to ? `${from}:${to}` : `${to}:${from}`
}

export function getUniqueLinks(links: LinkEntity[]): LinkEntity[] {
  return [...new Map(links.map((link) => [link.pairId, link])).values()]
}

export const useLinkStore = create<LinkStore>((set) => ({
  links: {},
  selectedId: null,
  overlayVisible: true,
  replaceLinks: (links) => set((state) => {
    const next = Object.fromEntries(links.map((link) => {
      const id = `${link.from}:${link.to}`
      return [id, { ...link, id, pairId: getLinkPairId(link.from, link.to) }]
    }))
    return {
      links: next,
      selectedId: state.selectedId && next[state.selectedId] ? state.selectedId : null,
    }
  }),
  selectLink: (selectedId) => set({ selectedId }),
  setOverlayVisible: (overlayVisible) => set({ overlayVisible }),
}))
