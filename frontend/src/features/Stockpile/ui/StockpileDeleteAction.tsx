import { useCallback, useState } from 'react'
import type { MouseEvent } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import type { StockpileDTO } from '../../../shared/generated/dto.ts'
import DeleteStockpileDialog from './DeleteStockpileDialog.tsx'
import styles from './StockpileDeleteAction.module.css'

export interface StockpileDeleteActionProps {
  stockpile: Pick<StockpileDTO, 'id' | 'name'>
}

export function StockpileDeleteAction({ stockpile }: StockpileDeleteActionProps) {
  const [open, setOpen] = useState(false)
  const [returnFocusTarget, setReturnFocusTarget] = useState<HTMLElement | null>(null)

  const handleOpen = useCallback((event: MouseEvent<HTMLButtonElement>) => {
    setReturnFocusTarget(event.currentTarget)
    setOpen(true)
  }, [])

  const handleClose = useCallback(() => {
    setOpen(false)
  }, [])

  return (
    <>
      <AppButton className={styles.trigger} onClick={handleOpen}>
        {'Удалить'}
      </AppButton>
      {open && (
        <DeleteStockpileDialog
          stockpile={stockpile}
          onClose={handleClose}
          returnFocusTarget={returnFocusTarget}
        />
      )}
    </>
  )
}

export default StockpileDeleteAction
