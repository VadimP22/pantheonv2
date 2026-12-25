import { memo, useCallback, useState } from 'react'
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
import { useUpdateTask } from '../../../features/Task/hooks/useUpdateTask.ts'
import { TaskProjectLinkAction } from '../../../features/TaskProjectLink/ui/TaskProjectLinkAction.tsx'
import TaskDeleteAction from '../../../features/Task/ui/TaskDeleteAction.tsx'
import { useParticipantCount } from '../../../features/Task/hooks/useParticipantCount.ts'
import { useMyParticipation } from '../../../features/Task/hooks/useMyParticipation.ts'
import { useToggleParticipation } from '../../../features/Task/hooks/useToggleParticipation.ts'
import { useTaskStockpile } from '../../../entities/TaskComponents/hooks/useTaskStockpile.ts'
import { useTaskProject } from '../../../entities/TaskComponents/hooks/useTaskProject.ts'
import { useItemLocalization } from '../../../features/localization/hooks/useItemLocalization.ts'
import {
  describeTaskLoadError,
  describeTaskMutationError,
  parseStrictCount,
  parseTaskId,
} from '../../../features/Task/lib/taskValidation.ts'
import { formatCoordinates } from '../../../shared/lib/formatCoordinates.ts'
import {
  STACK_SIZE,
  formatCount,
  formatItems,
  formatStacks,
} from '../../../shared/lib/formatCount.ts'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import styles from './TaskOverviewPage.module.css'

const FORM_ID = 'deposit-task-form'
const DEPOSIT_COUNT_INPUT_ID = 'task-overview-deposit-count'
const DEPOSIT_COUNT_ERROR_ID = 'task-overview-deposit-count-error'
const DEPOSIT_COUNT_ERROR_MESSAGE =
  'Количество должно быть целым числом от 1 до 1 000 000 000.'

const QUICK_ADD = [64, 128, 256, 512]

export function TaskOverviewPage() {
  const navigate = useNavigate()
  const params = useParams()
  const parsedId = parseTaskId(params.id)
  const id = parsedId ?? 0
  const isValidId = parsedId != null

  const { data: task, isError, error } = useTask(id)
  const handleGoToTasks = useCallback(() => navigate('/tasks'), [navigate])
  const handleGoToEdit = useCallback(() => navigate(`/tasks/${id}/edit`), [id, navigate])

  const description = !isValidId
    ? 'Некорректный идентификатор задачи.'
    : isError
      ? describeTaskLoadError(error)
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
              <AppButton primary onClick={handleGoToEdit}>{'Редактировать'}</AppButton>
              <TaskProjectLinkAction task={task} />
              <ParticipantButton taskId={id} />
              <TaskDeleteAction task={task} />
              <AppButton onClick={handleGoToTasks}>{'К задачам'}</AppButton>
            </>
          ) : (
            <AppButton onClick={handleGoToTasks}>{'К задачам'}</AppButton>
          )
        }
      />
      {task && (
        <div className={styles.layout}>
          <div className={styles.main}>
            <GoalBlock task={task} />
            <DepositBlock id={id} task={task} />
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

function DoneToggle({ task }: { task: TaskDTO }) {
  const { mutate, isPending, isError, error } = useUpdateTask()
  const handleToggle = useCallback(() => {
    mutate({
      id: task.id,
      input: { done: !task.done },
      previousProjectId: task.project_id ?? null,
    })
  }, [mutate, task.done, task.id, task.project_id])

  return (
    <>
      <AppButton disabled={isPending} onClick={handleToggle}>
        {task.done ? 'Снять выполнение' : 'Завершить'}
      </AppButton>
      {isError && (
        <AppText className={styles.error} role="alert">
          {describeTaskMutationError(error, 'update')}
        </AppText>
      )}
    </>
  )
}

const GoalBlock = memo(function GoalBlock({ task }: { task: TaskDTO }) {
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
          <div className={styles.goalActions}>
            <AppText className={task.done ? styles.statusDone : styles.statusPending}>
              {task.done ? 'Выполнено' : 'Не выполнено'}
            </AppText>
            <DoneToggle task={task} />
          </div>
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
          <div className={styles.goalActions}>
            <AppText className={task.done ? styles.statusDone : styles.statusPending}>
              {task.done ? 'Выполнено' : 'Не выполнено'}
            </AppText>
            <DoneToggle task={task} />
          </div>
        </div>
      </div>
    </AppCard>
  )
})

const DepositBlock = function DepositBlock({
  id,
  task,
}: {
  id: number
  task: TaskDTO
}) {
  const [countText, setCountText] = useState('1')
  const { mutate, isPending, isError, error } = useDepositTask(id)
  const count = parseStrictCount(countText, 1)
  const countError = count == null ? DEPOSIT_COUNT_ERROR_MESSAGE : null
  const handleSubmit = useCallback(
    (event: FormEvent) => {
      event.preventDefault()
      if (count == null) return
      mutate({ count }, { onSuccess: () => setCountText('1') })
    },
    [count, mutate],
  )
  const addToCount = useCallback(
    (delta: number) => setCountText(String((count ?? 0) + delta)),
    [count],
  )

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

  return (
    <AppCard>
      <AppTitle level={2} className={styles.blockTitle}>
        {'Внесение в задачу'}
      </AppTitle>
      <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
        <div className={styles.preview}>
          <InventorySlotWithItem itemId={task.item_id} count={count ?? undefined} />
        </div>
        <div className={styles.field}>
          <label className={styles.label} htmlFor={DEPOSIT_COUNT_INPUT_ID}>
            {'Количество'}
          </label>
          <AppNumericInput
            id={DEPOSIT_COUNT_INPUT_ID}
            value={countText}
            onChange={(e) => setCountText(e.target.value)}
            aria-invalid={countError != null || undefined}
            aria-describedby={countError != null ? DEPOSIT_COUNT_ERROR_ID : undefined}
          />
          {countError != null && (
            <AppText id={DEPOSIT_COUNT_ERROR_ID} className={styles.error} role="alert">
              {countError}
            </AppText>
          )}
        </div>
        <div className={styles.quickAdd}>
          {QUICK_ADD.map((delta) => (
            <AppButton key={delta} onClick={() => addToCount(delta)}>{`+${delta}`}</AppButton>
          ))}
        </div>
        {count != null && (
          <AppText className={styles.caption}>
            {`${formatItems(count)} = ${formatStacks(Math.floor(count / STACK_SIZE))}`}
          </AppText>
        )}
        <AppButton primary type="submit" form={FORM_ID} disabled={isPending || count == null}>
          {'Внести'}
        </AppButton>
        {isError && (
          <AppText className={styles.error} role="alert">
            {describeTaskMutationError(error, 'deposit')}
          </AppText>
        )}
      </form>
    </AppCard>
  )
}

const StockpileRefCard = memo(function StockpileRefCard({ stockpileId }: { stockpileId?: number }) {
  const navigate = useNavigate()
  const { data, isPending, isError } = useTaskStockpile(stockpileId)
  const handleOpen = useCallback(() => {
    if (stockpileId != null) {
      navigate(`/stockpiles/${stockpileId}`)
    }
  }, [navigate, stockpileId])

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
      <AppTextButton onClick={handleOpen}>
        {'Подробнее'}
      </AppTextButton>
    </AppCard>
  )
})

const ProjectRefCard = memo(function ProjectRefCard({ projectId }: { projectId?: number }) {
  const navigate = useNavigate()
  const { data, isPending, isError } = useTaskProject(projectId)
  const handleOpen = useCallback(() => {
    if (projectId != null) {
      navigate(`/projects/${projectId}`)
    }
  }, [navigate, projectId])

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
      <AppTextButton
        aria-label={`Перейти к проекту ${data.name}`}
        onClick={handleOpen}
      >
        {'Перейти'}
      </AppTextButton>
    </AppCard>
  )
})

function ParticipantButton({ taskId }: { taskId: number }) {
  const { data: status, isPending, isError: isStatusError, error: statusError } = useMyParticipation(taskId)
  const { mutate, isPending: isToggling, isError: isToggleError, error: toggleError } = useToggleParticipation(taskId)
  const joined = status?.is_participant ?? false
  const errorMessage = isToggleError ? toggleError?.message : isStatusError ? statusError?.message : null
  const handleToggle = useCallback(() => mutate(!joined), [joined, mutate])

  return (
    <>
      <AppButton
        primary={!joined}
        disabled={isPending || isToggling}
        onClick={handleToggle}
      >
        {joined ? 'Перестать участвовать' : 'Участвовать'}
      </AppButton>
      {errorMessage != null && <AppText className={styles.error}>{`Ошибка: ${errorMessage}`}</AppText>}
    </>
  )
}

const ParticipantCountCard = memo(function ParticipantCountCard({ taskId }: { taskId: number }) {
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
})

export default TaskOverviewPage
