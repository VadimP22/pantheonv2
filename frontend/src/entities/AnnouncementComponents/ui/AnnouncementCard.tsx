import { AppCard } from '../../../shared/AppCard/ui/AppCard.tsx'
import { AppOverflowTitle } from '../../../shared/AppOverflowTitle/ui/AppOverflowTitle.tsx'
import { AppText } from '../../../shared/AppText/ui/AppText.tsx'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { useAnnouncementMarkdown } from '../hooks/useAnnouncementMarkdown.ts'
import styles from './AnnouncementCard.module.css'

export interface AnnouncementCardProps {
  item: AnnouncementDTO
}

export function AnnouncementCard({ item }: AnnouncementCardProps) {
  const needsContent = item.description.trim() === ''
  const hasProvidedContent = item.content !== undefined
  const { data } = useAnnouncementMarkdown(
    item.markdown_file_id,
    needsContent && !hasProvidedContent,
  )
  const preview = !needsContent
    ? item.description
    : hasProvidedContent
      ? (item.content ?? '')
      : (data?.content ?? '')

  return (
    <AppCard className={styles.root}>
      <AppOverflowTitle level={2} className={styles.title}>
        {item.title}
      </AppOverflowTitle>
      <AppText className={styles.preview}>{preview}</AppText>
    </AppCard>
  )
}

export default AnnouncementCard
