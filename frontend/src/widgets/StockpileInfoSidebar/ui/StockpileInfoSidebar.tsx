import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import { formatCoordinates } from '../../../shared/lib/formatCoordinates.ts'
import { formatUpdatedAt } from '../../../shared/lib/formatUpdatedAt.ts'
import type { StockpileDTO } from '../../../shared/generated/dto.ts'
import styles from './StockpileInfoSidebar.module.css'

export interface StockpileInfoSidebarProps {
  stockpile: StockpileDTO
}

export function StockpileInfoSidebar({ stockpile }: StockpileInfoSidebarProps) {
  const hasIcon = stockpile.icon_name.trim() !== ''
  const hasDimension = stockpile.dimension.trim() !== ''
  const hasCoordinates =
    Number.isFinite(stockpile.x) &&
    Number.isFinite(stockpile.y) &&
    Number.isFinite(stockpile.z)
  const hasItemCount = Number.isFinite(stockpile.item_count)
  const hasItemTypeCount = Number.isFinite(stockpile.item_type_count)
  const updatedLabel = formatUpdatedAt(stockpile.updated_at)

  return (
    <AppCard className={styles.card}>
      <div className={styles.root}>
        <div className={styles.header}>
          {hasIcon && <AppMinecraftIcon name={stockpile.icon_name} size={40} />}
          <AppText className={styles.dimension}>
            {hasDimension ? stockpile.dimension : '—'}
          </AppText>
        </div>
        <AppText className={styles.coordinates}>
          {hasCoordinates ? formatCoordinates(stockpile.x, stockpile.y, stockpile.z) : '—'}
        </AppText>
        <AppHorizontalLine />
        <div className={styles.counts}>
          <div className={styles.countBlock}>
            <AppTitle level={3} className={styles.countValue}>
              {hasItemCount ? String(stockpile.item_count) : '—'}
            </AppTitle>
            <AppText className={styles.countCaption}>{'предметов'}</AppText>
          </div>
          <div className={styles.countBlockRight}>
            <AppTitle level={3} className={styles.countValue}>
              {hasItemTypeCount ? String(stockpile.item_type_count) : '—'}
            </AppTitle>
            <AppText className={styles.countCaption}>{'типов'}</AppText>
          </div>
        </div>
        <AppText className={styles.updated}>
          {updatedLabel || 'Дата обновления не указана'}
        </AppText>
      </div>
    </AppCard>
  )
}

export default StockpileInfoSidebar
