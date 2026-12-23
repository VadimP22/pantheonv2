import { useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppProgressBar from '../../../shared/AppProgressBar/ui/AppProgressBar.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextButton from '../../../shared/AppTextButton/ui/AppTextButton.tsx'
import { formatCount } from '../../../shared/lib/formatCount.ts'
import styles from './TaskRow.module.css'

export interface TaskRowProps {
  taskId: number
  name: string
  iconItemName: string
  isCheckbox: boolean
  done?: boolean
  itemCount?: number
  targetItemCount?: number
  stockpileId?: number
  stockpileName?: string
}

export function TaskRow({
  taskId,
  name,
  iconItemName,
  isCheckbox,
  done,
  itemCount,
  targetItemCount,
  stockpileId,
  stockpileName,
}: TaskRowProps) {
  const navigate = useNavigate()
  const targetStockpileId = stockpileId ?? 0

  const stockpileLabel =
    targetStockpileId > 0
      ? (stockpileName ?? `Склад #${targetStockpileId}`)
      : 'Нет склада'

  const countLabel = isCheckbox
    ? done
      ? 'Чек-лист · выполнено'
      : 'Чек-лист · не выполнено'
    : `${formatCount(itemCount ?? 0)} / ${formatCount(targetItemCount ?? 0)}`

  const progress = isCheckbox
    ? done
      ? 100
      : 0
    : targetItemCount && targetItemCount > 0
      ? Math.round(((itemCount ?? 0) / targetItemCount) * 100)
      : 0
  const handleOpen = useCallback(() => {
    navigate(`/tasks/${taskId}`)
  }, [navigate, taskId])

  return (
    <div className={styles.root}>
      <div className={styles.main}>
        <AppMinecraftIcon name={iconItemName} size={32} title={name} />
        <div className={styles.text}>
          <AppText className={styles.name}>{name}</AppText>
          <AppText className={styles.stockpile}>{stockpileLabel}</AppText>
        </div>
      </div>
      <div className={styles.progress}>
        <AppText className={styles.count}>{countLabel}</AppText>
        <AppProgressBar
          value={progress}
          className={styles.bar}
          ariaLabel={`Прогресс задачи ${name}`}
        />
      </div>
      <AppTextButton
        className={styles.action}
        aria-label={`Перейти к задаче ${name}`}
        onClick={handleOpen}
      >
        {'Перейти'}
      </AppTextButton>
    </div>
  )
}

export default TaskRow
