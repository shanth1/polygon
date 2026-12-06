import { useMemo } from 'react'
import { getUniqueLinks, useLinkStore } from '@/entities/link'
import { useNodeStore } from '@/entities/node'
import { useSimulationConfigStore } from '@/entities/simulation-config'
import { ChaosControls } from '@/features/chaos-controls'
import { PingNode } from '@/features/ping-node'
import { SimulationPlayback } from '@/features/simulation-playback'
import { Badge } from '@/shared/ui'
import styles from './control-page.module.css'

export function ControlPage() {
  const nodeCount = useNodeStore((state) => state.order.length)
  const linkMap = useLinkStore((state) => state.links)
  const status = useSimulationConfigStore((state) => state.status)
  const world = useSimulationConfigStore((state) => state.world)
  const links = useMemo(() => getUniqueLinks(Object.values(linkMap)), [linkMap])
  const reachable = links.filter((link) => link.reachable).length

  return (
    <div className={styles.page}>
      <div className={styles.titleRow}>
        <div>
          <span className={styles.eyebrow}>CONTROL PLANE / RUNTIME</span>
          <h1>Simulation control</h1>
          <p>Adjust the radio medium and run diagnostics without leaving the live session.</p>
        </div>
        <Badge label={status} tone={status === 'running' ? 'success' : 'neutral'} />
      </div>
      <div className={styles.stats}>
        <div><span>Simulation</span><strong>{status}</strong></div>
        <div><span>Active nodes</span><strong>{nodeCount}</strong></div>
        <div><span>Reachable links</span><strong>{reachable} / {links.length}</strong></div>
        <div><span>World bounds</span><strong>{world.width} × {world.height} u</strong></div>
      </div>
      <section className={styles.card}>
        <div className={styles.cardHeading}>
          <div><span className={styles.sectionIndex}>01</span><div><h2>Playback</h2><p>Start, pause or restore the initial node positions.</p></div></div>
          <SimulationPlayback />
        </div>
      </section>
      <section className={styles.card}>
        <div className={styles.cardHeading}>
          <div><span className={styles.sectionIndex}>02</span><div><h2>Mobility & radio medium</h2><p>Parameter updates are validated and applied by Polygon Core.</p></div></div>
        </div>
        <ChaosControls />
      </section>
      <section className={styles.card}>
        <div className={styles.cardHeading}>
          <div><span className={styles.sectionIndex}>03</span><div><h2>Simulated ping</h2><p>Run mock ICMP diagnostics against the current radio topology.</p></div></div>
        </div>
        <PingNode />
      </section>
    </div>
  )
}
