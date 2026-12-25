import { useEffect } from 'react'
import AppButton from '../../AppButton/ui/AppButton.tsx'
import AppText from '../../AppText/ui/AppText.tsx'
import styles from './AppPaginator.module.css'

export interface AppPaginatorProps {
  page: number
  totalPages: number
  onPageChange: (page: number) => void
  className?: string
}

export function AppPaginator({ page, totalPages, onPageChange, className }: AppPaginatorProps) {
  const target = Math.min(Math.max(1, page), Math.max(1, totalPages))

  useEffect(() => {
    if (page !== target) {
      onPageChange(target)
    }
  }, [page, onPageChange, target, totalPages])

  if (totalPages <= 1) return null

  const rootClassName = className ? `${styles.paginator} ${className}` : styles.paginator

  return (
    <nav className={rootClassName} aria-label="Пагинация">
      <AppButton disabled={target <= 1} onClick={() => onPageChange(Math.max(1, target - 1))}>
        {'‹ Назад'}
      </AppButton>
      <AppText className={styles.pageIndicator}>
        {target} / {totalPages}
      </AppText>
      <AppButton
        primary
        disabled={target >= totalPages}
        onClick={() => onPageChange(Math.min(totalPages, target + 1))}
      >
        {'Вперёд ›'}
      </AppButton>
    </nav>
  )
}

export default AppPaginator
