import { useNavigate } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AnnouncementsList from '../../../widgets/AnnouncementsList/ui/AnnouncementsList.tsx'

/** Страница /announcements: список объявлений. */
export function AnnouncementsPage() {
  const navigate = useNavigate()
  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Объявления"
        title="Объявления"
        description="Список объявлений: заголовок и предпросмотр содержимого."
        actions={
          <AppButton primary onClick={() => navigate('/announcements/create')}>
            {'Создать объявление'}
          </AppButton>
        }
      />
      <AnnouncementsList />
    </section>
  )
}

export default AnnouncementsPage
