import { useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AnnouncementForm from '../../../entities/AnnouncementComponents/ui/AnnouncementForm.tsx'
import type { AnnouncementFormValues } from '../../../entities/AnnouncementComponents/ui/AnnouncementForm.tsx'
import { useCreateAnnouncement } from '../hooks/useCreateAnnouncement.ts'

const FORM_ID = 'create-announcement-form'

const initialValues: AnnouncementFormValues = { title: '', description: '', content: '' }

export function CreateAnnouncementPage() {
  const navigate = useNavigate()
  const { mutate, isPending, isError, error } = useCreateAnnouncement()
  const handleSubmit = useCallback(
    (values: AnnouncementFormValues) => {
      mutate(values, { onSuccess: () => navigate('/announcements') })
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
        <AnnouncementForm
          formId={FORM_ID}
          initialValues={initialValues}
          errorMessage={errorMessage}
          onSubmit={handleSubmit}
        />
      </AppCard>
    </section>
  )
}

export default CreateAnnouncementPage
