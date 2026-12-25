import { Link } from 'react-router-dom'
import { AppCard } from '../../../shared/AppCard/ui/AppCard.tsx'
import { AppMarkdown } from '../../../shared/AppMarkdown/ui/AppMarkdown.tsx'
import { AppOverflowTitle } from '../../../shared/AppOverflowTitle/ui/AppOverflowTitle.tsx'
import { AppText } from '../../../shared/AppText/ui/AppText.tsx'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { useAnnouncementMarkdown } from '../hooks/useAnnouncementMarkdown.ts'
import DeleteAnnouncementButton from './DeleteAnnouncementButton.tsx'
import styles from './AnnouncementCard.module.css'

export interface AnnouncementCardProps {
  item: AnnouncementDTO
}

export function AnnouncementCard({ item }: AnnouncementCardProps) {
  const hasDescription = item.description.trim() !== ''
  const hasProvidedContent = item.content !== undefined
  const { data } = useAnnouncementMarkdown(item.markdown_file_id, !hasProvidedContent)
  const content = hasProvidedContent ? item.content : data?.content
  const body = content !== undefined && content.trim() !== '' ? content : undefined

  return (
    <AppCard className={styles.root}>
      <div className={styles.content}>
        <div className={styles.titleRow}>
          <AppOverflowTitle level={2} className={styles.title}>
            {item.title}
          </AppOverflowTitle>
        </div>
        {hasDescription ? (
          <AppText className={styles.description}>{item.description}</AppText>
        ) : null}
        {body !== undefined ? (
          <div className={styles.bodyWrap}>
            <AppMarkdown className={styles.body} content={body} />
          </div>
        ) : null}
        <div className={styles.actions}>
          <Link
            to={`/announcements/${item.id}`}
            className={styles.actionLink}
            aria-label={`Читать полностью объявление «${item.title}»`}
          >
            {'Читать полностью'}
          </Link>
          <Link
            to={`/announcements/${item.id}/edit`}
            className={styles.actionLink}
            aria-label={`Редактировать объявление «${item.title}»`}
          >
            {'Редактировать'}
          </Link>
          <DeleteAnnouncementButton announcement={item} />
        </div>
      </div>
    </AppCard>
  )
}

export default AnnouncementCard
