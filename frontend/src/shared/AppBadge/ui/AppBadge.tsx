import type { AppBadgeProps } from './AppBadge.types'
import styles from './AppBadge.module.css'

/**
 * Чип приоритета проекта.
 * 1 → «Низкий», 2 → «Средний», 3 → «Высокий»; прочее → null (не рендерится).
 */
export function AppBadge({ priority }: AppBadgeProps) {
  if (priority === 1) return <span className={`${styles.root} ${styles.nizkiy}`}>Низкий</span>
  if (priority === 2) return <span className={`${styles.root} ${styles.sredniy}`}>Средний</span>
  if (priority === 3) return <span className={`${styles.root} ${styles.vysokiy}`}>Высокий</span>
  return null
}

export default AppBadge
