import { memo, useCallback, useEffect, useRef, useState } from 'react'
import type { FormEvent, RefObject } from 'react'
import { useNavigate } from 'react-router-dom'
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
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts'
import { useCreateTask } from '../hooks/useCreateTask.ts'
import {
  describeTaskMutationError,
  isValidTaskId,
  validateTaskFormFields,
} from '../../../features/Task/lib/taskValidation.ts'
import type { TaskFormFieldErrors } from '../../../features/Task/lib/taskValidation.ts'
import type { CreateTaskInputDTO } from '../../../shared/generated/dto.ts'
import styles from './CreateTaskPage.module.css'

const FORM_ID = 'create-task-form'
const TYPE_LABEL_ID = 'create-task-type-label'

const FIELD_IDS = {
  name: 'create-task-name',
  description: 'create-task-description',
  iconItemName: 'create-task-icon',
  itemId: 'create-task-item',
  itemCount: 'create-task-item-count',
  targetItemCount: 'create-task-target-count',
  stockpileId: 'create-task-stockpile',
  projectId: 'create-task-project',
} as const

type ErrorField = keyof TaskFormFieldErrors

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

const ERROR_BY_FIELD: Partial<Record<FieldKey, ErrorField>> = {
  name: 'name',
  iconItemName: 'iconItemName',
  itemId: 'itemId',
  itemCount: 'itemCount',
  targetItemCount: 'targetItemCount',
  stockpileId: 'stockpileId',
}

function readPickerValue(wrapper: HTMLElement | null): string {
  return wrapper?.querySelector('input')?.value ?? ''
}

function errorFieldOrder(isCheckbox: boolean): ErrorField[] {
  return isCheckbox
    ? ['name', 'iconItemName']
    : ['name', 'itemId', 'itemCount', 'targetItemCount', 'stockpileId']
}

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
      <AppText id={TYPE_LABEL_ID} className={styles.label}>{'Тип задачи'}</AppText>
      <div role="group" aria-labelledby={TYPE_LABEL_ID}>
        <TabSelector tabs={TASK_TYPE_TABS} value={value} onChange={onChangeType} />
      </div>
    </div>
  )
})

interface TaskTextFieldProps {
  id: string
  label: string
  field: FieldKey
  value: string
  placeholder: string
  error?: string
  onChangeField: (field: FieldKey, value: string) => void
}

const TaskTextField = memo(function TaskTextField({
  id,
  label,
  field,
  value,
  placeholder,
  error,
  onChangeField,
}: TaskTextFieldProps) {
  return (
    <div className={styles.field}>
      <label htmlFor={id} className={styles.label}>{label}</label>
      <AppTextInput
        id={id}
        value={value}
        placeholder={placeholder}
        onChange={(e) => onChangeField(field, e.target.value)}
        aria-invalid={error != null || undefined}
        aria-describedby={error != null ? `${id}-error` : undefined}
      />
      {error != null && (
        <AppText id={`${id}-error`} className={styles.error} role="alert">
          {error}
        </AppText>
      )}
    </div>
  )
})

interface TaskNumericFieldProps {
  id: string
  label: string
  field: FieldKey
  value: string
  error?: string
  onChangeField: (field: FieldKey, value: string) => void
}

const TaskNumericField = memo(function TaskNumericField({
  id,
  label,
  field,
  value,
  error,
  onChangeField,
}: TaskNumericFieldProps) {
  return (
    <div className={styles.field}>
      <label htmlFor={id} className={styles.label}>{label}</label>
      <AppNumericInput
        id={id}
        value={value}
        onChange={(e) => onChangeField(field, e.target.value)}
        aria-invalid={error != null || undefined}
        aria-describedby={error != null ? `${id}-error` : undefined}
      />
      {error != null && (
        <AppText id={`${id}-error`} className={styles.error} role="alert">
          {error}
        </AppText>
      )}
    </div>
  )
})

interface TaskPickerFieldProps {
  id: string
  label: string
  value: string
  placeholder: string
  error?: string
  wrapperRef: RefObject<HTMLSpanElement | null>
  onChange: (next: string | null) => void
}

const TaskPickerField = memo(function TaskPickerField({
  id,
  label,
  value,
  placeholder,
  error,
  wrapperRef,
  onChange,
}: TaskPickerFieldProps) {
  return (
    <div className={styles.field}>
      <label htmlFor={id} className={styles.label}>{label}</label>
      <span ref={wrapperRef} className={styles.pickerWrapper}>
        <ItemPicker
          value={value || null}
          onChange={onChange}
          placeholder={placeholder}
        />
      </span>
      {error != null && (
        <AppText id={`${id}-error`} className={styles.error} role="alert">
          {error}
        </AppText>
      )}
    </div>
  )
})

interface TaskStockpileFieldProps {
  value: string
  label: string
  optional: boolean
  invalid: boolean
  error?: string
  wrapperRef: RefObject<HTMLSpanElement | null>
  onChange: (next: string | null) => void
}

const TaskStockpileField = memo(function TaskStockpileField({
  value,
  label,
  optional,
  invalid,
  error,
  wrapperRef,
  onChange,
}: TaskStockpileFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{label}</AppText>
      <span ref={wrapperRef} className={styles.pickerWrapper}>
        <StockpilePicker
          value={value === '' ? null : value}
          onChange={onChange}
          optional={optional}
          placeholder="Выберите склад…"
          invalid={invalid}
          ariaLabel={label}
          ariaDescribedBy={error != null ? `${FIELD_IDS.stockpileId}-error` : undefined}
        />
      </span>
      {error != null && (
        <AppText id={`${FIELD_IDS.stockpileId}-error`} className={styles.error} role="alert">
          {error}
        </AppText>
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
      <AppText className={styles.label}>{'Проект'}</AppText>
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
  onCheckingChange?: (checking: boolean) => void
  errorMessage: string | null
}

const CreateTaskForm = memo(function CreateTaskForm({
  onSubmit,
  onCheckingChange,
  errorMessage,
}: CreateTaskFormProps) {
  const [fields, setFields] = useState<Fields>(initialFields)
  const [errors, setErrors] = useState<TaskFormFieldErrors>({})
  const [formError, setFormError] = useState<string | null>(null)
  const [isChecking, setIsChecking] = useState(false)
  const itemPickerRef = useRef<HTMLSpanElement>(null)
  const iconPickerRef = useRef<HTMLSpanElement>(null)
  const stockpileRef = useRef<HTMLSpanElement>(null)
  const focusFieldRef = useRef<ErrorField | null>(null)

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
    const syncInput = (
      wrapper: HTMLElement | null,
      id: string,
      label: string,
      error: string | undefined,
    ) => {
      const input = wrapper?.querySelector('input')
      if (input == null) return
      input.id = id
      input.setAttribute('aria-label', label)
      if (error != null) {
        input.setAttribute('aria-invalid', 'true')
        input.setAttribute('aria-describedby', `${id}-error`)
      } else {
        input.removeAttribute('aria-invalid')
        input.removeAttribute('aria-describedby')
      }
    }
    if (isCheckbox) {
      syncInput(
        iconPickerRef.current,
        FIELD_IDS.iconItemName,
        'Иконка (item name)',
        errors.iconItemName,
      )
    } else {
      syncInput(itemPickerRef.current, FIELD_IDS.itemId, 'ID предмета', errors.itemId)
    }
  }, [errors.iconItemName, errors.itemId, isCheckbox])

  useEffect(() => {
    const wrapper = isCheckbox ? iconPickerRef.current : itemPickerRef.current
    const input = wrapper?.querySelector('input')
    if (input == null) return
    const errorKey: ErrorField = isCheckbox ? 'iconItemName' : 'itemId'
    const clear = () => {
      setErrors((prev) => {
        if (!(errorKey in prev)) return prev
        const next = { ...prev }
        delete next[errorKey]
        return next
      })
    }
    input.addEventListener('input', clear)
    return () => input.removeEventListener('input', clear)
  }, [isCheckbox])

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

  const stockpileLabel = isCheckbox
    ? 'Целевой склад (необязательно)'
    : 'Целевой склад'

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

  const handleItemChange = useCallback(
    (next: string | null) => {
      setField('itemId', next ?? '')
    },
    [setField],
  )

  const handleIconChange = useCallback(
    (next: string | null) => {
      setField('iconItemName', next ?? '')
    },
    [setField],
  )

  const handleSubmit = async (event: FormEvent) => {
    event.preventDefault()
    if (isChecking) return
    const rawItem = isCheckbox ? '' : readPickerValue(itemPickerRef.current)
    const rawIcon = isCheckbox ? readPickerValue(iconPickerRef.current) : ''
    const validation = validateTaskFormFields({
      name: fields.name,
      isCheckbox,
      iconItemName: rawIcon,
      itemId: rawItem,
      itemCount: fields.itemCount,
      targetItemCount: fields.targetItemCount,
      stockpileId: fields.stockpileId,
    })
    if (Object.keys(validation.errors).length > 0) {
      setFormError(null)
      showErrors(validation.errors)
      return
    }

    const checkedValue = (isCheckbox ? rawIcon : rawItem).trim()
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
      onSubmit({
        name: fields.name,
        description: fields.description,
        icon_item_name: isCheckbox ? rawIcon.trim() : fields.iconItemName,
        is_checkbox: isCheckbox,
        item_id: isCheckbox ? '' : rawItem.trim(),
        item_count: isCheckbox ? 0 : validation.itemCount,
        target_item_count: isCheckbox ? 0 : validation.targetItemCount,
        stockpile_id: fields.stockpileId === '' ? undefined : Number(fields.stockpileId),
        project_id: fields.projectId === '' ? undefined : Number(fields.projectId),
      })
    } catch {
      setFormError('Не удалось проверить предмет. Попробуйте ещё раз.')
    } finally {
      setIsChecking(false)
      onCheckingChange?.(false)
    }
  }

  const shownError = formError ?? errorMessage

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <TaskTypeField value={fields.isCheckbox} onChangeType={handleTypeChange} />

      <AppHorizontalLine />

      <TaskTextField
        id={FIELD_IDS.name}
        label="Название задачи"
        field="name"
        value={fields.name}
        placeholder="Название"
        error={errors.name}
        onChangeField={setField}
      />

      <TaskTextField
        id={FIELD_IDS.description}
        label="Описание"
        field="description"
        value={fields.description}
        placeholder="Описание"
        onChangeField={setField}
      />

      {isCheckbox && (
        <TaskPickerField
          id={FIELD_IDS.iconItemName}
          label="Иконка (item name)"
          value={fields.iconItemName}
          placeholder="minecraft:barrier"
          error={errors.iconItemName}
          wrapperRef={iconPickerRef}
          onChange={handleIconChange}
        />
      )}

      {!isCheckbox && (
        <TaskPickerField
          id={FIELD_IDS.itemId}
          label="ID предмета"
          value={fields.itemId}
          placeholder="minecraft:iron_ingot"
          error={errors.itemId}
          wrapperRef={itemPickerRef}
          onChange={handleItemChange}
        />
      )}

      {!isCheckbox && (
        <>
          <TaskNumericField
            id={FIELD_IDS.itemCount}
            label="Текущее количество"
            field="itemCount"
            value={fields.itemCount}
            error={errors.itemCount}
            onChangeField={setField}
          />

          <TaskNumericField
            id={FIELD_IDS.targetItemCount}
            label="Целевое количество"
            field="targetItemCount"
            value={fields.targetItemCount}
            error={errors.targetItemCount}
            onChangeField={setField}
          />
        </>
      )}

      <TaskStockpileField
        value={fields.stockpileId}
        label={stockpileLabel}
        optional={isCheckbox}
        invalid={errors.stockpileId != null}
        error={errors.stockpileId}
        wrapperRef={stockpileRef}
        onChange={handleStockpileChange}
      />

      <TaskProjectField value={fields.projectId} onChange={handleProjectChange} />

      {shownError != null && (
        <AppText className={styles.error} role="alert">
          {shownError}
        </AppText>
      )}
    </form>
  )
})

export function CreateTaskPage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateTask()
  const [isValidating, setIsValidating] = useState(false)
  const handleSubmit = useCallback(
    (input: CreateTaskInputDTO) => {
      mutate(input, {
        onSuccess: (created) => {
          const createdId = created?.id
          navigate(
            isValidTaskId(createdId ?? 0) ? `/tasks/${createdId}` : '/tasks',
          )
        },
      })
    },
    [mutate, navigate],
  )
  const errorMessage = isError ? describeTaskMutationError(error, 'create') : null

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Задачи / Создать"
        title="Создать задачу"
        description="Заполните параметры новой задачи."
        actions={
          <>
            <AppButton
              primary
              type="submit"
              form={FORM_ID}
              disabled={isPending || isValidating}
            >
              {'Создать'}
            </AppButton>
            <AppButton onClick={() => navigate('/tasks')}>{'Отмена'}</AppButton>
          </>
        }
      />

      <AppCard secondary>
        <CreateTaskForm
          onSubmit={handleSubmit}
          onCheckingChange={setIsValidating}
          errorMessage={errorMessage}
        />
      </AppCard>
    </section>
  )
}

export default CreateTaskPage
