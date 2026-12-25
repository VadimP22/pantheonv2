import { useEffect, useId, useRef } from 'react'
import type { MouseEvent } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import { useDialogFocusTrap } from '../../../shared/lib/useDialogFocusTrap.ts'
import styles from './DeleteAnnouncement.module.css'

export interface DeleteAnnouncementDialogProps {
  open: boolean
  title: string
  busy: boolean
  errorMessage: string | null
  onClose: () => void
  onConfirm: () => void
  returnFocusTarget: HTMLElement | null
}

export function DeleteAnnouncementDialog({
  open,
  title,
  busy,
  errorMessage,
  onClose,
  onConfirm,
  returnFocusTarget,
}: DeleteAnnouncementDialogProps) {
  const dialogRef = useRef<HTMLDivElement>(null)
  const titleId = useId()

  useDialogFocusTrap({
    dialogRef,
    initialFocusSelector: '[data-dialog-cancel]',
    returnFocusTarget,
    onEscape: onClose,
    escapeDisabled: busy,
  })

  useEffect(() => {
    if (!busy) return
    dialogRef.current?.focus()
  }, [busy])

  if (!open) return null

  const handleBackdropClick = (event: MouseEvent<HTMLDivElement>) => {
    if (event.target !== event.currentTarget || busy) return
    onClose()
  }

  const handleBackdropMouseDown = (event: MouseEvent<HTMLDivElement>) => {
    if (!busy) return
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
        aria-busy={busy}
        tabIndex={-1}
        className={styles.dialog}
      >
        <AppTitle level={2} id={titleId} className={styles.title}>
          {'Удалить объявление?'}
        </AppTitle>
        <AppText className={styles.description}>
          {`Удалить объявление «${title}»? Это действие нельзя отменить.`}
        </AppText>
        <div className={styles.body}>
          {busy && (
            <AppText className={styles.status} role="status">
              {'Удаление…'}
            </AppText>
          )}
          {errorMessage != null && (
            <AppText className={styles.error} role="alert">
              {`Ошибка: ${errorMessage}`}
            </AppText>
          )}
        </div>
        <div className={styles.actions}>
          <AppButton data-dialog-cancel="true" disabled={busy} onClick={onClose}>
            {'Отмена'}
          </AppButton>
          <AppButton primary disabled={busy} onClick={onConfirm}>
            {'Удалить'}
          </AppButton>
        </div>
      </div>
    </div>
  )
}

export default DeleteAnnouncementDialog
