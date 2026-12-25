import { useCallback, useId, useState } from 'react'
import type { FormEvent } from 'react'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppTextArea from '../../../shared/AppTextArea/ui/AppTextArea.tsx'
import styles from './AnnouncementForm.module.css'

export interface AnnouncementFormValues {
  title: string
  description: string
  content: string
}

export interface AnnouncementFormProps {
  formId: string
  initialValues: AnnouncementFormValues
  errorMessage: string | null
  onSubmit: (values: AnnouncementFormValues) => void
}

export function AnnouncementForm({
  formId,
  initialValues,
  errorMessage,
  onSubmit,
}: AnnouncementFormProps) {
  const titleId = useId()
  const descriptionId = useId()
  const contentId = useId()
  const titleErrorId = useId()
  const [fields, setFields] = useState<AnnouncementFormValues>(initialValues)
  const [titleError, setTitleError] = useState<string | null>(null)

  const setField = useCallback((key: keyof AnnouncementFormValues, value: string) => {
    setFields((prev) => ({ ...prev, [key]: value }))
    if (key === 'title') {
      setTitleError(null)
    }
  }, [])

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    const title = fields.title.trim()
    const description = fields.description.trim()
    if (title === '') {
      setTitleError('Название объявления не может быть пустым')
      document.getElementById(titleId)?.focus()
      return
    }
    setTitleError(null)
    onSubmit({ title, description, content: fields.content })
  }

  return (
    <form id={formId} noValidate className={styles.form} onSubmit={handleSubmit}>
      <div className={styles.field}>
        <label htmlFor={titleId} className={styles.label}>
          {'Название'}
        </label>
        <AppTextInput
          id={titleId}
          name="title"
          value={fields.title}
          placeholder="Название"
          required
          aria-invalid={titleError != null}
          aria-describedby={titleError != null ? titleErrorId : undefined}
          onChange={(e) => setField('title', e.target.value)}
        />
        {titleError != null && (
          <AppText id={titleErrorId} role="alert" className={styles.error}>
            {titleError}
          </AppText>
        )}
      </div>

      <div className={styles.field}>
        <label htmlFor={descriptionId} className={styles.label}>
          {'Описание'}
        </label>
        <AppTextArea
          id={descriptionId}
          name="description"
          value={fields.description}
          placeholder="Описание"
          onChange={(e) => setField('description', e.target.value)}
        />
      </div>

      <div className={styles.field}>
        <label htmlFor={contentId} className={styles.label}>
          {'Содержимое (markdown)'}
        </label>
        <AppTextArea
          id={contentId}
          name="content"
          value={fields.content}
          placeholder="Текст в формате markdown"
          onChange={(e) => setField('content', e.target.value)}
        />
      </div>

      {errorMessage != null && (
        <AppText className={styles.error} role="alert">
          {errorMessage}
        </AppText>
      )}
    </form>
  )
}

export default AnnouncementForm
