import { useCallback, useState } from 'react'
import type { MouseEvent } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import type { ProjectDTO } from '../../../shared/generated/dto.ts'
import DeleteProjectDialog from './DeleteProjectDialog.tsx'
import styles from './ProjectDeleteAction.module.css'

export interface ProjectDeleteActionProps {
  project: Pick<ProjectDTO, 'id' | 'name'>
}

export function ProjectDeleteAction({ project }: ProjectDeleteActionProps) {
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
        <DeleteProjectDialog
          project={project}
          onClose={handleClose}
          returnFocusTarget={returnFocusTarget}
        />
      )}
    </>
  )
}

export default ProjectDeleteAction
