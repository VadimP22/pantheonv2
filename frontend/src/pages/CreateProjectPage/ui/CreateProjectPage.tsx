import { memo, useCallback, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { FormEvent } from 'react'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppDropDown from '../../../shared/AppDropDown/ui/AppDropDown.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import ItemPicker from '../../../features/itemCompletions/ui/ItemPicker.tsx'
import { useCreateProject } from '../hooks/useCreateProject.ts'
import type { CreateProjectInputDTO } from '../../../shared/generated/dto.ts'
import styles from './CreateProjectPage.module.css'

const FORM_ID = 'create-project-form'

const initialFields = { name: '', description: '', iconId: '', priority: '1' }
type Fields = typeof initialFields
type FieldKey = keyof Fields

const PRIORITY_OPTIONS = [
  { value: '1', label: 'Низкий' },
  { value: '2', label: 'Средний' },
  { value: '3', label: 'Высокий' },
] as const

interface ProjectTextFieldProps {
  label: string
  field: FieldKey
  value: string
  placeholder: string
  onChangeField: (field: FieldKey, value: string) => void
}

const ProjectTextField = memo(function ProjectTextField({
  label,
  field,
  value,
  placeholder,
  onChangeField,
}: ProjectTextFieldProps) {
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

interface ProjectPriorityFieldProps {
  value: string
  onChangeField: (field: FieldKey, value: string) => void
}

const ProjectPriorityField = memo(function ProjectPriorityField({
  value,
  onChangeField,
}: ProjectPriorityFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{'Приоритет'}</AppText>
      <AppDropDown
        value={value}
        onChange={(e) => onChangeField('priority', e.target.value)}
      >
        {PRIORITY_OPTIONS.map((o) => (
          <option key={o.value} value={o.value}>{o.label}</option>
        ))}
      </AppDropDown>
    </div>
  )
})

interface CreateProjectFormProps {
  onSubmit: (input: CreateProjectInputDTO) => void
  errorMessage: string | null
}

const CreateProjectForm = memo(function CreateProjectForm({
  onSubmit,
  errorMessage,
}: CreateProjectFormProps) {
  const [fields, setFields] = useState<Fields>(initialFields)
  const setField = useCallback((key: FieldKey, value: string) => {
    setFields((prev) => ({ ...prev, [key]: value }))
  }, [])

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    if (fields.name.trim() === '') {
      alert('Название проекта не может быть пустым')
      return
    }
    if (fields.iconId.trim() === '') {
      alert('Укажите иконку')
      return
    }
    onSubmit({
      name: fields.name.trim(),
      description: fields.description.trim(),
      icon_id: fields.iconId.trim(),
      priority: Number(fields.priority) as 1 | 2 | 3,
    })
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <ProjectTextField
        label="Название проекта"
        field="name"
        value={fields.name}
        placeholder="Название"
        onChangeField={setField}
      />

      <ProjectTextField
        label="Описание"
        field="description"
        value={fields.description}
        placeholder="Описание"
        onChangeField={setField}
      />

      <div className={styles.field}>
        <AppText className={styles.label}>{'Иконка'}</AppText>
        <ItemPicker
          value={fields.iconId || null}
          onChange={(next) => setField('iconId', next ?? '')}
          placeholder="minecraft:iron"
        />
      </div>

      <ProjectPriorityField value={fields.priority} onChangeField={setField} />

      {errorMessage != null && <AppText className={styles.error}>{errorMessage}</AppText>}
    </form>
  )
})

export function CreateProjectPage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateProject()
  const handleSubmit = useCallback(
    (input: CreateProjectInputDTO) => {
      mutate(input)
    },
    [mutate],
  )
  const errorMessage = isError ? `Ошибка: ${error?.message}` : null

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Проекты / Создание"
        title="Создать проект"
        description="Заполните параметры нового проекта."
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={isPending}>
              {'Создать'}
            </AppButton>
            <AppButton onClick={() => navigate('/projects')}>{'Отмена'}</AppButton>
          </>
        }
      />

      <AppCard secondary>
        <CreateProjectForm onSubmit={handleSubmit} errorMessage={errorMessage} />
      </AppCard>
    </section>
  )
}

export default CreateProjectPage
