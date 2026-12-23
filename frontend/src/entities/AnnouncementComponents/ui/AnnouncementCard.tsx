import { AppCard } from '../../../shared/AppCard/ui/AppCard.tsx'
import { AppMarkdown } from '../../../shared/AppMarkdown/ui/AppMarkdown.tsx'
import { AppOverflowTitle } from '../../../shared/AppOverflowTitle/ui/AppOverflowTitle.tsx'
import { AppText } from '../../../shared/AppText/ui/AppText.tsx'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { useAnnouncementMarkdown } from '../hooks/useAnnouncementMarkdown.ts'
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
      <AppOverflowTitle level={2} className={styles.title}>
        {item.title}
      </AppOverflowTitle>
      {hasDescription ? (
        <AppText className={styles.description}>{item.description}</AppText>
      ) : null}
      {body !== undefined ? <AppMarkdown className={styles.body} content={body} /> : null}
    </AppCard>
  )
}

export default AnnouncementCard
