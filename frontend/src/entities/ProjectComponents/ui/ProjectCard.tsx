import { useLayoutEffect, useRef, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { AppCard } from '../../../shared/AppCard/ui/AppCard'
import { AppMinecraftIcon } from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon'
import { AppBadge } from '../../../shared/AppBadge/ui/AppBadge'
import { AppTitle } from '../../../shared/AppTitle/ui/AppTitle'
import { AppText } from '../../../shared/AppText/ui/AppText'
import { AppProgressBar } from '../../../shared/AppProgressBar/ui/AppProgressBar'
import AppTextButton from '../../../shared/AppTextButton/ui/AppTextButton.tsx'
import { formatUpdatedAt } from '../../../shared/lib/formatUpdatedAt'
import type { ProjectCardProps } from './ProjectCard.types'
import styles from './ProjectCard.module.css'

/**
 * Карточка проекта 360×280 (AppCard).
 * Порядок: header (иконка 40 + бейдж), название (h2), описание, прогресс + «Собрано ресурсов»,
 * divider, низ (N задач + updated_at слева, кнопка «Открыть» справа).
 */
export function ProjectCard({ item }: ProjectCardProps) {
  const navigate = useNavigate()
  const nameRef = useRef<HTMLDivElement>(null)
  const [nameOverflowing, setNameOverflowing] = useState(false)

  // Детектор реального переполнения заголовка: включаем затухание,
  // только если scrollWidth обёртки превышает её clientWidth.
  // ResizeObserver ловит изменение ширины контейнера; пере-проверка
  // при смене имени — через зависимости эффекта.
  useLayoutEffect(() => {
    const el = nameRef.current
    if (!el) return
    const check = () => setNameOverflowing(el.scrollWidth > el.clientWidth)
    check()
    const observer = new ResizeObserver(check)
    observer.observe(el)
    return () => observer.disconnect()
  }, [item.name])

  return (
    <AppCard className={styles.root}>
      <div className={styles.headerRow}>
        <AppMinecraftIcon name={item.icon_id} size={40} />
        <AppBadge priority={item.priority} />
      </div>
      <div
        ref={nameRef}
        className={
          nameOverflowing ? `${styles.name} ${styles.nameOverflow}` : styles.name
        }
      >
        <AppTitle level={2} className={styles.nameText}>{item.name}</AppTitle>
      </div>
      <AppText>{item.description}</AppText>
      <div className={styles.progressRow}>
        <AppProgressBar value={item.progress_percent} />
      </div>
      <div className={styles.caption}>
        <AppText>Собрано ресурсов</AppText>
        <AppText>{item.progress_percent}%</AppText>
      </div>
      <div className={styles.divider} />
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
