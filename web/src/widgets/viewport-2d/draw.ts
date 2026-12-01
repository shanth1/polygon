import type { LinkEntity } from '@/entities/link'
import type { NodeEntity } from '@/entities/node'
import type { PacketEntity } from '@/entities/packet-event'
import type { WorldState } from '@/shared/api'
import { getViewTransform, project, type Point, type ViewTransform } from './geometry'

export interface Scene {
  nodes: NodeEntity[]
  links: LinkEntity[]
  packets: PacketEntity[]
  world: WorldState
  range: number
  showLinks: boolean
  selectedNodeId: string | null
  selectedLinkId: string | null
}

function line(ctx: CanvasRenderingContext2D, from: Point, to: Point) {
  ctx.beginPath()
  ctx.moveTo(from.x, from.y)
  ctx.lineTo(to.x, to.y)
  ctx.stroke()
}

function drawGrid(ctx: CanvasRenderingContext2D, scene: Scene, transform: ViewTransform, width: number, height: number) {
  ctx.fillStyle = '#0b1218'
  ctx.fillRect(0, 0, width, height)
  const topLeft = project({ x: 0, y: 0 }, transform)
  const bottomRight = project({ x: scene.world.width, y: scene.world.height }, transform)
  ctx.fillStyle = '#0d161d'
  ctx.fillRect(topLeft.x, topLeft.y, bottomRight.x - topLeft.x, bottomRight.y - topLeft.y)
  ctx.strokeStyle = '#18252d'
  ctx.lineWidth = 1
  for (let index = 0; index <= 10; index += 1) {
    const x = scene.world.width * index / 10
    const y = scene.world.height * index / 10
    line(ctx, project({ x, y: 0 }, transform), project({ x, y: scene.world.height }, transform))
    line(ctx, project({ x: 0, y }, transform), project({ x: scene.world.width, y }, transform))
  }
  ctx.strokeStyle = '#33444e'
  ctx.strokeRect(topLeft.x, topLeft.y, bottomRight.x - topLeft.x, bottomRight.y - topLeft.y)
}

function drawCoverage(ctx: CanvasRenderingContext2D, scene: Scene, transform: ViewTransform) {
  scene.nodes.forEach((node) => {
    const center = project(node.pos, transform)
    const radius = scene.range * transform.scale
    ctx.beginPath()
    ctx.arc(center.x, center.y, radius, 0, Math.PI * 2)
    ctx.fillStyle = 'rgba(74, 183, 139, 0.025)'
    ctx.fill()
    ctx.strokeStyle = 'rgba(103, 208, 162, 0.14)'
    ctx.lineWidth = 1
    ctx.setLineDash([3, 6])
    ctx.stroke()
  })
  ctx.setLineDash([])
}

function linkColor(link: LinkEntity): string {
  if (!link.reachable) {
    return '#67373d'
  }
  if (link.loss >= 0.2) {
    return '#d98962'
  }
  if (link.loss >= 0.08) {
    return '#c6a35c'
  }
  return '#4ba783'
}

function drawLinks(ctx: CanvasRenderingContext2D, scene: Scene, transform: ViewTransform) {
  const positions = new Map(scene.nodes.map((node) => [node.id, project(node.pos, transform)]))
  scene.links.forEach((link) => {
    const from = positions.get(link.from)
    const to = positions.get(link.to)
    if (!from || !to) {
      return
    }
    const selected = link.id === scene.selectedLinkId
    ctx.strokeStyle = selected ? '#b0f4d3' : linkColor(link)
    ctx.lineWidth = selected ? 3 : link.reachable ? 1 + Math.min(2.5, link.speedKbps / 500) : 1
    ctx.globalAlpha = link.reachable || selected ? 0.85 : 0.55
    ctx.setLineDash(link.reachable ? [] : [5, 6])
    line(ctx, from, to)
    if (selected) {
      const x = (from.x + to.x) / 2
      const y = (from.y + to.y) / 2
      const label = `${link.speedKbps} kbps · ${(link.loss * 100).toFixed(0)}% loss`
      ctx.font = '10px SFMono-Regular, Consolas, monospace'
      const labelWidth = ctx.measureText(label).width
      ctx.globalAlpha = 1
      ctx.fillStyle = '#101a20'
      ctx.fillRect(x - labelWidth / 2 - 5, y - 20, labelWidth + 10, 16)
      ctx.fillStyle = '#c9d9df'
      ctx.fillText(label, x - labelWidth / 2, y - 9)
    }
  })
  ctx.setLineDash([])
  ctx.globalAlpha = 1
}

function drawPackets(ctx: CanvasRenderingContext2D, scene: Scene, transform: ViewTransform, now: number) {
  const positions = new Map(scene.nodes.map((node) => [node.id, project(node.pos, transform)]))
  scene.packets.forEach((packet) => {
    const from = positions.get(packet.from)
    const to = positions.get(packet.to)
    if (!from || !to) {
      return
    }
    const elapsed = Math.max(0, now - packet.timestamp)
    const travel = Math.min(1400, Math.max(280, packet.delayMs))
    const progress = Math.min(packet.delivered ? 1 : 0.68, elapsed / travel)
    const fade = Math.max(0, 1 - Math.max(0, elapsed - travel) / 900)
    if (fade === 0) {
      return
    }
    const x = from.x + (to.x - from.x) * progress
    const y = from.y + (to.y - from.y) * progress
    ctx.globalAlpha = fade
    ctx.beginPath()
    ctx.arc(x, y, packet.delivered ? 4 : 5, 0, Math.PI * 2)
    ctx.fillStyle = packet.delivered ? '#d5fff0' : '#ff747e'
    ctx.fill()
    ctx.beginPath()
    ctx.arc(x, y, packet.delivered ? 8 : 10, 0, Math.PI * 2)
    ctx.strokeStyle = packet.delivered ? '#6de2b0' : '#d84c5b'
    ctx.lineWidth = 1.5
    ctx.stroke()
  })
  ctx.globalAlpha = 1
}

function drawNodes(ctx: CanvasRenderingContext2D, scene: Scene, transform: ViewTransform) {
  scene.nodes.forEach((node) => {
    const point = project(node.pos, transform)
    const selected = node.id === scene.selectedNodeId
    if (selected) {
      ctx.beginPath()
      ctx.arc(point.x, point.y, 15, 0, Math.PI * 2)
      ctx.strokeStyle = '#b8f5d8'
      ctx.lineWidth = 1.5
      ctx.stroke()
    }
    ctx.beginPath()
    ctx.arc(point.x, point.y, 7, 0, Math.PI * 2)
    ctx.fillStyle = node.status === 'running' ? '#75e6b1' : '#84939b'
    ctx.fill()
    ctx.beginPath()
    ctx.arc(point.x, point.y, 3, 0, Math.PI * 2)
    ctx.fillStyle = '#10251c'
    ctx.fill()
    ctx.font = '600 11px SFMono-Regular, Consolas, monospace'
    ctx.fillStyle = selected ? '#eefcf5' : '#b9c7cd'
    ctx.fillText(node.id, point.x + 13, point.y - 3)
    ctx.font = '9px SFMono-Regular, Consolas, monospace'
    ctx.fillStyle = '#687c86'
    ctx.fillText(node.ip, point.x + 13, point.y + 10)
  })
}

export function drawScene(ctx: CanvasRenderingContext2D, scene: Scene, width: number, height: number, now: number) {
  const transform = getViewTransform(width, height, scene.world)
  drawGrid(ctx, scene, transform, width, height)
  drawCoverage(ctx, scene, transform)
  if (scene.showLinks) {
    drawLinks(ctx, scene, transform)
  }
  drawPackets(ctx, scene, transform, now)
  drawNodes(ctx, scene, transform)
}
