import { memo } from 'react'
import type { ReactNode } from 'react'
import styles from './InventorySlot.module.css'

export interface InventorySlotProps {
  children?: ReactNode
  selected?: boolean
  onClick?: () => void
  ariaLabel?: string
}

export const InventorySlot = memo(function InventorySlot({
  children,
  selected = false,
  onClick,
  ariaLabel,
}: InventorySlotProps) {
  const rootClassName = selected ? `${styles.root} ${styles.selected}` : styles.root
  const content = (
    <>
      <span className={`${styles.edge} ${styles.edgeTop}`} aria-hidden="true" />
      <span className={`${styles.edge} ${styles.edgeBottom}`} aria-hidden="true" />
      <div className={styles.slot}>{children}</div>
    </>
  )

  if (onClick == null) {
    return <div className={rootClassName}>{content}</div>
  }

  return (
    <button
      type="button"
      className={`${rootClassName} ${styles.interactive}`}
      aria-pressed={selected}
      aria-label={ariaLabel}
      onClick={onClick}
    >
      {content}
    </button>
  )
})

export default InventorySlot
