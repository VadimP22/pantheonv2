import { useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppTextButton from '../../../shared/AppTextButton/ui/AppTextButton.tsx'
import AppNumericInput from '../../../shared/AppNumericInput/ui/AppNumericInput.tsx'
import AppProgressBar from '../../../shared/AppProgressBar/ui/AppProgressBar.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppBadge from '../../../shared/AppBadge/ui/AppBadge.tsx'
import InventorySlotWithItem from '../../../entities/InventoryComponents/ui/InventorySlotWithItem.tsx'
import { useTask } from '../../../features/Task/hooks/useTask.ts'
import { useDepositTask } from '../../../features/Task/hooks/useDepositTask.ts'
import { useParticipantCount } from '../../../features/Task/hooks/useParticipantCount.ts'
import { useMyParticipation } from '../../../features/Task/hooks/useMyParticipation.ts'
import { useToggleParticipation } from '../../../features/Task/hooks/useToggleParticipation.ts'
import { useTaskStockpile } from '../../../entities/TaskComponents/hooks/useTaskStockpile.ts'
import { useTaskProject } from '../../../entities/TaskComponents/hooks/useTaskProject.ts'
import { useItemLocalization } from '../../../features/localization/hooks/useItemLocalization.ts'
import { formatCoordinates } from '../../../shared/lib/formatCoordinates.ts'
import {
  STACK_SIZE,
  formatCount,
  formatItems,
  formatStacks,
} from '../../../shared/lib/formatCount.ts'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import styles from './TaskOverviewPage.module.css'

/** Идентификатор формы, чтобы кнопка «Внести» могла её сабмитить. */
const FORM_ID = 'deposit-task-form'

/** Быстрые прибавки к вводимому количеству. */
const QUICK_ADD = [64, 128, 256, 512]

/** Страница обзора задачи: цель, компактное внесение ресурса и привязки. */
export function TaskOverviewPage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const isValidId = Number.isFinite(id) && id > 0

  const { data: task, isError, error } = useTask(id)
  const [countText, setCountText] = useState('1')

  const description = !isValidId
    ? 'Некорректный идентификатор задачи.'
    : isError
      ? `Не удалось загрузить задачу: ${error.message}`
      : task
        ? task.description !== ''
          ? task.description
          : 'Описание не задано.'
        : 'Загрузка данных задачи…'

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Задачи / Обзор"
        title={task?.name ?? 'Обзор задачи'}
        description={description}
        actions={
          isValidId && task ? (
            <>
              <ParticipantButton taskId={id} />
              <AppButton onClick={() => navigate('/tasks')}>{'К задачам'}</AppButton>
            </>
          ) : (
            <AppButton onClick={() => navigate('/tasks')}>{'К задачам'}</AppButton>
          )
        }
      />
      {task && (
        <div className={styles.layout}>
          <div className={styles.main}>
            <GoalBlock task={task} />
            <DepositBlock id={id} task={task} countText={countText} onChangeCount={setCountText} />
          </div>
          <aside className={styles.aside}>
            <StockpileRefCard stockpileId={task.stockpile_id ?? undefined} />
            <ProjectRefCard projectId={task.project_id ?? undefined} />
            <ParticipantCountCard taskId={id} />
          </aside>
        </div>
      )}
    </section>
  )
}

/** Блок «Цель задачи»: ресурс — иконка/имя/прогресс; чекбокс — статус. */
function GoalBlock({ task }: { task: TaskDTO }) {
  const isCheckbox = task.is_checkbox
  const iconName = isCheckbox ? task.icon_item_name : task.item_id
  const { data: localization } = useItemLocalization(isCheckbox ? null : task.item_id)

  if (isCheckbox) {
    return (
      <AppCard>
        <AppTitle level={2} className={styles.blockTitle}>
          {'Цель задачи'}
        </AppTitle>
        <div className={styles.goal}>
          <InventorySlotWithItem itemId={iconName} />
          <AppText className={task.done ? styles.statusDone : styles.statusPending}>
            {task.done ? 'Выполнено' : 'Не выполнено'}
          </AppText>
        </div>
      </AppCard>
    )
  }

  const hasTarget = task.target_item_count > 0
  const progress = hasTarget ? Math.round((task.item_count / task.target_item_count) * 100) : 0
  const remaining = hasTarget ? Math.max(0, task.target_item_count - task.item_count) : 0

  return (
    <AppCard>
      <AppTitle level={2} className={styles.blockTitle}>
        {'Цель задачи'}
      </AppTitle>
      <div className={styles.goal}>
        <InventorySlotWithItem itemId={task.item_id} />
        <div className={styles.goalInfo}>
          <AppTitle level={3} className={styles.itemName}>
            {localization?.item_name ?? task.item_id}
          </AppTitle>
          <AppText className={styles.goalCount}>
            {`${formatCount(task.item_count)} / ${formatCount(task.target_item_count)}`}
          </AppText>
          <AppProgressBar value={progress} />
          <AppText className={styles.goalCaption}>
            {remaining > 0
              ? `Осталось ${formatCount(remaining)} шт. · ${formatStacks(Math.ceil(remaining / STACK_SIZE))}`
              : 'Цель достигнута'}
          </AppText>
        </div>
      </div>
    </AppCard>
  )
}

/** Блок «Внесение в задачу»: форма, либо подсказка для чекбокса / без склада. */
function DepositBlock({
  id,
  task,
  countText,
  onChangeCount,
}: {
  id: number
  task: TaskDTO
  countText: string
  onChangeCount: (value: string) => void
}) {
  const { mutate, isPending, isError, error } = useDepositTask(id)

  if (task.is_checkbox) {
    return (
      <AppCard>
        <AppTitle level={2} className={styles.blockTitle}>
          {'Внесение в задачу'}
        </AppTitle>
        <AppText className={styles.hint}>
          {'Это задача-чекбокс, внесение ресурсов недоступно.'}
        </AppText>
      </AppCard>
    )
  }

  if (task.stockpile_id == null) {
    return (
      <AppCard>
        <AppTitle level={2} className={styles.blockTitle}>
          {'Внесение в задачу'}
        </AppTitle>
        <AppText className={styles.hint}>
          {'У задачи не задан целевой склад — внесение ресурсов недоступно.'}
        </AppText>
      </AppCard>
    )
  }

  const parsed = Number(countText)
  const count = Number.isFinite(parsed) ? Math.floor(parsed) : 0

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    mutate({ count }, { onSuccess: () => onChangeCount('1') })
  }
  const addToCount = (delta: number) => onChangeCount(String(Math.max(0, count) + delta))

  return (
    <AppCard>
      <AppTitle level={2} className={styles.blockTitle}>
        {'Внесение в задачу'}
      </AppTitle>
      <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
        <div className={styles.preview}>
          <InventorySlotWithItem itemId={task.item_id} count={count} />
        </div>
        <div className={styles.field}>
          <AppText className={styles.label}>{'Количество'}</AppText>
          <AppNumericInput value={countText} onChange={(e) => onChangeCount(e.target.value)} />
        </div>
        <div className={styles.quickAdd}>
          {QUICK_ADD.map((delta) => (
            <AppButton key={delta} onClick={() => addToCount(delta)}>{`+${delta}`}</AppButton>
          ))}
        </div>
        <AppText className={styles.caption}>
          {`${formatItems(count)} = ${formatStacks(Math.floor(count / STACK_SIZE))}`}
        </AppText>
        <AppButton primary type="submit" form={FORM_ID} disabled={isPending || count < 1}>
          {'Внести'}
        </AppButton>
        {isError && <AppText className={styles.error}>{`Ошибка: ${error?.message}`}</AppText>}
      </form>
    </AppCard>
  )
}

/** Карточка склада задачи: имя, измерение, координаты и ссылка на склад. */
function StockpileRefCard({ stockpileId }: { stockpileId?: number }) {
  const navigate = useNavigate()
  const { data, isPending, isError } = useTaskStockpile(stockpileId)

  if (stockpileId == null) {
    return (
      <AppCard secondary>
        <AppText>{'Нет склада'}</AppText>
      </AppCard>
    )
  }
  if (isPending) {
    return (
      <AppCard>
        <AppText>{'Загрузка склада…'}</AppText>
      </AppCard>
    )
  }
  if (isError || !data) {
    return (
      <AppCard secondary>
        <AppText>{'Не удалось загрузить склад.'}</AppText>
      </AppCard>
    )
  }
  return (
    <AppCard>
      <AppTitle level={2} className={styles.blockTitle}>
        {data.name}
      </AppTitle>
      <AppText className={styles.refMeta}>{data.dimension}</AppText>
      <AppText className={styles.refMeta}>{formatCoordinates(data.x, data.y, data.z)}</AppText>
      <AppTextButton onClick={() => navigate(`/stockpiles/${stockpileId}`)}>
        {'Подробнее'}
      </AppTextButton>
    </AppCard>
  )
}

/** Карточка проекта задачи: иконка, имя, бейдж приоритета (без ссылки). */
function ProjectRefCard({ projectId }: { projectId?: number }) {
  const { data, isPending, isError } = useTaskProject(projectId)

  if (projectId == null) {
    return (
      <AppCard secondary>
        <AppText>{'Нет проекта'}</AppText>
      </AppCard>
    )
  }
  if (isPending) {
    return (
      <AppCard>
        <AppText>{'Загрузка проекта…'}</AppText>
      </AppCard>
    )
  }
  if (isError || !data) {
    return (
      <AppCard secondary>
        <AppText>{'Не удалось загрузить проект.'}</AppText>
      </AppCard>
    )
  }
  return (
    <AppCard>
      <div className={styles.projectHeader}>
        <AppMinecraftIcon name={data.icon_id} size={40} />
        <AppBadge priority={data.priority} />
      </div>
      <AppTitle level={2} className={styles.blockTitle}>
        {data.name}
      </AppTitle>
    </AppCard>
  )
}

/** Кнопка участия в задаче: переключает статус текущего пользователя. */
function ParticipantButton({ taskId }: { taskId: number }) {
  const { data: status, isPending, isError: isStatusError, error: statusError } = useMyParticipation(taskId)
  const { mutate, isPending: isToggling, isError: isToggleError, error: toggleError } = useToggleParticipation(taskId)
  const joined = status?.is_participant ?? false
  const errorMessage = isToggleError ? toggleError?.message : isStatusError ? statusError?.message : null

  return (
    <>
      <AppButton
        primary={!joined}
        disabled={isPending || isToggling}
        onClick={() => mutate(!joined)}
      >
        {joined ? 'Перестать участвовать' : 'Участвовать'}
      </AppButton>
      {errorMessage != null && <AppText className={styles.error}>{`Ошибка: ${errorMessage}`}</AppText>}
    </>
  )
}

/** Карточка числа участников задачи; лоадер и ошибка — как у соседних карточек. */
function ParticipantCountCard({ taskId }: { taskId: number }) {
  const { data, isPending, isError } = useParticipantCount(taskId)

  if (isPending) {
    return (
      <AppCard>
        <AppText>{'Загрузка участников…'}</AppText>
      </AppCard>
    )
  }
  if (isError || !data) {
    return (
      <AppCard secondary>
        <AppText>{'Не удалось загрузить участников.'}</AppText>
      </AppCard>
    )
  }
  return (
    <AppCard>
      <AppTitle level={2} className={styles.blockTitle}>{String(data.count)}</AppTitle>
      <AppText className={styles.refMeta}>{'Участников'}</AppText>
    </AppCard>
  )
}

export default TaskOverviewPage
