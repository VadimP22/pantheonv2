import { useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { AppCard } from '../../../shared/AppCard/ui/AppCard.tsx'
import { AppOverflowTitle } from '../../../shared/AppOverflowTitle/ui/AppOverflowTitle.tsx'
import { AppText } from '../../../shared/AppText/ui/AppText.tsx'
import { AppProgressBar } from '../../../shared/AppProgressBar/ui/AppProgressBar.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppTextButton from '../../../shared/AppTextButton/ui/AppTextButton.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import styles from './TaskCard.module.css'

export interface TaskCardProps {
  name: string
  description?: string
  iconItemName: string
  isCheckbox: boolean
  itemCount?: number
  targetItemCount?: number
  done?: boolean
  className?: string
  stockpileId?: number
  stockpileName?: string
  taskId?: number
  onDepositClick?: () => void
  onCompleteClick?: () => void
}

export function TaskCard({
  name,
  description,
  iconItemName,
  isCheckbox,
  itemCount,
  targetItemCount,
  done,
  className,
  stockpileId,
  stockpileName,
  taskId,
  onDepositClick,
  onCompleteClick,
}: TaskCardProps) {
  const navigate = useNavigate()
  const clickable = taskId != null && taskId > 0
  const rootClassName = className ? `${styles.root} ${className}` : styles.root
  const targetStockpileId = stockpileId ?? 0
  const progress = targetItemCount && targetItemCount > 0
    ? Math.round(((itemCount ?? 0) / targetItemCount) * 100)
    : 0
  const stockpileLabel = stockpileName ?? `Склад #${targetStockpileId}`
  const handleStockpileClick = useCallback(() => {
    navigate(`/stockpiles/${targetStockpileId}`)
  }, [navigate, targetStockpileId])
  const handleOpenClick = useCallback(() => {
    if (taskId != null) {
      navigate(`/tasks/${taskId}`)
    }
  }, [navigate, taskId])

  return (
    <AppCard className={rootClassName}>
      <div className={styles.header}>
        <div className={styles.icon}>
          <AppMinecraftIcon name={iconItemName} size={40} title={name} />
        </div>
        {onDepositClick || onCompleteClick ? (
          <div className={styles.deposit}>
            {onCompleteClick && (
              <AppTextButton onClick={onCompleteClick}>
                {done ? 'Снять выполнение' : 'Завершить'}
              </AppTextButton>
            )}
            {onDepositClick && (
              <AppTextButton onClick={onDepositClick}>
                {'Внести'}
              </AppTextButton>
            )}
          </div>
        ) : null}
      </div>
      <AppOverflowTitle level={2} className={styles.title}>
        {name}
      </AppOverflowTitle>
      {description && <AppText className={styles.description}>{description}</AppText>}
      <AppHorizontalLine className={styles.divider} />
      <div className={styles.statusRow}>
        {isCheckbox ? (
          <AppText className={done ? styles.statusDone : styles.statusPending}>
            {done ? 'Выполнено' : 'Не выполнено'}
          </AppText>
        ) : (
          <div className={styles.progress}>
            <AppProgressBar value={progress} />
            <AppText className={styles.progressCaption}>
              {itemCount ?? 0} / {targetItemCount ?? 0}
            </AppText>
          </div>
        )}
      </div>
      <div className={styles.bottom}>
        {targetStockpileId > 0 ? (
          <AppTextButton
            className={styles.stockpileLink}
            onClick={handleStockpileClick}
          >
            {stockpileLabel}
          </AppTextButton>
        ) : (
          <AppText className={styles.noStockpile}>{'Нет склада'}</AppText>
        )}
        {clickable && (
          <AppTextButton onClick={handleOpenClick}>
            {'Открыть'}
          </AppTextButton>
        )}
      </div>
    </AppCard>
  )
}

export default TaskCard
