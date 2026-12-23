import { memo, useCallback, useState } from 'react'
import type { FormEvent } from 'react'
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
import type { TaskDTO, UpdateTaskInputDTO } from '../../../shared/generated/dto.ts'
import styles from './EditTaskPage.module.css'

const FORM_ID = 'edit-task-form'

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

interface EditTaskFormProps {
  task: TaskDTO
  errorMessage: string | null
  onSave: (input: UpdateTaskInputDTO) => void
}

interface TaskStockpileFieldProps {
  stockpileId: string
  initialStockpileId: string
  initialStockpileName: string
  optional: boolean
  invalid: boolean
  label: string
  onChange: (next: string | null) => void
}

function TaskStockpileField({
  stockpileId,
  initialStockpileId,
  initialStockpileName,
  optional,
  invalid,
  label,
  onChange,
}: TaskStockpileFieldProps) {
  const parsed = Number(stockpileId)
  const numericId =
    stockpileId !== '' && Number.isFinite(parsed) && parsed > 0 ? parsed : undefined
  const { data: stockpile } = useTaskStockpile(numericId)

  const loadedName = stockpile?.name?.trim() ?? ''
  const initialName =
    stockpileId !== '' && stockpileId === initialStockpileId
      ? initialStockpileName.trim()
      : ''
  const displayValue =
    stockpileId === ''
      ? optional
        ? 'Без склада'
        : null
      : loadedName !== ''
        ? loadedName
        : initialName !== ''
          ? initialName
          : `Склад #${stockpileId}`

  return (
    <StockpilePicker
      value={displayValue}
      onChange={onChange}
      optional={optional}
      placeholder="Выберите склад…"
      invalid={invalid}
      ariaLabel={label}
    />
  )
}

const EditTaskForm = memo(function EditTaskForm({
  task,
  errorMessage,
  onSave,
}: EditTaskFormProps) {
  const [fields, setFields] = useState<EditTaskFields>(() => fieldsFromTask(task))
  const [showStockpileError, setShowStockpileError] = useState(false)
  const { data: project } = useTaskProject(task.project_id ?? undefined)

  const setField = useCallback((key: FieldKey, value: string) => {
    setFields((prev) => ({ ...prev, [key]: value }))
  }, [])

  const handleTypeChange = useCallback(
    (value: string) => {
      setField('isCheckbox', value)
      if (value === 'true') {
        setShowStockpileError(false)
      }
    },
    [setField],
  )

  const handleStockpileChange = useCallback(
    (next: string | null) => {
      setField('stockpileId', next ?? '')
      if (next != null) {
        setShowStockpileError(false)
      }
    },
    [setField],
  )

  const handleProjectChange = useCallback(
    (next: string | null) => {
      setField('projectId', next ?? '')
    },
    [setField],
  )

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()

    const isCheckbox = fields.isCheckbox === 'true'
    if (fields.name.trim() === '') {
      window.alert('Укажите название задачи')
      return
    }
    if (isCheckbox && fields.iconItemName.trim() === '') {
      window.alert('Укажите иконку (item name)')
      return
    }
    if (!isCheckbox && fields.itemId.trim() === '') {
      window.alert('Укажите ID предмета')
      return
    }
    if (!isCheckbox && fields.stockpileId === '') {
      setShowStockpileError(true)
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
      item_count: Number(fields.itemCount),
      target_item_count: Number(fields.targetItemCount),
      stockpile_id: Number(fields.stockpileId),
    })
  }

  const stockpileLabel =
    fields.isCheckbox === 'true'
      ? 'Целевой склад (необязательно)'
      : 'Целевой склад'
  const isStockpileError = showStockpileError && fields.isCheckbox !== 'true'
  const projectTitle =
    project != null && String(project.id) === fields.projectId
      ? project.name
      : undefined

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <div className={styles.field}>
        <AppText className={styles.label}>{'Тип задачи'}</AppText>
        <TabSelector
          tabs={TASK_TYPE_TABS}
          value={fields.isCheckbox}
          onChange={handleTypeChange}
        />
      </div>

      <AppHorizontalLine />

      <div className={styles.field}>
        <AppText className={styles.label}>{'Название задачи'}</AppText>
        <AppTextInput
          value={fields.name}
          placeholder="Название"
          onChange={(e) => setField('name', e.target.value)}
        />
      </div>

      <div className={styles.field}>
        <AppText className={styles.label}>{'Описание'}</AppText>
        <AppTextInput
          value={fields.description}
          placeholder="Описание"
          onChange={(e) => setField('description', e.target.value)}
        />
      </div>

      {fields.isCheckbox === 'true' && (
        <div className={styles.field}>
          <AppText className={styles.label}>{'Иконка (item name)'}</AppText>
          <AppTextInput
            value={fields.iconItemName}
            placeholder="minecraft:barrier"
            onChange={(e) => setField('iconItemName', e.target.value)}
          />
        </div>
      )}

      {fields.isCheckbox !== 'true' && (
        <>
          <div className={styles.field}>
            <AppText className={styles.label}>{'ID предмета'}</AppText>
            <AppTextInput
              value={fields.itemId}
              placeholder="minecraft:iron_ingot"
              onChange={(e) => setField('itemId', e.target.value)}
            />
          </div>

          <div className={styles.field}>
            <AppText className={styles.label}>{'Текущее количество'}</AppText>
            <AppNumericInput
              value={fields.itemCount}
              onChange={(e) => setField('itemCount', e.target.value)}
            />
          </div>

          <div className={styles.field}>
            <AppText className={styles.label}>{'Целевое количество'}</AppText>
            <AppNumericInput
              value={fields.targetItemCount}
              onChange={(e) => setField('targetItemCount', e.target.value)}
            />
          </div>
        </>
      )}

      <div className={styles.field}>
        <AppText className={styles.label}>{stockpileLabel}</AppText>
        <TaskStockpileField
          stockpileId={fields.stockpileId}
          initialStockpileId={task.stockpile_id != null ? String(task.stockpile_id) : ''}
          initialStockpileName={task.stockpile_name ?? ''}
          optional={fields.isCheckbox === 'true'}
          invalid={isStockpileError}
          label={stockpileLabel}
          onChange={handleStockpileChange}
        />
        {isStockpileError && (
          <AppText className={styles.error} role="alert">
            {'Выберите склад для ресурсной задачи'}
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

      {errorMessage != null && (
        <AppText className={styles.error} role="alert">
          {errorMessage}
        </AppText>
      )}
    </form>
  )
})

export function EditTaskPage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const isValidId = Number.isFinite(id) && id > 0
  const { data: task, isError, error } = useTask(id)
  const {
    mutate,
    isPending: isSaving,
    isError: isSaveError,
    error: saveError,
  } = useUpdateTask()

  const handleSave = useCallback(
    (input: UpdateTaskInputDTO) => {
      if (isSaving || task == null) return
      mutate(
        {
          id,
          input,
          previousProjectId: task.project_id ?? null,
        },
        { onSuccess: () => navigate(`/tasks/${id}`) },
      )
    },
    [id, isSaving, mutate, navigate, task],
  )

  const handleCancel = useCallback(() => {
    navigate(isValidId ? `/tasks/${id}` : '/tasks')
  }, [id, isValidId, navigate])

  const description = !isValidId
    ? 'Некорректный идентификатор задачи.'
    : isError
      ? `Не удалось загрузить задачу: ${error instanceof Error ? error.message : String(error)}`
      : task
        ? 'Измените параметры задачи и сохраните изменения.'
        : 'Загрузка данных задачи…'
  const isSaveDisabled = !isValidId || task == null || isSaving || isError
  const errorMessage = isSaveError ? `Ошибка: ${saveError?.message}` : null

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
          />
        </AppCard>
      )}
    </section>
  )
}

export default EditTaskPage
