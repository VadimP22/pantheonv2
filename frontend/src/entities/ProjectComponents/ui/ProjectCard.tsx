import { memo, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import { AppCard } from '../../../shared/AppCard/ui/AppCard'
import { AppMinecraftIcon } from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon'
import { AppBadge } from '../../../shared/AppBadge/ui/AppBadge'
import { AppOverflowTitle } from '../../../shared/AppOverflowTitle/ui/AppOverflowTitle'
import { AppText } from '../../../shared/AppText/ui/AppText'
import { AppProgressBar } from '../../../shared/AppProgressBar/ui/AppProgressBar'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import AppTextButton from '../../../shared/AppTextButton/ui/AppTextButton.tsx'
import { formatUpdatedAt } from '../../../shared/lib/formatUpdatedAt'
import { formatTaskCount } from '../lib/pluralizeRu.ts'
import type { ProjectCardProps } from './ProjectCard.types'
import styles from './ProjectCard.module.css'

export const ProjectCard = memo(function ProjectCard({ item }: ProjectCardProps) {
  const navigate = useNavigate()
  const handleOpen = useCallback(() => {
    navigate(`/projects/${item.id}`)
  }, [navigate, item.id])

  return (
    <AppCard className={styles.root}>
      <div className={styles.headerRow}>
        <AppMinecraftIcon name={item.icon_id} size={40} />
        <AppBadge priority={item.priority} />
      </div>
      <AppOverflowTitle level={2} className={styles.nameText}>
        {item.name}
      </AppOverflowTitle>
      <AppText>{item.description}</AppText>
      <AppHorizontalLine className={styles.divider} />
      <div className={styles.progressRow}>
        <AppProgressBar value={item.progress_percent} />
      </div>
      <div className={styles.caption}>
        <AppText>Собрано ресурсов</AppText>
        <AppText>{item.progress_percent}%</AppText>
      </div>
      <div className={styles.bottomRow}>
        <div className={styles.metaLeft}>
          <AppText>{formatTaskCount(item.task_count)}</AppText>
          <AppText>{formatUpdatedAt(item.updated_at)}</AppText>
        </div>
        <AppTextButton
          aria-label={`Открыть проект «${item.name}»`}
          onClick={handleOpen}
        >
          Открыть
        </AppTextButton>
      </div>
    </AppCard>
  )
})

export default ProjectCard
