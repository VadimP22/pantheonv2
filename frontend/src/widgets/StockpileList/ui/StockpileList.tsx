import { memo, useCallback, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { StockpileDTO } from '../../../shared/generated/dto.ts'
import StockpileCard from '../../../entities/StockpileComponents/ui/StockpileCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppPaginator from '../../../shared/AppPaginator/ui/AppPaginator.tsx'
import { formatCoordinates } from '../../../shared/lib/formatCoordinates.ts'
import { useStockpiles } from '../hooks/useStockpiles.ts'
import styles from './StockpileList.module.css'

const PAGE_SIZE = 6

export interface StockpileListProps {
  className?: string
}

interface StockpileListItemProps {
  stockpile: StockpileDTO
  onDetails: (stockpileId: number) => void
}

const StockpileListItem = memo(function StockpileListItem({
  stockpile,
  onDetails,
}: StockpileListItemProps) {
  const handleDetails = useCallback(
    () => onDetails(stockpile.id),
    [onDetails, stockpile.id],
  )
  const coordinates = useMemo(
    () => formatCoordinates(stockpile.x, stockpile.y, stockpile.z),
    [stockpile.x, stockpile.y, stockpile.z],
  )
  return (
    <StockpileCard
      dimension={stockpile.dimension}
      name={stockpile.name}
      coordinates={coordinates}
      onDetailsClick={handleDetails}
      updatedAt={stockpile.updated_at}
      itemCount={stockpile.item_count}
      itemTypeCount={stockpile.item_type_count}
    />
  )
})

export function StockpileList({ className }: StockpileListProps) {
  const navigate = useNavigate()
  const [page, setPage] = useState(1)
  const handleDetails = useCallback(
    (stockpileId: number) => navigate(`/stockpiles/${stockpileId}`),
    [navigate],
  )
  const { data, isPending, isError, error, isFetching, refetch } = useStockpiles({
    page,
    pageSize: PAGE_SIZE,
  })
  const rootClassName = className ? `${styles.root} ${className}` : styles.root
  const stateClassName = className ? `${styles.state} ${className}` : styles.state

  if (isPending && !data) {
    return (
      <AppText role="status" className={rootClassName}>
        {'Загрузка складов…'}
      </AppText>
    )
  }

  if (isError) {
    return (
      <div className={stateClassName} role="alert">
        <AppText className={styles.stateText}>
          {`Не удалось загрузить склады: ${error.message}`}
        </AppText>
        <AppButton onClick={() => void refetch()} disabled={isFetching}>
          {'Повторить'}
        </AppButton>
      </div>
    )
  }

  if (data != null && data.total === 0) {
    return (
      <section className={rootClassName}>
        <AppText className={styles.emptyText}>{'Складов пока нет'}</AppText>
        <AppButton primary onClick={() => navigate('/stockpiles/create')}>
          {'Создать склад'}
        </AppButton>
      </section>
    )
  }

  const totalPages = data?.total_pages ?? 1
  const items = data?.items ?? []

  return (
    <section className={rootClassName}>
      <div className={styles.grid}>
        {items.map((stockpile) => (
          <StockpileListItem
            key={stockpile.id}
            stockpile={stockpile}
            onDetails={handleDetails}
          />
        ))}
      </div>
      {data != null && data.total > 0 && totalPages > 1 && (
        <AppPaginator page={page} totalPages={totalPages} onPageChange={setPage} />
      )}
    </section>
  )
}

export default StockpileList
