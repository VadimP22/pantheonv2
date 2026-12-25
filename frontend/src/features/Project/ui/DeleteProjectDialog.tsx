import { useCallback, useEffect, useId, useRef } from 'react'
import type { MouseEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import { useDialogFocusTrap } from '../../../shared/lib/useDialogFocusTrap.ts'
import type { ProjectDTO } from '../../../shared/generated/dto.ts'
import { useDeleteProject } from '../hooks/useDeleteProject.ts'
import { describeProjectDeleteError } from '../lib/projectErrors.ts'
import { useProjectsViewStore } from '../store/projectsViewStore.ts'
import styles from './ProjectDeleteAction.module.css'

export interface DeleteProjectDialogProps {
  project: Pick<ProjectDTO, 'id' | 'name'>
  onClose: () => void
  returnFocusTarget: HTMLElement | null
}

export function DeleteProjectDialog({
  project,
  onClose,
  returnFocusTarget,
}: DeleteProjectDialogProps) {
  const navigate = useNavigate()
  const dialogRef = useRef<HTMLDivElement>(null)
  const titleId = useId()
  const { mutate, isPending, isError, error } = useDeleteProject()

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
    mutate(project.id, {
      onSuccess: () => {
        onClose()
        useProjectsViewStore.getState().setPage(1)
        navigate('/projects')
      },
    })
  }, [isPending, mutate, navigate, onClose, project.id])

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
          {'Удалить проект?'}
        </AppTitle>
        <AppText className={styles.description}>
          {`Удалить проект «${project.name}»? Проект будет скрыт из списков.`}
        </AppText>
        {isPending && (
          <AppText className={styles.status} role="status">
            {'Удаление…'}
          </AppText>
        )}
        {isError && (
          <AppText className={styles.error} role="alert">
            {describeProjectDeleteError(error)}
          </AppText>
        )}
        <div className={styles.actions}>
          <AppButton data-dialog-cancel="true" disabled={isPending} onClick={onClose}>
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

export default DeleteProjectDialog
