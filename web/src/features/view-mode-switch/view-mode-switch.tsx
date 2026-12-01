import styles from './view-mode-switch.module.css'

export function ViewModeSwitch() {
  return (
    <div className={styles.switch} aria-label="View mode">
      <button type="button" className={styles.active} aria-pressed="true">2D</button>
      <button type="button" className={styles.disabled} disabled title="3D rendering is not available in MVP">3D</button>
    </div>
  )
}
