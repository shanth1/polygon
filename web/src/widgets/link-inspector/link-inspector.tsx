import type { LinkEntity } from '@/entities/link'
import { Badge } from '@/shared/ui'
import styles from './link-inspector.module.css'

interface LinkInspectorProps {
  links: LinkEntity[]
  selectedLinkId: string | null
  onSelect: (id: string | null) => void
}

export function LinkInspector({ links, selectedLinkId, onSelect }: LinkInspectorProps) {
  const link = links.find((item) => item.id === selectedLinkId) ?? null

  return (
    <section className={styles.panel}>
      <div className={styles.heading}>
        <div><span className={styles.eyebrow}>TOPOLOGY</span><h2>Link inspector</h2></div>
        {link && <Badge label={link.reachable ? 'reachable' : 'disrupted'} tone={link.reachable ? 'success' : 'danger'} />}
      </div>
      <select className={styles.select} aria-label="Inspected link" value={selectedLinkId ?? ''} onChange={(event) => onSelect(event.target.value || null)}>
        <option value="">Select a link</option>
        {links.map((item) => <option key={item.id} value={item.id}>{item.from} ↔ {item.to}</option>)}
      </select>
      {link ? (
        <dl className={styles.metrics}>
          <div><dt>Distance</dt><dd>{link.distance.toFixed(1)} u</dd></div>
          <div><dt>Link speed</dt><dd>{link.speedKbps} kbps</dd></div>
          <div><dt>Delay</dt><dd>{link.delayMs} ms</dd></div>
          <div><dt>Packet loss</dt><dd>{(link.loss * 100).toFixed(1)}%</dd></div>
        </dl>
      ) : (
        <p className={styles.placeholder}>Select a connection on the canvas or in the list to inspect its radio metrics.</p>
      )}
    </section>
  )
}
