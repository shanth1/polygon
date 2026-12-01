import { useEffect, useMemo, useState } from 'react'
import { getUniqueLinks, useLinkStore } from '@/entities/link'
import { useNodeStore } from '@/entities/node'
import { usePacketStore } from '@/entities/packet-event'
import { useSimulationConfigStore } from '@/entities/simulation-config'
import { LinkOverlayToggle } from '@/features/link-overlay-toggle'
import { ControlToolbar } from '@/widgets/control-toolbar'
import { LinkInspector } from '@/widgets/link-inspector'
import { NodeLogsPanel } from '@/widgets/node-logs-panel'
import { Viewport2D } from '@/widgets/viewport-2d'
import styles from './viewer-page.module.css'

export function ViewerPage() {
  const nodeMap = useNodeStore((state) => state.nodes)
  const nodeOrder = useNodeStore((state) => state.order)
  const linkMap = useLinkStore((state) => state.links)
  const packets = usePacketStore((state) => state.packets)
  const world = useSimulationConfigStore((state) => state.world)
  const range = useSimulationConfigStore((state) => state.params.range)
  const ready = useSimulationConfigStore((state) => state.ready)
  const [selectedNodeId, setSelectedNodeId] = useState<string | null>(null)
  const [selectedLinkId, setSelectedLinkId] = useState<string | null>(null)
  const [showLinks, setShowLinks] = useState(true)
  const nodes = useMemo(() => nodeOrder.map((id) => nodeMap[id]), [nodeMap, nodeOrder])
  const links = useMemo(() => getUniqueLinks(Object.values(linkMap)), [linkMap])

  useEffect(() => {
    if (nodes.length === 0) {
      setSelectedNodeId(null)
    } else if (!selectedNodeId || !nodeMap[selectedNodeId]) {
      setSelectedNodeId(nodes[0].id)
    }
    if (selectedLinkId && !links.some((link) => link.id === selectedLinkId)) {
      setSelectedLinkId(null)
    }
  }, [links, nodeMap, nodes, selectedLinkId, selectedNodeId])

  const selectNode = (id: string) => {
    setSelectedNodeId(id)
    setSelectedLinkId(null)
  }

  return (
    <div className={styles.page}>
      <div className={styles.titleRow}>
        <div>
          <span className={styles.eyebrow}>SIMULATION / LIVE</span>
          <h1>Network topology</h1>
          <p>Real-time radio proximity, link quality and container traffic.</p>
        </div>
        <div className={styles.summary}>
          <div><strong>{nodes.length}</strong><span>Nodes</span></div>
          <div><strong>{links.filter((link) => link.reachable).length}</strong><span>Reachable</span></div>
          <div><strong>{range} u</strong><span>Radio range</span></div>
        </div>
      </div>
      <div className={styles.layout}>
        <section className={styles.viewportCard}>
          <ControlToolbar><LinkOverlayToggle enabled={showLinks} onChange={setShowLinks} /></ControlToolbar>
          <Viewport2D
            nodes={nodes}
            links={links}
            packets={packets}
            world={world}
            range={range}
            ready={ready}
            showLinks={showLinks}
            selectedNodeId={selectedNodeId}
            selectedLinkId={selectedLinkId}
            onSelectNode={selectNode}
            onSelectLink={setSelectedLinkId}
          />
        </section>
        <aside className={styles.sidebar}>
          <LinkInspector links={links} selectedLinkId={selectedLinkId} onSelect={setSelectedLinkId} />
          <NodeLogsPanel node={selectedNodeId ? nodeMap[selectedNodeId] : null} />
        </aside>
      </div>
    </div>
  )
}
