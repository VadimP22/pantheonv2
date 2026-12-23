import { memo } from 'react'
import AppBanner from '../../../shared/AppBanner/ui/AppBanner.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import AppProgressBar from '../../../shared/AppProgressBar/ui/AppProgressBar.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import styles from './ProjectProgressCard.module.css'

export interface ProjectProgressCardProps {
  iconId: string
  progressPercent: number
}

export const ProjectProgressCard = memo(function ProjectProgressCard({ iconId, progressPercent }: ProjectProgressCardProps) {
  return (
    <AppBanner className={styles.root}>
      <div className={styles.row}>
        <div className={styles.group}>
          <AppMinecraftIcon name={iconId} size={52} />
          <div className={styles.meta}>
            <span className={styles.value}>{progressPercent}%</span>
            <AppText className={styles.caption}>{'общий прогресс ресурсов'}</AppText>
          </div>
        </div>
        <AppProgressBar
          value={progressPercent}
          className={styles.bar}
          ariaLabel="Общий прогресс проекта"
        />
      </div>
    </AppBanner>
  )
})

export default ProjectProgressCard
