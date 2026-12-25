import { useCallback, useState } from 'react'
import type { MouseEvent } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import DeleteTaskDialog from './DeleteTaskDialog.tsx'
import styles from './TaskDeleteAction.module.css'

export interface TaskDeleteActionProps {
  task: Pick<TaskDTO, 'id' | 'name'>
}

export function TaskDeleteAction({ task }: TaskDeleteActionProps) {
  const [open, setOpen] = useState(false)
  const [returnFocusTarget, setReturnFocusTarget] = useState<HTMLElement | null>(null)

  const handleOpen = useCallback((event: MouseEvent<HTMLButtonElement>) => {
    setReturnFocusTarget(event.currentTarget)
    setOpen(true)
  }, [])

  const handleClose = useCallback(() => {
    setOpen(false)
  }, [])

  return (
    <>
      <AppButton className={styles.trigger} onClick={handleOpen}>
        {'Удалить'}
      </AppButton>
      {open && (
        <DeleteTaskDialog
          task={task}
          onClose={handleClose}
          returnFocusTarget={returnFocusTarget}
        />
      )}
    </>
  )
}

export default TaskDeleteAction
