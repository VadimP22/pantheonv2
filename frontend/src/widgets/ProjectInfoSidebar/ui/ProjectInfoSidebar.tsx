import AppBadge from '../../../shared/AppBadge/ui/AppBadge.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppProgressBar from '../../../shared/AppProgressBar/ui/AppProgressBar.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import { formatUpdatedAt } from '../../../shared/lib/formatUpdatedAt.ts'
import type { ProjectDTO } from '../../../shared/generated/dto.ts'
import styles from './ProjectInfoSidebar.module.css'

export interface ProjectInfoSidebarProps {
  project: ProjectDTO
}

export function ProjectInfoSidebar({ project }: ProjectInfoSidebarProps) {
  const hasIcon = project.icon_id.trim() !== ''
  const hasValidPriority = project.priority === 1 || project.priority === 2 || project.priority === 3
  const hasDescription = project.description.trim() !== ''
  const hasProgress = Number.isFinite(project.progress_percent)
  const hasTaskCount = Number.isFinite(project.task_count)
  const updatedLabel = formatUpdatedAt(project.updated_at)

  return (
    <AppCard className={styles.card}>
      <div className={styles.root}>
        <div className={styles.header}>
          {hasIcon && <AppMinecraftIcon name={project.icon_id} size={40} />}
          {hasValidPriority ? (
            <span className={styles.badgeSlot}>
              <AppBadge priority={project.priority} />
            </span>
          ) : (
            <AppText className={styles.priorityFallback}>{'Приоритет не указан'}</AppText>
          )}
        </div>
        <AppText className={styles.description}>
          {hasDescription ? project.description : 'Описание не задано.'}
        </AppText>
        <AppHorizontalLine />
        <div className={styles.stats}>
          <div className={styles.statRow}>
            <AppText className={styles.statLabel}>{'Прогресс'}</AppText>
            <AppText className={styles.statValue}>
              {hasProgress ? `${project.progress_percent}%` : '—'}
            </AppText>
          </div>
          {hasProgress && (
            <AppProgressBar value={project.progress_percent} ariaLabel="Прогресс проекта" />
          )}
          <div className={styles.statRow}>
            <AppText className={styles.statLabel}>{'Задач'}</AppText>
            <AppText className={styles.statValue}>
              {hasTaskCount ? String(project.task_count) : '—'}
            </AppText>
          </div>
          <AppText className={styles.updated}>
            {updatedLabel || 'Дата обновления не указана'}
          </AppText>
        </div>
      </div>
    </AppCard>
  )
}

export default ProjectInfoSidebar
