import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { SimulationPlayback } from '@/features/simulation-playback'
import styles from './control-toolbar.module.css'

export function ControlToolbar({ children }: { children?: ReactNode }) {
  return (
    <div className={styles.toolbar}>
      <SimulationPlayback />
      <div className={styles.actions}>
        {children}
        <Link className={styles.link} to="/control" target="_blank" rel="noreferrer">Open control ↗</Link>
      </div>
    </div>
  )
}
