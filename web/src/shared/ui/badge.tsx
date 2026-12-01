import styles from './badge.module.css'

interface BadgeProps {
  label: string
  tone?: 'neutral' | 'success' | 'warning' | 'danger'
}

export function Badge({ label, tone = 'neutral' }: BadgeProps) {
  return <span className={`${styles.badge} ${styles[tone]}`}><span className={styles.dot} />{label}</span>
}
