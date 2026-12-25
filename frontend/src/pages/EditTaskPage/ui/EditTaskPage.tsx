import { memo, useCallback, useEffect, useRef, useState } from 'react'
import type { FormEvent, RefObject } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppNumericInput from '../../../shared/AppNumericInput/ui/AppNumericInput.tsx'
import TabSelector from '../../../shared/TabSelector/ui/TabSelector.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import StockpilePicker from '../../../features/StockpilePicker/ui/StockpilePicker.tsx'
import ProjectPicker from '../../../features/ProjectPicker/ui/ProjectPicker.tsx'
import { useTask } from '../../../features/Task/hooks/useTask.ts'
import { useUpdateTask } from '../../../features/Task/hooks/useUpdateTask.ts'
import { useTaskProject } from '../../../entities/TaskComponents/hooks/useTaskProject.ts'
import { useTaskStockpile } from '../../../entities/TaskComponents/hooks/useTaskStockpile.ts'
import TaskDeleteAction from '../../../features/Task/ui/TaskDeleteAction.tsx'
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import {
  describeTaskLoadError,
  describeTaskMutationError,
  parseTaskId,
  validateTaskFormFields,
} from '../../../features/Task/lib/taskValidation.ts'
import type { TaskFormFieldErrors } from '../../../features/Task/lib/taskValidation.ts'
import type { TaskDTO, UpdateTaskInputDTO } from '../../../shared/generated/dto.ts'
import styles from './EditTaskPage.module.css'

const FORM_ID = 'edit-task-form'
const TYPE_LABEL_ID = 'edit-task-type-label'

const FIELD_IDS = {
  name: 'edit-task-name',
  description: 'edit-task-description',
  iconItemName: 'edit-task-icon',
  itemId: 'edit-task-item',
  itemCount: 'edit-task-item-count',
  targetItemCount: 'edit-task-target-count',
  stockpileId: 'edit-task-stockpile',
  projectId: 'edit-task-project',
} as const

type ErrorField = keyof TaskFormFieldErrors

const TASK_TYPE_TABS = [
  { label: 'Ресурсы', value: 'false' },
  { label: 'Чекбокс', value: 'true' },
]

interface EditTaskFields {
  name: string
  description: string
  iconItemName: string
  isCheckbox: string
  itemId: string
  itemCount: string
  targetItemCount: string
  stockpileId: string
  projectId: string
}

type FieldKey = keyof EditTaskFields

const ERROR_BY_FIELD: Partial<Record<FieldKey, ErrorField>> = {
  name: 'name',
  iconItemName: 'iconItemName',
  itemId: 'itemId',
  itemCount: 'itemCount',
  targetItemCount: 'targetItemCount',
  stockpileId: 'stockpileId',
}

function fieldsFromTask(task: TaskDTO): EditTaskFields {
  return {
    name: task.name,
    description: task.description,
    iconItemName: task.icon_item_name,
    isCheckbox: String(task.is_checkbox),
    itemId: task.item_id,
    itemCount: String(task.item_count),
    targetItemCount: String(task.target_item_count),
    stockpileId: task.stockpile_id != null ? String(task.stockpile_id) : '',
    projectId: task.project_id != null ? String(task.project_id) : '',
  }
}

function errorFieldOrder(isCheckbox: boolean): ErrorField[] {
  return isCheckbox
    ? ['name', 'iconItemName']
    : ['name', 'itemId', 'itemCount', 'targetItemCount', 'stockpileId']
}

interface EditTaskFormProps {
  task: TaskDTO
  errorMessage: string | null
  onSave: (input: UpdateTaskInputDTO) => void
  onCheckingChange?: (checking: boolean) => void
}

interface TaskStockpileFieldProps {
  stockpileId: string
  initialStockpileId: string
  initialStockpileName: string
  optional: boolean
  invalid: boolean
  error?: string
  label: string
  wrapperRef: RefObject<HTMLSpanElement | null>
  onChange: (next: string | null) => void
}

function TaskStockpileField({
  stockpileId,
  initialStockpileId,
  initialStockpileName,
  optional,
  invalid,
  error,
  label,
  wrapperRef,
  onChange,
}: TaskStockpileFieldProps) {
  const parsed = Number(stockpileId)
  const numericId =
    stockpileId !== '' && Number.isSafeInteger(parsed) && parsed > 0 ? parsed : undefined
  const { data: stockpile } = useTaskStockpile(numericId)

  const loadedName = stockpile?.name?.trim() ?? ''
  const initialName =
    stockpileId !== '' && stockpileId === initialStockpileId
      ? initialStockpileName.trim()
      : ''
  const valueTitle =
    stockpileId === ''
      ? optional
        ? 'Без склада'
        : undefined
      : loadedName !== ''
        ? loadedName
        : initialName !== ''
          ? initialName
          : `Склад #${stockpileId}`

  return (
    <span ref={wrapperRef} className={styles.pickerWrapper}>
      <StockpilePicker
        value={stockpileId === '' ? null : stockpileId}
        valueTitle={valueTitle}
        onChange={onChange}
        optional={optional}
        placeholder="Выберите склад…"
        invalid={invalid}
        ariaLabel={label}
        ariaDescribedBy={
          error != null ? `${FIELD_IDS.stockpileId}-error` : undefined
        }
      />
    </span>
  )
}

const EditTaskForm = memo(function EditTaskForm({
  task,
  errorMessage,
  onSave,
  onCheckingChange,
}: EditTaskFormProps) {
  const [fields, setFields] = useState<EditTaskFields>(() => fieldsFromTask(task))
  const [errors, setErrors] = useState<TaskFormFieldErrors>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [isChecking, setIsChecking] = useState(false)
  const stockpileRef = useRef<HTMLSpanElement>(null)
  const focusFieldRef = useRef<ErrorField | null>(null)
  const { data: project } = useTaskProject(task.project_id ?? undefined)

  const isCheckbox = fields.isCheckbox === 'true'

  const setField = useCallback((key: FieldKey, value: string) => {
    setFields((prev) => ({ ...prev, [key]: value }))
    setFormError(null)
    const errorKey = ERROR_BY_FIELD[key]
    if (errorKey != null) {
      setErrors((prev) => {
        if (!(errorKey in prev)) return prev
        const next = { ...prev }
        delete next[errorKey]
        return next
      })
    }
  }, [])

  useEffect(() => {
    const field = focusFieldRef.current
    if (field == null) return
    focusFieldRef.current = null
    if (field === 'stockpileId') {
      stockpileRef.current?.querySelector('input')?.focus()
      return
    }
    const element = document.getElementById(FIELD_IDS[field])
    if (element instanceof HTMLElement) {
      element.focus()
    }
  }, [errors])

  const showErrors = useCallback((nextErrors: TaskFormFieldErrors) => {
    const first = errorFieldOrder(isCheckbox).find((field) => nextErrors[field] != null)
    if (first != null) {
      focusFieldRef.current = first
    }
    setErrors(nextErrors)
  }, [isCheckbox])

  const handleTypeChange = useCallback(
    (value: string) => {
      setField('isCheckbox', value)
      setErrors({})
      setFormError(null)
    },
    [setField],
  )

  const handleStockpileChange = useCallback(
    (next: string | null) => {
      setField('stockpileId', next ?? '')
    },
    [setField],
  )

  const handleProjectChange = useCallback(
    (next: string | null) => {
      setField('projectId', next ?? '')
    },
    [setField],
  )

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (isChecking) return
    const validation = validateTaskFormFields({
      name: fields.name,
      isCheckbox,
      iconItemName: fields.iconItemName,
      itemId: fields.itemId,
      itemCount: fields.itemCount,
      targetItemCount: fields.targetItemCount,
      stockpileId: fields.stockpileId,
    })
    if (Object.keys(validation.errors).length > 0) {
      setFormError(null)
      showErrors(validation.errors)
      return
    }

    const checkedValue = (isCheckbox ? fields.iconItemName : fields.itemId).trim()
    setIsChecking(true)
    onCheckingChange?.(true)
    setFormError(null)
    try {
      const result = await getItemCompletions({ query: checkedValue, limit: 100 })
      if (!result.items.includes(checkedValue)) {
        showErrors(
          isCheckbox
            ? { iconItemName: 'Иконка не найдена.' }
            : { itemId: 'Предмет не найден.' },
        )
        return
      }

      const common = {
        name: fields.name.trim(),
        description: fields.description.trim(),
        is_checkbox: isCheckbox,
        project_id: fields.projectId === '' ? 0 : Number(fields.projectId),
      }
      if (isCheckbox) {
        onSave({
          ...common,
          icon_item_name: fields.iconItemName.trim(),
          stockpile_id: fields.stockpileId === '' ? 0 : Number(fields.stockpileId),
        })
        return
      }
      onSave({
        ...common,
        item_id: fields.itemId.trim(),
        icon_item_name: fields.itemId.trim(),
        item_count: validation.itemCount,
        target_item_count: validation.targetItemCount,
        stockpile_id: Number(fields.stockpileId),
      })
    } catch {
      setFormError('Не удалось проверить предмет. Попробуйте ещё раз.')
    } finally {
      setIsChecking(false)
      onCheckingChange?.(false)
    }
  }

  const stockpileLabel = isCheckbox
    ? 'Целевой склад (необязательно)'
    : 'Целевой склад'
  const projectTitle =
    project != null && String(project.id) === fields.projectId
      ? project.name
      : undefined
  const shownError = formError ?? errorMessage

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <div className={styles.field}>
        <AppText id={TYPE_LABEL_ID} className={styles.label}>{'Тип задачи'}</AppText>
        <div role="group" aria-labelledby={TYPE_LABEL_ID}>
          <TabSelector
            tabs={TASK_TYPE_TABS}
            value={fields.isCheckbox}
            onChange={handleTypeChange}
          />
        </div>
      </div>

      <AppHorizontalLine />

      <div className={styles.field}>
        <label className={styles.label} htmlFor={FIELD_IDS.name}>{'Название задачи'}</label>
        <AppTextInput
          id={FIELD_IDS.name}
          value={fields.name}
          placeholder="Название"
          onChange={(e) => setField('name', e.target.value)}
          aria-invalid={errors.name != null || undefined}
          aria-describedby={errors.name != null ? `${FIELD_IDS.name}-error` : undefined}
        />
        {errors.name != null && (
          <AppText id={`${FIELD_IDS.name}-error`} className={styles.error} role="alert">
            {errors.name}
          </AppText>
        )}
      </div>

      <div className={styles.field}>
        <label className={styles.label} htmlFor={FIELD_IDS.description}>{'Описание'}</label>
        <AppTextInput
          id={FIELD_IDS.description}
          value={fields.description}
          placeholder="Описание"
          onChange={(e) => setField('description', e.target.value)}
        />
      </div>

      {isCheckbox && (
        <div className={styles.field}>
          <label className={styles.label} htmlFor={FIELD_IDS.iconItemName}>
            {'Иконка (item name)'}
          </label>
          <AppTextInput
            id={FIELD_IDS.iconItemName}
            value={fields.iconItemName}
            placeholder="minecraft:barrier"
            onChange={(e) => setField('iconItemName', e.target.value)}
            aria-invalid={errors.iconItemName != null || undefined}
            aria-describedby={
              errors.iconItemName != null
                ? `${FIELD_IDS.iconItemName}-error`
                : undefined
            }
          />
          {errors.iconItemName != null && (
            <AppText
              id={`${FIELD_IDS.iconItemName}-error`}
              className={styles.error}
              role="alert"
            >
              {errors.iconItemName}
            </AppText>
          )}
        </div>
      )}

      {!isCheckbox && (
        <>
          <div className={styles.field}>
            <label className={styles.label} htmlFor={FIELD_IDS.itemId}>{'ID предмета'}</label>
            <AppTextInput
              id={FIELD_IDS.itemId}
              value={fields.itemId}
              placeholder="minecraft:iron_ingot"
              onChange={(e) => setField('itemId', e.target.value)}
              aria-invalid={errors.itemId != null || undefined}
              aria-describedby={
                errors.itemId != null ? `${FIELD_IDS.itemId}-error` : undefined
              }
            />
            {errors.itemId != null && (
              <AppText id={`${FIELD_IDS.itemId}-error`} className={styles.error} role="alert">
                {errors.itemId}
              </AppText>
            )}
          </div>

          <div className={styles.field}>
            <label className={styles.label} htmlFor={FIELD_IDS.itemCount}>
              {'Текущее количество'}
            </label>
            <AppNumericInput
              id={FIELD_IDS.itemCount}
              value={fields.itemCount}
              onChange={(e) => setField('itemCount', e.target.value)}
              aria-invalid={errors.itemCount != null || undefined}
              aria-describedby={
                errors.itemCount != null ? `${FIELD_IDS.itemCount}-error` : undefined
              }
            />
            {errors.itemCount != null && (
              <AppText
                id={`${FIELD_IDS.itemCount}-error`}
                className={styles.error}
                role="alert"
              >
                {errors.itemCount}
              </AppText>
            )}
          </div>

          <div className={styles.field}>
            <label className={styles.label} htmlFor={FIELD_IDS.targetItemCount}>
              {'Целевое количество'}
            </label>
            <AppNumericInput
              id={FIELD_IDS.targetItemCount}
              value={fields.targetItemCount}
              onChange={(e) => setField('targetItemCount', e.target.value)}
              aria-invalid={errors.targetItemCount != null || undefined}
              aria-describedby={
                errors.targetItemCount != null
                  ? `${FIELD_IDS.targetItemCount}-error`
                  : undefined
              }
            />
            {errors.targetItemCount != null && (
              <AppText
                id={`${FIELD_IDS.targetItemCount}-error`}
                className={styles.error}
                role="alert"
              >
                {errors.targetItemCount}
              </AppText>
            )}
          </div>
        </>
      )}

      <div className={styles.field}>
        <AppText className={styles.label}>{stockpileLabel}</AppText>
        <TaskStockpileField
          stockpileId={fields.stockpileId}
          initialStockpileId={task.stockpile_id != null ? String(task.stockpile_id) : ''}
          initialStockpileName={task.stockpile_name ?? ''}
          optional={isCheckbox}
          invalid={errors.stockpileId != null}
          error={errors.stockpileId}
          label={stockpileLabel}
          wrapperRef={stockpileRef}
          onChange={handleStockpileChange}
        />
        {errors.stockpileId != null && (
          <AppText
            id={`${FIELD_IDS.stockpileId}-error`}
            className={styles.error}
            role="alert"
          >
            {errors.stockpileId}
          </AppText>
        )}
      </div>

      <div className={styles.field}>
        <AppText className={styles.label}>{'Проект'}</AppText>
        <ProjectPicker
          value={fields.projectId === '' ? null : fields.projectId}
          onChange={handleProjectChange}
          optional
          placeholder="Выберите проект…"
          ariaLabel="Проект"
          valueTitle={projectTitle}
        />
      </div>

      {shownError != null && (
        <AppText className={styles.error} role="alert">
          {shownError}
        </AppText>
      )}
    </form>
  )
})

export function EditTaskPage() {
  const navigate = useNavigate()
  const params = useParams()
  const parsedId = parseTaskId(params.id)
  const id = parsedId ?? 0
  const isValidId = parsedId != null
  const { data: task, isError, error } = useTask(id)
  const [isValidating, setIsValidating] = useState(false)
  const {
    mutate,
    isPending: isSaving,
    isError: isSaveError,
    error: saveError,
  } = useUpdateTask()

  const handleSave = useCallback(
    (input: UpdateTaskInputDTO) => {
      if (isSaving || isValidating || task == null || !isValidId) return
      mutate(
        {
          id,
          input,
          previousProjectId: task.project_id ?? null,
        },
        { onSuccess: () => navigate(`/tasks/${id}`) },
      )
    },
    [id, isSaving, isValidId, isValidating, mutate, navigate, task],
  )

  const handleCancel = useCallback(() => {
    navigate(isValidId ? `/tasks/${id}` : '/tasks')
  }, [id, isValidId, navigate])

  const description = !isValidId
    ? 'Некорректный идентификатор задачи.'
    : isError
      ? describeTaskLoadError(error)
      : task
        ? 'Измените параметры задачи и сохраните изменения.'
        : 'Загрузка данных задачи…'
  const isSaveDisabled = !isValidId || task == null || isSaving || isValidating || isError
  const errorMessage = isSaveError
    ? describeTaskMutationError(saveError, 'update')
    : null

  return (
    <section className={styles.root}>
      <PageHeader
        breadcrumbs="Главная / Задачи / Редактирование"
        title="Редактировать задачу"
        description={description}
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={isSaveDisabled}>
              {'Сохранить'}
            </AppButton>
            <AppButton onClick={handleCancel}>{'Отмена'}</AppButton>
            {isValidId && task != null && <TaskDeleteAction task={task} />}
          </>
        }
      />
      {isValidId && task && (
        <AppCard secondary>
          <EditTaskForm
            key={task.id}
            task={task}
            errorMessage={errorMessage}
            onSave={handleSave}
            onCheckingChange={setIsValidating}
          />
        </AppCard>
      )}
    </section>
  )
}

export default EditTaskPage
