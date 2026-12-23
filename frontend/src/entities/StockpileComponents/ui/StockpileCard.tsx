import { memo } from 'react'
import { Icon } from '@imumd/mcicons/react'
import chestMinecart from '@imumd/mcicons/definitions/chest-minecart'
import { AppCard } from '../../../shared/AppCard/ui/AppCard.tsx'
import { AppTitle } from '../../../shared/AppTitle/ui/AppTitle.tsx'
import { AppOverflowTitle } from '../../../shared/AppOverflowTitle/ui/AppOverflowTitle.tsx'
import { AppText } from '../../../shared/AppText/ui/AppText.tsx'
import AppTextButton from '../../../shared/AppTextButton/ui/AppTextButton.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import { formatUpdatedAt } from '../../../shared/lib/formatUpdatedAt.ts'
import styles from './StockpileCard.module.css'

export interface StockpileCardProps {
  dimension: string
  name: string
  coordinates: string
  className?: string
  onDetailsClick: () => void
  updatedAt: string
  itemCount: number
  itemTypeCount: number
}

export const StockpileCard = memo(function StockpileCard({
  dimension,
  name,
  coordinates,
  className,
  onDetailsClick,
  updatedAt,
  itemCount,
  itemTypeCount,
}: StockpileCardProps) {
  const rootClassName = className ? `${styles.root} ${className}` : styles.root
  const updatedAtLabel = formatUpdatedAt(updatedAt)

  return (
    <AppCard className={rootClassName}>
      <div className={styles.header}>
        <Icon icon={chestMinecart} size={40} className={styles.icon} />
        <AppText className={styles.dimension}>{dimension}</AppText>
      </div>
      <AppOverflowTitle level={2} className={styles.title}>
        {name}
      </AppOverflowTitle>
      <AppText className={styles.coordinates}>{coordinates}</AppText>
      <AppHorizontalLine className={styles.divider} />
      <div className={styles.counts}>
        <div className={styles.countBlock}>
          <AppTitle level={3} className={styles.countValue}>
            {itemCount}
          </AppTitle>
          <AppText className={styles.countCaption}>{'предметов'}</AppText>
        </div>
        <div className={styles.countBlockRight}>
          <AppTitle level={3} className={styles.countValue}>
            {itemTypeCount}
          </AppTitle>
          <AppText className={styles.countCaption}>{'типов'}</AppText>
        </div>
      </div>
      <div className={styles.action}>
        {updatedAtLabel && <AppText>{updatedAtLabel}</AppText>}
        <AppTextButton onClick={onDetailsClick}>{'Подробнее'}</AppTextButton>
      </div>
    </AppCard>
  )
})

export default StockpileCard