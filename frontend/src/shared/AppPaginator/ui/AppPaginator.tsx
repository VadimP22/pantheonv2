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
  useEffect(() => {
    const target = Math.min(page, Math.max(1, totalPages))
    if (page !== target) {
      onPageChange(target)
    }
  }, [page, totalPages, onPageChange])

  if (totalPages <= 1) return null

  const rootClassName = className ? `${styles.paginator} ${className}` : styles.paginator

  return (
    <nav className={rootClassName} aria-label="Пагинация">
      <AppButton disabled={page <= 1} onClick={() => onPageChange(Math.max(1, page - 1))}>
        {'‹ Назад'}
      </AppButton>
      <AppText className={styles.pageIndicator}>
        {page} / {totalPages}
      </AppText>
      <AppButton
        primary
        disabled={page >= totalPages}
        onClick={() => onPageChange(Math.min(totalPages, page + 1))}
      >
        {'Вперёд ›'}
      </AppButton>
    </nav>
  )
}

export default AppPaginator
