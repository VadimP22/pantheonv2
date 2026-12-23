import { memo, useCallback, useState } from 'react'
import type { MouseEvent } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import AttachProjectDialog from './AttachProjectDialog.tsx'
import DetachProjectDialog from './DetachProjectDialog.tsx'

export interface TaskProjectLinkActionProps {
  task: TaskDTO
}

type DialogMode = 'attach' | 'detach' | null

export const TaskProjectLinkAction = memo(function TaskProjectLinkAction({
  task,
}: TaskProjectLinkActionProps) {
  const [dialog, setDialog] = useState<DialogMode>(null)
  const [returnFocusTarget, setReturnFocusTarget] = useState<HTMLElement | null>(null)
  const projectId = task.project_id
  const isAttach = projectId == null

  const handleOpen = useCallback(
    (event: MouseEvent<HTMLButtonElement>) => {
      setReturnFocusTarget(event.currentTarget)
      setDialog(projectId == null ? 'attach' : 'detach')
    },
    [projectId],
  )

  const handleClose = useCallback(() => {
    setDialog(null)
  }, [])

  return (
    <>
      <AppButton onClick={handleOpen}>
        {isAttach ? 'Привязать к проекту' : 'Отвязать от проекта'}
      </AppButton>
      {dialog === 'attach' && (
        <AttachProjectDialog
          task={task}
          onClose={handleClose}
          returnFocusTarget={returnFocusTarget}
        />
      )}
      {dialog === 'detach' && projectId != null && (
        <DetachProjectDialog
          task={task}
          projectId={projectId}
          onClose={handleClose}
          returnFocusTarget={returnFocusTarget}
        />
      )}
    </>
  )
})

export default TaskProjectLinkAction
