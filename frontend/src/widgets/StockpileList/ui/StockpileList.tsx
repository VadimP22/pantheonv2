import { memo, useCallback, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { StockpileDTO } from '../../../shared/generated/dto.ts'
import StockpileCard from '../../../entities/StockpileComponents/ui/StockpileCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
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
  const { data, isPending, isError, error } = useStockpiles({ page, pageSize: PAGE_SIZE })
  const rootClassName = className ? `${styles.root} ${className}` : styles.root

  if (isPending && !data) {
    return <AppText className={rootClassName}>{'Загрузка складов…'}</AppText>
  }

  if (isError) {
    return (
      <AppText className={rootClassName}>
        {`Не удалось загрузить склады: ${error.message}`}
      </AppText>
    )
  }

  const totalPages = data?.total_pages ?? 1

  return (
    <section className={rootClassName}>
      <div className={styles.grid}>
        {(data?.items ?? []).map((stockpile) => (
          <StockpileListItem
            key={stockpile.id}
            stockpile={stockpile}
            onDetails={handleDetails}
          />
        ))}
      </div>
      <AppPaginator page={page} totalPages={totalPages} onPageChange={setPage} />
    </section>
  )
}

export default StockpileList
