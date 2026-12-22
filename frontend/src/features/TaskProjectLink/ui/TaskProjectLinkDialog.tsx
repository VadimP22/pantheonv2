import { useEffect, useId, useRef } from 'react'
import type { MouseEvent, ReactNode } from 'react'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import { useDialogFocusTrap } from '../../../shared/lib/useDialogFocusTrap.ts'
import styles from './TaskProjectLink.module.css'

export interface TaskProjectLinkDialogProps {
  title: string
  description: string
  onClose: () => void
  closeDisabled: boolean
  busy: boolean
  busyLabel: string
  returnFocusTarget: HTMLElement | null
  initialFocusSelector: string
  children: ReactNode
  footer: ReactNode
}

export function TaskProjectLinkDialog({
  title,
  description,
  onClose,
  closeDisabled,
  busy,
  busyLabel,
  returnFocusTarget,
  initialFocusSelector,
  children,
  footer,
}: TaskProjectLinkDialogProps) {
  const dialogRef = useRef<HTMLDivElement>(null)
  const titleId = useId()

  useDialogFocusTrap({
    dialogRef,
    initialFocusSelector,
    returnFocusTarget,
    onEscape: onClose,
    escapeDisabled: closeDisabled,
  })

  useEffect(() => {
    if (!busy) return
    dialogRef.current?.focus()
  }, [busy])

  const handleBackdropClick = (event: MouseEvent<HTMLDivElement>) => {
    if (event.target !== event.currentTarget || closeDisabled) return
    onClose()
  }

  const handleBackdropMouseDown = (event: MouseEvent<HTMLDivElement>) => {
    if (!closeDisabled) return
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
        className={styles.root}
      >
        <AppTitle level={2} id={titleId} className={styles.title}>
          {title}
        </AppTitle>
        <AppText className={styles.description}>{description}</AppText>
        <div className={styles.body}>
          {busy ? (
            <AppText className={styles.status} role="status">
              {busyLabel}
            </AppText>
          ) : null}
          {children}
        </div>
        <div className={styles.actions}>{footer}</div>
      </div>
    </div>
  )
}

export default TaskProjectLinkDialog
