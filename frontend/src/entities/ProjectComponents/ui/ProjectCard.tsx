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
import type { ProjectCardProps } from './ProjectCard.types'
import styles from './ProjectCard.module.css'

/**
 * Карточка проекта 360×280 (AppCard).
 * Порядок: header (иконка 40 + бейдж), название (h2), описание, divider,
 * прогресс + «Собрано ресурсов», низ (N задач + updated_at слева, кнопка «Открыть» справа).
 */
export function ProjectCard({ item }: ProjectCardProps) {
  const navigate = useNavigate()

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
          <AppText>{item.task_count} задач</AppText>
          <AppText>{formatUpdatedAt(item.updated_at)}</AppText>
        </div>
        <AppTextButton onClick={() => navigate(`/projects/${item.id}`)}>Открыть</AppTextButton>
      </div>
    </AppCard>
  )
}

export default ProjectCard
