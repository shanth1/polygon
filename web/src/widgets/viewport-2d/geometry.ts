import type { LinkEntity } from '@/entities/link'
import type { NodeEntity } from '@/entities/node'
import type { WorldState } from '@/shared/api'

export interface Point {
  x: number
  y: number
}

export interface ViewTransform {
  scale: number
  offsetX: number
  offsetY: number
}

export function getViewTransform(width: number, height: number, world: WorldState): ViewTransform {
  const padding = 28
  const scale = Math.max(0.01, Math.min((width - padding * 2) / world.width, (height - padding * 2) / world.height))
  return {
    scale,
    offsetX: (width - world.width * scale) / 2,
    offsetY: (height - world.height * scale) / 2,
  }
}

export function project(point: Point, transform: ViewTransform): Point {
  return {
    x: transform.offsetX + point.x * transform.scale,
    y: transform.offsetY + point.y * transform.scale,
  }
}

function segmentDistance(point: Point, start: Point, end: Point): number {
  const dx = end.x - start.x
  const dy = end.y - start.y
  const lengthSquared = dx * dx + dy * dy
  if (lengthSquared === 0) {
    return Math.hypot(point.x - start.x, point.y - start.y)
  }
  const ratio = Math.max(0, Math.min(1, ((point.x - start.x) * dx + (point.y - start.y) * dy) / lengthSquared))
  return Math.hypot(point.x - start.x - ratio * dx, point.y - start.y - ratio * dy)
}

export function pickNode(point: Point, nodes: NodeEntity[], transform: ViewTransform): NodeEntity | null {
  return nodes.find((node) => {
    const screen = project(node.pos, transform)
    return Math.hypot(point.x - screen.x, point.y - screen.y) <= 16
  }) ?? null
}

export function pickLink(point: Point, links: LinkEntity[], nodes: NodeEntity[], transform: ViewTransform): LinkEntity | null {
  const positions = new Map(nodes.map((node) => [node.id, project(node.pos, transform)]))
  let closest: LinkEntity | null = null
  let distance = 9
  links.forEach((link) => {
    const from = positions.get(link.from)
    const to = positions.get(link.to)
    if (!from || !to) {
      return
    }
    const candidate = segmentDistance(point, from, to)
    if (candidate < distance) {
      distance = candidate
      closest = link
    }
  })
  return closest
}
