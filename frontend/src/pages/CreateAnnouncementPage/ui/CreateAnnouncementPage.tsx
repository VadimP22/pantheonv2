import { memo, useCallback, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { FormEvent } from 'react'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppTextArea from '../../../shared/AppTextArea/ui/AppTextArea.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import { useCreateAnnouncement } from '../hooks/useCreateAnnouncement.ts'
import type { CreateAnnouncementDraftDTO } from '../hooks/useCreateAnnouncement.ts'
import styles from './CreateAnnouncementPage.module.css'

const FORM_ID = 'create-announcement-form'

const initialFields = { title: '', description: '', content: '' }
type Fields = typeof initialFields
type FieldKey = keyof Fields

interface AnnouncementFieldProps {
  label: string
  field: FieldKey
  value: string
  placeholder: string
  multiline?: boolean
  onChangeField: (field: FieldKey, value: string) => void
}

const AnnouncementField = memo(function AnnouncementField({
  label,
  field,
  value,
  placeholder,
  multiline = false,
  onChangeField,
}: AnnouncementFieldProps) {
  return (
    <div className={styles.field}>
      <AppText className={styles.label}>{label}</AppText>
      {multiline ? (
        <AppTextArea
          value={value}
          placeholder={placeholder}
          onChange={(e) => onChangeField(field, e.target.value)}
        />
      ) : (
        <AppTextInput
          value={value}
          placeholder={placeholder}
          onChange={(e) => onChangeField(field, e.target.value)}
        />
      )}
    </div>
  )
})

interface CreateAnnouncementFormProps {
  onSubmit: (draft: CreateAnnouncementDraftDTO) => void
  errorMessage: string | null
}

const CreateAnnouncementForm = memo(function CreateAnnouncementForm({
  onSubmit,
  errorMessage,
}: CreateAnnouncementFormProps) {
  const [fields, setFields] = useState<Fields>(initialFields)
  const setField = useCallback((key: FieldKey, value: string) => {
    setFields((prev) => ({ ...prev, [key]: value }))
  }, [])

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    if (fields.title.trim() === '') {
      window.alert('Название объявления не может быть пустым')
      return
    }
    onSubmit({
      title: fields.title.trim(),
      description: fields.description.trim(),
      content: fields.content,
    })
  }

  return (
    <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
      <AnnouncementField
        label="Название"
        field="title"
        value={fields.title}
        placeholder="Название"
        onChangeField={setField}
      />

      <AnnouncementField
        label="Описание"
        field="description"
        value={fields.description}
        placeholder="Описание"
        multiline
        onChangeField={setField}
      />

      <AnnouncementField
        label="Содержимое (markdown)"
        field="content"
        value={fields.content}
        placeholder="Текст в формате markdown"
        multiline
        onChangeField={setField}
      />

      {errorMessage != null && <AppText className={styles.error}>{errorMessage}</AppText>}
    </form>
  )
})

export function CreateAnnouncementPage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateAnnouncement()
  const handleSubmit = useCallback(
    (draft: CreateAnnouncementDraftDTO) => {
      mutate(draft, { onSuccess: () => navigate('/announcements') })
    },
    [mutate, navigate],
  )
  const errorMessage = isError ? `Ошибка: ${error?.message}` : null

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Объявления / Создать"
        title="Создать объявление"
        description="Заполните заголовок, описание и содержимое объявления."
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={isPending}>
              {'Создать'}
            </AppButton>
            <AppButton onClick={() => navigate('/announcements')}>{'Отмена'}</AppButton>
          </>
        }
      />

      <AppCard secondary>
        <CreateAnnouncementForm onSubmit={handleSubmit} errorMessage={errorMessage} />
      </AppCard>
    </section>
  )
}

export default CreateAnnouncementPage
