import { NavLink, Outlet, useMatch } from 'react-router-dom'
import { useSimulationConfigStore } from '@/entities/simulation-config'
import { ViewModeSwitch } from '@/features/view-mode-switch'
import { Badge } from '@/shared/ui'
import styles from './app-layout.module.css'

export function AppLayout() {
  const status = useSimulationConfigStore((state) => state.status)
  const connection = useSimulationConfigStore((state) => state.connection)
  const error = useSimulationConfigStore((state) => state.error)
  const viewer = useMatch('/control') === null

  return (
    <div className={`${styles.shell} ${viewer ? styles.viewerShell : ''}`}>
      <header className={styles.header}>
        <NavLink to="/" className={styles.brand} aria-label="Polygon viewer">
          <span className={styles.mark}>P</span>
          <span><strong>POLYGON</strong><small>Network emulation</small></span>
        </NavLink>
        <nav className={styles.nav} aria-label="Main navigation">
          <NavLink to="/" end className={({ isActive }) => isActive ? styles.active : ''}>Viewer</NavLink>
          <NavLink to="/control" className={({ isActive }) => isActive ? styles.active : ''}>Control</NavLink>
        </nav>
        <div className={styles.telemetry}>
          <ViewModeSwitch />
          <Badge label="mock · no containers" tone="warning" />
          <Badge label={status} tone={status === 'running' ? 'success' : 'neutral'} />
          <Badge label={connection} tone={connection === 'connected' ? 'success' : 'warning'} />
        </div>
      </header>
      {error && <div className={styles.error} role="alert">{error}</div>}
      <main className={`${styles.main} ${viewer ? styles.viewerMain : ''}`}><Outlet /></main>
      <footer className={styles.footer}><span>POLYGON / MVP</span><span>MOCK RUNTIME · SIMULATED ICMP · VIRTUAL MEDIUM</span></footer>
    </div>
  )
}
