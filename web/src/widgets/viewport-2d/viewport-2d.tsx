import type { LinkEntity } from '@/entities/link'
import type { NodeEntity } from '@/entities/node'
import type { PacketEntity } from '@/entities/packet-event'
import type { WorldState } from '@/shared/api'
import { CanvasViewport } from './canvas-viewport'
import styles from './viewport-2d.module.css'

interface Viewport2DProps {
  nodes: NodeEntity[]
  links: LinkEntity[]
  packets: PacketEntity[]
  world: WorldState
  range: number
  ready: boolean
  showLinks: boolean
  selectedNodeId: string | null
  selectedLinkId: string | null
  onSelectNode: (id: string) => void
  onSelectLink: (id: string | null) => void
}

export function Viewport2D(props: Viewport2DProps) {
  return (
    <div className={styles.viewport}>
      <CanvasViewport {...props} />
      <div className={styles.coordinates}>WORLD {props.world.width} × {props.world.height} u</div>
      <div className={styles.legend}>
        <span><i className={styles.reachable} />Reachable</span>
        <span><i className={styles.disrupted} />Disrupted</span>
        <span><i className={styles.packet} />Packet</span>
      </div>
      <div className={styles.hint}>Click to inspect · ← → to select nodes</div>
      {!props.ready && <div className={styles.empty}>Connecting to simulation…</div>}
      {props.ready && props.nodes.length === 0 && <div className={styles.empty}>No simulation nodes</div>}
    </div>
  )
}
