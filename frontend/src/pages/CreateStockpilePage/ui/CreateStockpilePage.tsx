import { memo, useCallback, useState } from 'react'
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
import type { CreateStockpileInputDTO } from '../../../shared/generated/dto.ts'
import styles from './CreateStockpilePage.module.css'

const FORM_ID = 'create-stockpile-form'

const initialFields = { name: '', dimension: 'overworld', iconName: '', x: '', y: '', z: '' }
type Fields = typeof initialFields
type FieldKey = keyof Fields

interface StockpileTextFieldProps {
  label: string
  field: FieldKey
  value: string
  placeholder: string
  onChangeField: (field: FieldKey, value: string) => void
}

const StockpileTextField = memo(function StockpileTextField({
  label,
  field,
  value,
  placeholder,
  onChangeField,
}: StockpileTextFieldProps) {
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

interface StockpileCoordinateFieldProps {
  axis: 'x' | 'y' | 'z'
  value: string
  onChangeField: (field: FieldKey, value: string) => void
}

const StockpileCoordinateField = memo(function StockpileCoordinateField({
  axis,
  value,
  onChangeField,
}: StockpileCoordinateFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{axis.toUpperCase()}</AppText>
      <AppNumericInput
        value={value}
        onChange={(e) => onChangeField(axis, e.target.value)}
      />
    </div>
  )
})

interface CreateStockpileFormProps {
  onSubmit: (input: CreateStockpileInputDTO) => void
  errorMessage: string | null
}

const CreateStockpileForm = memo(function CreateStockpileForm({
  onSubmit,
  errorMessage,
}: CreateStockpileFormProps) {
  const [fields, setFields] = useState<Fields>(initialFields)
  const setField = useCallback((key: FieldKey, value: string) => {
    setFields((prev) => ({ ...prev, [key]: value }))
  }, [])

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    if (fields.iconName.trim() === '') {
      window.alert('Укажите иконку')
      return
    }
    onSubmit({
      name: fields.name,
      dimension: fields.dimension,
      icon_name: fields.iconName.trim(),
      x: Number(fields.x),
      y: Number(fields.y),
      z: Number(fields.z),
    })
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <StockpileTextField
        label="Название склада"
        field="name"
        value={fields.name}
        placeholder="Мой склад"
        onChangeField={setField}
      />

      <StockpileTextField
        label="Измерение"
        field="dimension"
        value={fields.dimension}
        placeholder="overworld"
        onChangeField={setField}
      />

      <div className={styles.field}>
        <AppText className={styles.label}>{'Иконка'}</AppText>
        <ItemPicker
          value={fields.iconName || null}
          onChange={(next) => setField('iconName', next ?? '')}
          placeholder="minecraft:chest"
        />
      </div>

      <div className={styles.coords}>
        {(['x', 'y', 'z'] as const).map((axis) => (
          <StockpileCoordinateField
            key={axis}
            axis={axis}
            value={fields[axis]}
            onChangeField={setField}
          />
        ))}
      </div>

      {errorMessage != null && <AppText className={styles.error}>{errorMessage}</AppText>}
    </form>
  )
})

export function CreateStockpilePage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateStockpile()
  const handleSubmit = useCallback(
    (input: CreateStockpileInputDTO) => {
      mutate(input, { onSuccess: () => navigate('/stockpiles') })
    },
    [mutate, navigate],
  )
  const errorMessage = isError ? `Ошибка: ${error?.message}` : null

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
        <CreateStockpileForm onSubmit={handleSubmit} errorMessage={errorMessage} />
      </AppCard>
    </section>
  )
}

export default CreateStockpilePage
