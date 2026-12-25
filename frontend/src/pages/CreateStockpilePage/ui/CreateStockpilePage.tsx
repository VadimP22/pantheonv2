import { memo, useCallback, useEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { FormEvent } from 'react'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppNumericInput from '../../../shared/AppNumericInput/ui/AppNumericInput.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import ItemPicker from '../../../features/itemCompletions/ui/ItemPicker.tsx'
import { useCreateStockpile } from '../hooks/useCreateStockpile.ts'
import { validateStockpileForm } from '../lib/validateStockpileForm.ts'
import type {
  StockpileFieldErrors,
  StockpileFieldKey,
  StockpileFormValues,
} from '../lib/validateStockpileForm.ts'
import { describeCreateStockpileError } from '../../../features/Stockpile/lib/stockpileErrors.ts'
import type { CreateStockpileInputDTO } from '../../../shared/generated/dto.ts'
import styles from './CreateStockpilePage.module.css'

const FORM_ID = 'create-stockpile-form'
const FIELD_ORDER: readonly StockpileFieldKey[] = [
  'name',
  'dimension',
  'iconName',
  'x',
  'y',
  'z',
]

const initialFields: StockpileFormValues = {
  name: '',
  dimension: 'overworld',
  iconName: '',
  x: '',
  y: '',
  z: '',
}

type FieldNodeRegistrar = (field: StockpileFieldKey, node: HTMLDivElement | null) => void

interface StockpileTextFieldProps {
  id: string
  label: string
  field: 'name' | 'dimension'
  value: string
  placeholder: string
  error?: string
  onChangeField: (field: StockpileFieldKey, value: string) => void
  onFieldNode: FieldNodeRegistrar
}

const StockpileTextField = memo(function StockpileTextField({
  id,
  label,
  field,
  value,
  placeholder,
  error,
  onChangeField,
  onFieldNode,
}: StockpileTextFieldProps) {
  return (
    <div className={styles.field} ref={(node) => onFieldNode(field, node)}>
      <label htmlFor={id} className={styles.label}>
        {label}
      </label>
      <AppTextInput
        id={id}
        value={value}
        placeholder={placeholder}
        aria-invalid={error != null}
        aria-describedby={error != null ? `${id}-error` : undefined}
        onChange={(event) => onChangeField(field, event.target.value)}
      />
      {error != null && (
        <AppText id={`${id}-error`} role="alert" className={styles.fieldError}>
          {error}
        </AppText>
      )}
    </div>
  )
})

interface StockpileCoordinateFieldProps {
  axis: 'x' | 'y' | 'z'
  value: string
  error?: string
  onChangeField: (field: StockpileFieldKey, value: string) => void
  onFieldNode: FieldNodeRegistrar
}

const StockpileCoordinateField = memo(function StockpileCoordinateField({
  axis,
  value,
  error,
  onChangeField,
  onFieldNode,
}: StockpileCoordinateFieldProps) {
  const id = `create-stockpile-${axis}`
  const label = axis.toUpperCase()
  return (
    <div className={styles.field} ref={(node) => onFieldNode(axis, node)}>
      <label htmlFor={id} className={styles.label}>
        {label}
      </label>
      <AppNumericInput
        id={id}
        value={value}
        aria-invalid={error != null}
        aria-describedby={error != null ? `${id}-error` : undefined}
        onChange={(event) => onChangeField(axis, event.target.value)}
      />
      {error != null && (
        <AppText id={`${id}-error`} role="alert" className={styles.fieldError}>
          {error}
        </AppText>
      )}
    </div>
  )
})

interface StockpileIconFieldProps {
  value: string
  error?: string
  onChangeField: (field: StockpileFieldKey, value: string) => void
  onFieldNode: FieldNodeRegistrar
}

const StockpileIconField = memo(function StockpileIconField({
  value,
  error,
  onChangeField,
  onFieldNode,
}: StockpileIconFieldProps) {
  return (
    <div className={styles.field} ref={(node) => onFieldNode('iconName', node)}>
      <label className={styles.iconLabel}>
        <span className={styles.label}>{'Иконка'}</span>
        <ItemPicker
          value={value || null}
          onChange={(next) => onChangeField('iconName', next ?? '')}
          placeholder="minecraft:chest"
        />
      </label>
      {error != null && (
        <AppText id="create-stockpile-icon-error" role="alert" className={styles.fieldError}>
          {error}
        </AppText>
      )}
    </div>
  )
})

interface CreateStockpileFormProps {
  onSubmit: (input: CreateStockpileInputDTO) => void
  errorMessage: string | null
  isPending: boolean
}

const CreateStockpileForm = memo(function CreateStockpileForm({
  onSubmit,
  errorMessage,
  isPending,
}: CreateStockpileFormProps) {
  const [fields, setFields] = useState<StockpileFormValues>(initialFields)
  const [errors, setErrors] = useState<StockpileFieldErrors>({})
  const [submitted, setSubmitted] = useState(false)
  const fieldRefs = useRef<Partial<Record<StockpileFieldKey, HTMLDivElement | null>>>({})

  const onFieldNode = useCallback<FieldNodeRegistrar>((field, node) => {
    fieldRefs.current[field] = node
  }, [])

  const focusField = useCallback((field: StockpileFieldKey) => {
    const input = fieldRefs.current[field]?.querySelector<HTMLInputElement>('input')
    input?.focus()
  }, [])

  useEffect(() => {
    const input = fieldRefs.current.iconName?.querySelector<HTMLInputElement>('input')
    if (input == null) return
    if (errors.iconName != null) {
      input.setAttribute('aria-invalid', 'true')
      input.setAttribute('aria-describedby', 'create-stockpile-icon-error')
    } else {
      input.removeAttribute('aria-invalid')
      input.removeAttribute('aria-describedby')
    }
    return () => {
      input.removeAttribute('aria-invalid')
      input.removeAttribute('aria-describedby')
    }
  }, [errors.iconName])

  const handleFieldChange = useCallback(
    (field: StockpileFieldKey, value: string) => {
      const next = { ...fields, [field]: value }
      setFields(next)
      if (submitted) {
        setErrors(validateStockpileForm(next).errors)
      }
    },
    [fields, submitted],
  )

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    const result = validateStockpileForm(fields)
    setSubmitted(true)
    setErrors(result.errors)
    if (result.input == null) {
      const first = FIELD_ORDER.find((field) => result.errors[field] != null)
      if (first != null) focusField(first)
      return
    }
    if (isPending) return
    onSubmit(result.input)
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit} noValidate>
      <StockpileTextField
        id="create-stockpile-name"
        label="Название склада"
        field="name"
        value={fields.name}
        placeholder="Мой склад"
        error={errors.name}
        onChangeField={handleFieldChange}
        onFieldNode={onFieldNode}
      />

      <StockpileTextField
        id="create-stockpile-dimension"
        label="Измерение"
        field="dimension"
        value={fields.dimension}
        placeholder="overworld"
        error={errors.dimension}
        onChangeField={handleFieldChange}
        onFieldNode={onFieldNode}
      />

      <StockpileIconField
        value={fields.iconName}
        error={errors.iconName}
        onChangeField={handleFieldChange}
        onFieldNode={onFieldNode}
      />

      <div className={styles.coords}>
        {(['x', 'y', 'z'] as const).map((axis) => (
          <StockpileCoordinateField
            key={axis}
            axis={axis}
            value={fields[axis]}
            error={errors[axis]}
            onChangeField={handleFieldChange}
            onFieldNode={onFieldNode}
          />
        ))}
      </div>

      {errorMessage != null && (
        <AppText role="alert" className={styles.error}>
          {errorMessage}
        </AppText>
      )}
    </form>
  )
})

export function CreateStockpilePage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateStockpile()
  const handleSubmit = useCallback(
    (input: CreateStockpileInputDTO) => {
      mutate(input, {
        onSuccess: (created) => {
          if (Number.isInteger(created.id) && created.id > 0) {
            navigate(`/stockpiles/${created.id}`)
          } else {
            navigate('/stockpiles')
          }
        },
      })
    },
    [mutate, navigate],
  )
  const errorMessage = isError ? describeCreateStockpileError(error) : null

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Склады / Создание"
        title="Создание склада"
        description="Заполните параметры нового склада и его топологии хранения."
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={isPending}>
              {'Создать'}
            </AppButton>
            <AppButton onClick={() => navigate('/stockpiles')}>{'Отмена'}</AppButton>
          </>
        }
      />

      <AppCard secondary>
        <CreateStockpileForm
          onSubmit={handleSubmit}
          errorMessage={errorMessage}
          isPending={isPending}
        />
      </AppCard>
    </section>
  )
}

export default CreateStockpilePage
