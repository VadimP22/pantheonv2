import { memo, useCallback, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { FormEvent } from 'react'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppDropDown from '../../../shared/AppDropDown/ui/AppDropDown.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import ProjectIconField from '../../../features/Project/ui/ProjectIconField.tsx'
import {
  firstInvalidFormField,
  validateProjectForm,
  type ProjectFormErrors,
} from '../../../features/Project/lib/projectForm.ts'
import { describeCreateProjectError } from '../../../features/Project/lib/projectErrors.ts'
import { useCreateProject } from '../hooks/useCreateProject.ts'
import type { CreateProjectInputDTO } from '../../../shared/generated/dto.ts'
import styles from './CreateProjectPage.module.css'

const FORM_ID = 'create-project-form'

const FIELD_IDS = {
  name: 'create-project-name',
  description: 'create-project-description',
  icon: 'create-project-icon',
  priority: 'create-project-priority',
} as const

const initialFields = { name: '', description: '', iconId: '', priority: '1' }
type Fields = typeof initialFields
type FieldKey = keyof Fields

const PRIORITY_OPTIONS = [
  { value: '1', label: 'Низкий' },
  { value: '2', label: 'Средний' },
  { value: '3', label: 'Высокий' },
] as const

interface ProjectTextFieldProps {
  id: string
  label: string
  field: FieldKey
  value: string
  placeholder: string
  error?: string
  onChangeField: (field: FieldKey, value: string) => void
}

const ProjectTextField = memo(function ProjectTextField({
  id,
  label,
  field,
  value,
  placeholder,
  error,
  onChangeField,
}: ProjectTextFieldProps) {
  const errorId = `${id}-error`
  const hasError = error != null && error !== ''
  return (
    <div className={styles.field}>
      <label className={styles.label} htmlFor={id}>{label}</label>
      <AppTextInput
        id={id}
        value={value}
        placeholder={placeholder}
        aria-invalid={hasError ? true : undefined}
        aria-describedby={hasError ? errorId : undefined}
        onChange={(e) => onChangeField(field, e.target.value)}
      />
      {hasError && (
        <AppText id={errorId} className={styles.error} role="alert">{error}</AppText>
      )}
    </div>
  )
})

interface ProjectPriorityFieldProps {
  id: string
  value: string
  error?: string
  onChangeField: (field: FieldKey, value: string) => void
}

const ProjectPriorityField = memo(function ProjectPriorityField({
  id,
  value,
  error,
  onChangeField,
}: ProjectPriorityFieldProps) {
  const errorId = `${id}-error`
  const hasError = error != null && error !== ''
  return (
    <div className={styles.field}>
      <label className={styles.label} htmlFor={id}>{'Приоритет'}</label>
      <AppDropDown
        id={id}
        value={value}
        aria-invalid={hasError ? true : undefined}
        aria-describedby={hasError ? errorId : undefined}
        onChange={(e) => onChangeField('priority', e.target.value)}
      >
        {PRIORITY_OPTIONS.map((o) => (
          <option key={o.value} value={o.value}>{o.label}</option>
        ))}
      </AppDropDown>
      {hasError && (
        <AppText id={errorId} className={styles.error} role="alert">{error}</AppText>
      )}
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
  const [errors, setErrors] = useState<ProjectFormErrors>({})
  const setField = useCallback((key: FieldKey, value: string) => {
    setFields((prev) => ({ ...prev, [key]: value }))
    if (key === 'name' || key === 'iconId' || key === 'priority') {
      setErrors((prev) => {
        if (prev[key] == null) return prev
        const next = { ...prev }
        delete next[key]
        return next
      })
    }
  }, [])

  const focusField = useCallback((field: keyof ProjectFormErrors) => {
    const id =
      field === 'name'
        ? FIELD_IDS.name
        : field === 'iconId'
          ? `${FIELD_IDS.icon}-input`
          : FIELD_IDS.priority
    document.getElementById(id)?.focus()
  }, [])

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    const nextErrors = validateProjectForm(fields)
    setErrors(nextErrors)
    const firstInvalid = firstInvalidFormField(nextErrors)
    if (firstInvalid != null) {
      focusField(firstInvalid)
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
    <form id={FORM_ID} className={styles.form} noValidate onSubmit={handleSubmit}>
      <ProjectTextField
        id={FIELD_IDS.name}
        label="Название проекта"
        field="name"
        value={fields.name}
        placeholder="Название"
        error={errors.name}
        onChangeField={setField}
      />

      <ProjectTextField
        id={FIELD_IDS.description}
        label="Описание"
        field="description"
        value={fields.description}
        placeholder="Описание"
        onChangeField={setField}
      />

      <ProjectIconField
        id={FIELD_IDS.icon}
        value={fields.iconId}
        error={errors.iconId}
        onChange={(next) => setField('iconId', next)}
      />

      <ProjectPriorityField
        id={FIELD_IDS.priority}
        value={fields.priority}
        error={errors.priority}
        onChangeField={setField}
      />

      {errorMessage != null && (
        <AppText className={styles.error} role="alert">{errorMessage}</AppText>
      )}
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
  const errorMessage = isError ? describeCreateProjectError(error) : null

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
