import AnnouncementCard from '../../../entities/AnnouncementComponents/ui/AnnouncementCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import { useAnnouncements } from '../hooks/useAnnouncements.ts'
import styles from './AnnouncementsList.module.css'

export interface AnnouncementsListProps {
  /** Внешние классы для корневого контейнера. */
  className?: string
}

/**
 * Виджет списка объявлений: вертикальный список карточек без пагинации.
 * Данные подгружаются с сервера через TanStack Query.
 */
export function AnnouncementsList({ className }: AnnouncementsListProps) {
  const { data, isPending, isError, error } = useAnnouncements()
  const rootClassName = className ? `${styles.root} ${className}` : styles.root

  if (isPending && !data) {
    return <AppText className={rootClassName}>{'Загрузка объявлений…'}</AppText>
  }

  if (isError) {
    return (
      <AppText className={rootClassName}>
        {`Не удалось загрузить объявления: ${error instanceof Error ? error.message : String(error)}`}
      </AppText>
    )
  }

  const items = data ?? []

  return (
    <section className={rootClassName}>
      {items.length === 0 ? (
        <AppText>{'Пока нет объявлений'}</AppText>
      ) : (
        items.map((item) => <AnnouncementCard key={item.id} item={item} />)
      )}
    </section>
  )
}

export default AnnouncementsList
