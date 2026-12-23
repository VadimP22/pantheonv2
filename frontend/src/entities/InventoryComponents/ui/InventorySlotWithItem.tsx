import { memo } from 'react'
import { AppMinecraftIcon } from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import InventorySlot from './InventorySlot.tsx'
import styles from './InventorySlotWithItem.module.css'

export interface InventorySlotWithItemProps {
  itemId?: string
  count?: number
  selected?: boolean
  onClick?: () => void
}

export const InventorySlotWithItem = memo(function InventorySlotWithItem({
  itemId,
  count,
  selected = false,
  onClick,
}: InventorySlotWithItemProps) {
  const showCount = count != null && count > 0

  return (
    <InventorySlot selected={selected} onClick={onClick}>
      {itemId ? <AppMinecraftIcon name={itemId} size={48} /> : null}
      {showCount ? <span className={styles.count}>{count}</span> : null}
    </InventorySlot>
  )
})

export default InventorySlotWithItem
