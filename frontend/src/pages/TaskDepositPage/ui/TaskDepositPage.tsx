import { memo, useCallback, useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppNumericInput from '../../../shared/AppNumericInput/ui/AppNumericInput.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import InventorySlotWithItem from '../../../entities/InventoryComponents/ui/InventorySlotWithItem.tsx'
import { useTask } from '../../../features/Task/hooks/useTask.ts'
import { useDepositTask } from '../../../features/Task/hooks/useDepositTask.ts'
import {
  describeTaskLoadError,
  describeTaskMutationError,
  parseStrictCount,
  parseTaskId,
} from '../../../features/Task/lib/taskValidation.ts'
import styles from './TaskDepositPage.module.css'

const FORM_ID = 'deposit-task-form'
const COUNT_INPUT_ID = 'deposit-task-count'
const COUNT_ERROR_ID = 'deposit-task-count-error'
const COUNT_ERROR_MESSAGE = 'Количество должно быть целым числом от 1 до 1 000 000 000.'

interface TaskDepositFormProps {
  itemId: string
  countText: string
  count: number | null
  countError: string | null
  errorMessage: string | null
  onCountChange: (value: string) => void
  onSubmit: (count: number) => void
}

const TaskDepositForm = memo(function TaskDepositForm({
  itemId,
  countText,
  count,
  countError,
  errorMessage,
  onCountChange,
  onSubmit,
}: TaskDepositFormProps) {
  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    if (count == null) return
    onSubmit(count)
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <div className={styles.preview}>
        <InventorySlotWithItem
          itemId={itemId}
          count={count ?? undefined}
          selected={!!itemId}
        />
      </div>
      <div className={styles.field}>
        <label className={styles.label} htmlFor={COUNT_INPUT_ID}>
          {'Количество'}
        </label>
        <AppNumericInput
          id={COUNT_INPUT_ID}
          value={countText}
          onChange={(event) => onCountChange(event.target.value)}
          aria-invalid={countError != null || undefined}
          aria-describedby={countError != null ? COUNT_ERROR_ID : undefined}
        />
        {countError != null && (
          <AppText id={COUNT_ERROR_ID} className={styles.error} role="alert">
            {countError}
          </AppText>
        )}
      </div>
      {errorMessage != null && (
        <AppText className={styles.error} role="alert">
          {errorMessage}
        </AppText>
      )}
    </form>
  )
})

export function TaskDepositPage() {
  const navigate = useNavigate()
  const params = useParams()
  const parsedId = parseTaskId(params.id)
  const id = parsedId ?? 0
  const { data: task, isError, error } = useTask(id)
  const {
    mutate,
    isPending: isDepositing,
    isError: isDepositError,
    error: depositError,
  } = useDepositTask(id)
  const [countText, setCountText] = useState('1')
  const count = parseStrictCount(countText, 1)
  const countError = count == null ? COUNT_ERROR_MESSAGE : null
  const isUnavailable =
    task != null &&
    (task.is_checkbox || (!task.is_checkbox && task.stockpile_id == null))
  const canSubmit =
    parsedId != null && task != null && !isUnavailable && count != null && !isDepositing

  const handleSubmit = useCallback(
    (nextCount: number) => {
      if (parsedId == null || task == null || isUnavailable || isDepositing) return
      mutate({ count: nextCount }, { onSuccess: () => navigate('/tasks') })
    },
    [isDepositing, isUnavailable, mutate, navigate, parsedId, task],
  )

  let description: string
  if (parsedId == null) {
    description = 'Некорректный идентификатор задачи.'
  } else if (isError) {
    description = describeTaskLoadError(error)
  } else if (task?.is_checkbox) {
    description = 'Это задача-чекбокс, внесение ресурсов недоступно.'
  } else if (task != null && !task.is_checkbox && task.stockpile_id == null) {
    description = 'У задачи не задан целевой склад — внесение ресурсов недоступно.'
  } else if (task != null) {
    description = `Внести ресурс «${task.item_id}» в задачу «${task.name}» — количество также добавится на склад задачи`
  } else {
    description = 'Загрузка данных задачи…'
  }

  const title = task?.name ?? 'Внесение ресурса'
  const errorMessage = isDepositError
    ? describeTaskMutationError(depositError, 'deposit')
    : null
  const showForm = parsedId != null && task != null && !isUnavailable

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Задачи / Внесение ресурса"
        title={title}
        description={description}
        actions={
          isUnavailable ? (
            <AppButton onClick={() => navigate('/tasks')}>{'Отмена'}</AppButton>
          ) : (
            <>
              <AppButton primary type="submit" form={FORM_ID} disabled={!canSubmit}>
                {'Внести'}
              </AppButton>
              <AppButton onClick={() => navigate('/tasks')}>{'Отмена'}</AppButton>
            </>
          )
        }
      />

      {showForm && (
        <AppCard secondary>
          <TaskDepositForm
            itemId={task.item_id}
            countText={countText}
            count={count}
            countError={countError}
            errorMessage={errorMessage}
            onCountChange={setCountText}
            onSubmit={handleSubmit}
          />
        </AppCard>
      )}
    </section>
  )
}

export default TaskDepositPage
