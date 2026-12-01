import { useEffect, useRef, type KeyboardEvent, type MouseEvent } from 'react'
import type { LinkEntity } from '@/entities/link'
import type { NodeEntity } from '@/entities/node'
import type { PacketEntity } from '@/entities/packet-event'
import type { WorldState } from '@/shared/api'
import { drawScene } from './draw'
import { getViewTransform, pickLink, pickNode } from './geometry'
import styles from './viewport-2d.module.css'

interface CanvasViewportProps {
  nodes: NodeEntity[]
  links: LinkEntity[]
  packets: PacketEntity[]
  world: WorldState
  range: number
  showLinks: boolean
  selectedNodeId: string | null
  selectedLinkId: string | null
  onSelectNode: (id: string) => void
  onSelectLink: (id: string | null) => void
}

export function CanvasViewport(props: CanvasViewportProps) {
  const canvasRef = useRef<HTMLCanvasElement>(null)
  const latest = useRef(props)
  latest.current = props

  useEffect(() => {
    const canvas = canvasRef.current
    if (!canvas) {
      return
    }
    const context = canvas.getContext('2d')
    if (!context) {
      return
    }
    let width = 0
    let height = 0
    let ratio = 1
    let frame = 0
    const resize = () => {
      const bounds = canvas.getBoundingClientRect()
      width = bounds.width
      height = bounds.height
      ratio = Math.min(window.devicePixelRatio || 1, 2)
      canvas.width = Math.max(1, Math.round(width * ratio))
      canvas.height = Math.max(1, Math.round(height * ratio))
    }
    const render = () => {
      context.setTransform(ratio, 0, 0, ratio, 0, 0)
      context.clearRect(0, 0, width, height)
      drawScene(context, latest.current, width, height, Date.now())
      frame = requestAnimationFrame(render)
    }
    const observer = new ResizeObserver(resize)
    observer.observe(canvas)
    resize()
    render()
    return () => {
      observer.disconnect()
      cancelAnimationFrame(frame)
    }
  }, [])

  const select = (event: MouseEvent<HTMLCanvasElement>) => {
    const bounds = event.currentTarget.getBoundingClientRect()
    const point = { x: event.clientX - bounds.left, y: event.clientY - bounds.top }
    const transform = getViewTransform(bounds.width, bounds.height, props.world)
    const node = pickNode(point, props.nodes, transform)
    if (node) {
      props.onSelectNode(node.id)
      return
    }
    const link = props.showLinks ? pickLink(point, props.links, props.nodes, transform) : null
    props.onSelectLink(link?.id ?? null)
  }

  const navigateNodes = (event: KeyboardEvent<HTMLCanvasElement>) => {
    if (event.key !== 'ArrowLeft' && event.key !== 'ArrowRight' || props.nodes.length === 0) {
      return
    }
    event.preventDefault()
    const current = props.nodes.findIndex((node) => node.id === props.selectedNodeId)
    const direction = event.key === 'ArrowRight' ? 1 : -1
    const next = (current + direction + props.nodes.length) % props.nodes.length
    props.onSelectNode(props.nodes[next].id)
  }

  return (
    <canvas
      ref={canvasRef}
      className={styles.canvas}
      aria-label="Interactive network topology. Use left and right arrows to select nodes."
      tabIndex={0}
      onClick={select}
      onKeyDown={navigateNodes}
    />
  )
}
