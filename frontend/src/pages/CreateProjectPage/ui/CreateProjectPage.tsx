import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import type { FormEvent } from 'react'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppDropDown from '../../../shared/AppDropDown/ui/AppDropDown.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import { useCreateProject } from '../hooks/useCreateProject.ts'
import styles from './CreateProjectPage.module.css'

/** Идентификатор формы, чтобы кнопка «Создать» из слота хэдера могла её сабмитить. */
const FORM_ID = 'create-project-form'

/** Начальное состояние полей формы. */
const initialFields = { name: '', description: '', iconId: '', priority: '1' }
type Fields = typeof initialFields

const PRIORITY_OPTIONS = [
  { value: '1', label: 'Низкий' },
  { value: '2', label: 'Средний' },
  { value: '3', label: 'Высокий' },
] as const

/** Страница /projects/create: форма создания проекта (зеркало CreateTaskPage/CreateStockpilePage). */
export function CreateProjectPage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateProject()
  const [fields, setFields] = useState<Fields>(initialFields)

  const setField = (key: keyof Fields) => (value: string) =>
    setFields(prev => ({ ...prev, [key]: value }))

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    if (fields.name.trim() === '') {
      alert('Название проекта не может быть пустым')
      return
    }
    mutate(
      {
        name: fields.name.trim(),
        description: fields.description.trim(),
        icon_id: fields.iconId.trim(),
        priority: Number(fields.priority) as 1 | 2 | 3,
      },
      { onSuccess: () => navigate('/projects') },
    )
  }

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
        <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
          <div className={styles.field}>
            <AppText className={styles.label}>{'Название проекта'}</AppText>
            <AppTextInput
              value={fields.name}
              placeholder="Название"
              onChange={(e) => setField('name')(e.target.value)}
            />
          </div>

          <div className={styles.field}>
            <AppText className={styles.label}>{'Описание'}</AppText>
            <AppTextInput
              value={fields.description}
              placeholder="Описание"
              onChange={(e) => setField('description')(e.target.value)}
            />
          </div>

          <div className={styles.field}>
            <AppText className={styles.label}>{'Иконка'}</AppText>
            <AppTextInput
              value={fields.iconId}
              placeholder="minecraft:iron"
              onChange={(e) => setField('iconId')(e.target.value)}
            />
          </div>

          <div className={styles.field}>
            <AppText className={styles.label}>{'Приоритет'}</AppText>
            <AppDropDown
              value={fields.priority}
              onChange={(e) => setField('priority')(e.target.value)}
            >
              {PRIORITY_OPTIONS.map(o => (
                <option key={o.value} value={o.value}>{o.label}</option>
              ))}
            </AppDropDown>
          </div>

          {isError && <AppText className={styles.error}>{`Ошибка: ${error?.message}`}</AppText>}
        </form>
      </AppCard>
    </section>
  )
}

export default CreateProjectPage
