import { useCallback, useEffect, useId, useRef } from 'react'
import type { MouseEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import { useDialogFocusTrap } from '../../../shared/lib/useDialogFocusTrap.ts'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import { useTasksViewStore } from '../store/tasksViewStore.ts'
import { useDeleteTask } from '../hooks/useDeleteTask.ts'
import { describeTaskMutationError } from '../lib/taskValidation.ts'
import styles from './TaskDeleteAction.module.css'

export interface DeleteTaskDialogProps {
  task: Pick<TaskDTO, 'id' | 'name'>
  onClose: () => void
  returnFocusTarget: HTMLElement | null
}

export function DeleteTaskDialog({
  task,
  onClose,
  returnFocusTarget,
}: DeleteTaskDialogProps) {
  const navigate = useNavigate()
  const dialogRef = useRef<HTMLDivElement>(null)
  const titleId = useId()
  const {
    mutate,
    isPending,
    isError,
    error,
  } = useDeleteTask()

  useDialogFocusTrap({
    dialogRef,
    initialFocusSelector: '[data-dialog-cancel]',
    returnFocusTarget,
    onEscape: onClose,
    escapeDisabled: isPending,
  })

  useEffect(() => {
    if (!isPending) return
    dialogRef.current?.focus()
  }, [isPending])

  const handleConfirm = useCallback(() => {
    if (isPending) return
    mutate(task.id, {
      onSuccess: () => {
        useTasksViewStore.getState().setPage(1)
        navigate('/tasks')
      },
    })
  }, [isPending, mutate, navigate, task.id])

  const handleBackdropClick = (event: MouseEvent<HTMLDivElement>) => {
    if (event.target !== event.currentTarget || isPending) return
    onClose()
  }

  const handleBackdropMouseDown = (event: MouseEvent<HTMLDivElement>) => {
    if (!isPending) return
    event.preventDefault()
    dialogRef.current?.focus()
  }

  return (
    <div
      className={styles.backdrop}
      onClick={handleBackdropClick}
      onMouseDown={handleBackdropMouseDown}
    >
      <div
        ref={dialogRef}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-busy={isPending}
        tabIndex={-1}
        className={styles.root}
      >
        <AppTitle level={2} id={titleId} className={styles.title}>
          {'Удалить задачу?'}
        </AppTitle>
        <AppText className={styles.description}>
          {`Удалить задачу «${task.name}»? Она будет скрыта из списков задач.`}
        </AppText>
        {isPending ? (
          <AppText className={styles.status} role="status">
            {'Удаление…'}
          </AppText>
        ) : null}
        {isError && (
          <AppText className={styles.error} role="alert">
            {describeTaskMutationError(error, 'delete')}
          </AppText>
        )}
        <div className={styles.actions}>
          <AppButton
            data-dialog-cancel="true"
            disabled={isPending}
            onClick={onClose}
          >
            {'Отмена'}
          </AppButton>
          <AppButton primary disabled={isPending} onClick={handleConfirm}>
            {'Удалить'}
          </AppButton>
        </div>
      </div>
    </div>
  )
}

export default DeleteTaskDialog
