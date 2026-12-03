import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { FormEvent } from 'react'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppTextArea from '../../../shared/AppTextArea/ui/AppTextArea.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import { useCreateAnnouncement } from '../hooks/useCreateAnnouncement.ts'
import styles from './CreateAnnouncementPage.module.css'

/** Идентификатор формы, чтобы кнопка «Создать» из слота хедера могла её сабмитить. */
const FORM_ID = 'create-announcement-form'

/** Начальное состояние полей формы. */
const initialFields = { title: '', description: '', content: '' }
type Fields = typeof initialFields

/** Страница /announcements/create: создание объявления с markdown-содержимым. */
export function CreateAnnouncementPage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateAnnouncement()
  const [fields, setFields] = useState<Fields>(initialFields)

  const setField = (key: keyof Fields) => (value: string) =>
    setFields((prev) => ({ ...prev, [key]: value }))

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    if (fields.title.trim() === '') {
      window.alert('Название объявления не может быть пустым')
      return
    }
    mutate(
      {
        title: fields.title.trim(),
        description: fields.description.trim(),
        content: fields.content,
      },
      { onSuccess: () => navigate('/announcements') },
    )
  }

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
        <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
          <div className={styles.field}>
            <AppText className={styles.label}>{'Название'}</AppText>
            <AppTextInput
              value={fields.title}
              placeholder="Название"
              onChange={(e) => setField('title')(e.target.value)}
            />
          </div>

          <div className={styles.field}>
            <AppText className={styles.label}>{'Описание'}</AppText>
            <AppTextArea
              value={fields.description}
              placeholder="Описание"
              onChange={(e) => setField('description')(e.target.value)}
            />
          </div>

          <div className={styles.field}>
            <AppText className={styles.label}>{'Содержимое (markdown)'}</AppText>
            <AppTextArea
              value={fields.content}
              placeholder="Текст в формате markdown"
              onChange={(e) => setField('content')(e.target.value)}
            />
          </div>

          {isError && <AppText className={styles.error}>{`Ошибка: ${error?.message}`}</AppText>}
        </form>
      </AppCard>
    </section>
  )
}

export default CreateAnnouncementPage
