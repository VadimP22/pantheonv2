import { memo } from 'react'
import { AppMinecraftIcon } from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import InventorySlot from './InventorySlot.tsx'
import styles from './InventorySlotWithItem.module.css'

export interface InventorySlotWithItemProps {
  itemId?: string
  count?: number
  selected?: boolean
  onClick?: () => void
  ariaLabel?: string
}

export const InventorySlotWithItem = memo(function InventorySlotWithItem({
  itemId,
  count,
  selected = false,
  onClick,
  ariaLabel,
}: InventorySlotWithItemProps) {
  const showCount = count != null && count > 0
  const isInteractive = itemId != null && onClick != null

  return (
    <InventorySlot
      selected={selected}
      onClick={isInteractive ? onClick : undefined}
      ariaLabel={isInteractive ? (ariaLabel ?? `${itemId}, ${count ?? 0} шт.`) : undefined}
    >
      {itemId ? <AppMinecraftIcon name={itemId} size={48} /> : null}
      {showCount ? <span className={styles.count}>{count}</span> : null}
    </InventorySlot>
  )
})

export default InventorySlotWithItem
