import { memo } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import styles from './TaskProjectLink.module.css'

export interface TaskProjectLinkProjectStatusProps {
  isPending: boolean
  isFetching: boolean
  isError: boolean
  onRetry: () => void
}

export const TaskProjectLinkProjectStatus = memo(function TaskProjectLinkProjectStatus({
  isPending,
  isFetching,
  isError,
  onRetry,
}: TaskProjectLinkProjectStatusProps) {
  if (isPending || (isFetching && !isError)) {
    return (
      <AppText className={styles.status} role="status">
        {'Загрузка проекта…'}
      </AppText>
    )
  }
  if (!isError) return null
  return (
    <div className={styles.errorBlock}>
      <AppText className={styles.error} role="alert">
        {'Не удалось загрузить проект. Попробуйте ещё раз.'}
      </AppText>
      <AppButton type="button" disabled={isFetching} onClick={onRetry}>
        {'Повторить'}
      </AppButton>
    </div>
  )
})

export default TaskProjectLinkProjectStatus
