import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppProgressBar from '../../../shared/AppProgressBar/ui/AppProgressBar.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import { formatCount } from '../../../shared/lib/formatCount.ts'
import { useTaskStockpile } from '../hooks/useTaskStockpile.ts'
import styles from './TaskRow.module.css'

export interface TaskRowProps {
  /** Название задачи. */
  name: string
  /** Имя minecraft-иконки (task.icon_item_name). */
  iconItemName: string
  /** Признак чек-лист-задачи. */
  isCheckbox: boolean
  /** Признак выполнения (для чек-лист-задач). */
  done?: boolean
  /** Текущее количество (для ресурсной задачи). */
  itemCount?: number
  /** Целевое количество (для ресурсной задачи). */
  targetItemCount?: number
  /** Идентификатор целевого склада; undefined — склад не задан. */
  stockpileId?: number
}

/**
 * Строка задачи в списке проекта: иконка, название со складом, количество над
 * шкалой и неинтерактивный маркер (стрелка / галочка / пустой чекбокс). Для
 * чек-лист-задач вместо количества выводится статус, а шкала заполняется на 100%
 * при выполнении.
 */
export function TaskRow({
  name,
  iconItemName,
  isCheckbox,
  done,
  itemCount,
  targetItemCount,
  stockpileId,
}: TaskRowProps) {
  const targetStockpileId = stockpileId ?? 0
  const { data: stockpile } = useTaskStockpile(targetStockpileId)

  const stockpileLabel =
    targetStockpileId > 0 ? (stockpile?.name ?? `Склад #${targetStockpileId}`) : 'Нет склада'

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

  const marker = isCheckbox ? (done ? '✓' : '☐') : '→'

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
      <span className={styles.marker} aria-hidden="true">
        {marker}
      </span>
    </div>
  )
}

export default TaskRow
