import { memo, useCallback, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { FormEvent } from 'react'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import ItemPicker from '../../../features/itemCompletions/ui/ItemPicker.tsx'
import StockpilePicker from '../../../features/StockpilePicker/ui/StockpilePicker.tsx'
import AppNumericInput from '../../../shared/AppNumericInput/ui/AppNumericInput.tsx'
import TabSelector from '../../../shared/TabSelector/ui/TabSelector.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import ProjectPicker from '../../../features/ProjectPicker/ui/ProjectPicker.tsx'
import { useCreateTask } from '../hooks/useCreateTask.ts'
import type { CreateTaskInputDTO } from '../../../shared/generated/dto.ts'
import styles from './CreateTaskPage.module.css'

const FORM_ID = 'create-task-form'

const initialFields = {
  name: '',
  description: '',
  iconItemName: '',
  isCheckbox: 'false',
  itemId: '',
  itemCount: '',
  targetItemCount: '',
  stockpileId: '',
  projectId: '',
}
type Fields = typeof initialFields
type FieldKey = keyof Fields

const TASK_TYPE_TABS = [
  { label: 'Ресурсы', value: 'false' },
  { label: 'Чекбокс', value: 'true' },
]

interface TaskTypeFieldProps {
  value: string
  onChangeType: (value: string) => void
}

const TaskTypeField = memo(function TaskTypeField({
  value,
  onChangeType,
}: TaskTypeFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{'Тип задачи'}</AppText>
      <TabSelector tabs={TASK_TYPE_TABS} value={value} onChange={onChangeType} />
    </div>
  )
})

interface TaskTextFieldProps {
  label: string
  field: FieldKey
  value: string
  placeholder: string
  onChangeField: (field: FieldKey, value: string) => void
}

const TaskTextField = memo(function TaskTextField({
  label,
  field,
  value,
  placeholder,
  onChangeField,
}: TaskTextFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{label}</AppText>
      <AppTextInput
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChangeField(field, e.target.value)}
      />
    </div>
  )
})

interface TaskNumericFieldProps {
  label: string
  field: FieldKey
  value: string
  onChangeField: (field: FieldKey, value: string) => void
}

const TaskNumericField = memo(function TaskNumericField({
  label,
  field,
  value,
  onChangeField,
}: TaskNumericFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{label}</AppText>
      <AppNumericInput
        value={value}
        onChange={(e) => onChangeField(field, e.target.value)}
      />
    </div>
  )
})

interface TaskItemFieldProps {
  value: string
  onChangeField: (field: FieldKey, value: string) => void
}

const TaskItemField = memo(function TaskItemField({
  value,
  onChangeField,
}: TaskItemFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{'ID предмета'}</AppText>
      <ItemPicker
        value={value || null}
        onChange={(next) => onChangeField('itemId', next ?? '')}
        placeholder="minecraft:iron_ingot"
      />
    </div>
  )
})

interface TaskStockpileFieldProps {
  value: string
  label: string
  optional: boolean
  invalid: boolean
  showError: boolean
  onChange: (next: string | null) => void
}

const TaskStockpileField = memo(function TaskStockpileField({
  value,
  label,
  optional,
  invalid,
  showError,
  onChange,
}: TaskStockpileFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{label}</AppText>
      <StockpilePicker
        value={value || null}
        onChange={onChange}
        optional={optional}
        placeholder="Выберите склад…"
        invalid={invalid}
        ariaLabel={label}
      />
      {showError && (
        <AppText className={styles.error} role="alert">{'Выберите склад для ресурсной задачи'}</AppText>
      )}
    </div>
  )
})

interface TaskProjectFieldProps {
  value: string
  onChange: (next: string | null) => void
}

const TaskProjectField = memo(function TaskProjectField({
  value,
  onChange,
}: TaskProjectFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>Проект</AppText>
      <ProjectPicker
        value={value === '' ? null : value}
        onChange={onChange}
        optional
        placeholder="Выберите проект…"
        ariaLabel="Проект"
      />
    </div>
  )
})

interface CreateTaskFormProps {
  onSubmit: (input: CreateTaskInputDTO) => void
  errorMessage: string | null
}

const CreateTaskForm = memo(function CreateTaskForm({
  onSubmit,
  errorMessage,
}: CreateTaskFormProps) {
  const [fields, setFields] = useState<Fields>(initialFields)
  const [showStockpileError, setShowStockpileError] = useState(false)
  const setField = useCallback((key: FieldKey, value: string) => {
    setFields((prev) => ({ ...prev, [key]: value }))
  }, [])
  const stockpileLabel =
    fields.isCheckbox === 'true'
      ? 'Целевой склад (необязательно)'
      : 'Целевой склад'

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

    onSubmit({
      name: fields.name,
      description: fields.description,
      icon_item_name: isCheckbox ? fields.iconItemName.trim() : fields.iconItemName,
      is_checkbox: isCheckbox,
      item_id: isCheckbox ? '' : fields.itemId,
      item_count: isCheckbox ? 0 : Number(fields.itemCount),
      target_item_count: isCheckbox ? 0 : Number(fields.targetItemCount),
      stockpile_id: fields.stockpileId === '' ? undefined : Number(fields.stockpileId),
      project_id: fields.projectId === '' ? undefined : Number(fields.projectId),
    })
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <TaskTypeField value={fields.isCheckbox} onChangeType={handleTypeChange} />

      <AppHorizontalLine />

      <TaskTextField
        label="Название задачи"
        field="name"
        value={fields.name}
        placeholder="Название"
        onChangeField={setField}
      />

      <TaskTextField
        label="Описание"
        field="description"
        value={fields.description}
        placeholder="Описание"
        onChangeField={setField}
      />

      {fields.isCheckbox === 'true' && (
        <div className={styles.field}>
          <AppText className={styles.label}>{'Иконка (item name)'}</AppText>
          <ItemPicker
            value={fields.iconItemName || null}
            onChange={(next) => setField('iconItemName', next ?? '')}
            placeholder="minecraft:barrier"
          />
        </div>
      )}

      {fields.isCheckbox !== 'true' && (
        <TaskItemField value={fields.itemId} onChangeField={setField} />
      )}

      {fields.isCheckbox !== 'true' && (
        <>
          <TaskNumericField
            label="Текущее количество"
            field="itemCount"
            value={fields.itemCount}
            onChangeField={setField}
          />

          <TaskNumericField
            label="Целевое количество"
            field="targetItemCount"
            value={fields.targetItemCount}
            onChangeField={setField}
          />
        </>
      )}

      <TaskStockpileField
        value={fields.stockpileId}
        label={stockpileLabel}
        optional={fields.isCheckbox === 'true'}
        invalid={showStockpileError && fields.isCheckbox !== 'true'}
        showError={showStockpileError && fields.isCheckbox !== 'true'}
        onChange={handleStockpileChange}
      />

      <TaskProjectField value={fields.projectId} onChange={handleProjectChange} />

      {errorMessage != null && <AppText className={styles.error}>{errorMessage}</AppText>}
    </form>
  )
})

export function CreateTaskPage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateTask()
  const handleSubmit = useCallback(
    (input: CreateTaskInputDTO) => {
      mutate(input, { onSuccess: () => navigate('/tasks') })
    },
    [mutate, navigate],
  )
  const errorMessage = isError ? `Ошибка: ${error?.message}` : null

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Задачи / Создать"
        title="Создать задачу"
        description="Заполните параметры новой задачи."
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={isPending}>
              {'Создать'}
            </AppButton>
            <AppButton onClick={() => navigate('/tasks')}>{'Отмена'}</AppButton>
          </>
        }
      />

      <AppCard secondary>
        <CreateTaskForm onSubmit={handleSubmit} errorMessage={errorMessage} />
      </AppCard>
    </section>
  )
}

export default CreateTaskPage
