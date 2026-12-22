import { useState } from 'react'
import type { MouseEvent } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import AttachProjectDialog from './AttachProjectDialog.tsx'
import DetachProjectDialog from './DetachProjectDialog.tsx'

export interface TaskProjectLinkActionProps {
  task: TaskDTO
}

type DialogMode = 'attach' | 'detach' | null

export function TaskProjectLinkAction({ task }: TaskProjectLinkActionProps) {
  const [dialog, setDialog] = useState<DialogMode>(null)
  const [returnFocusTarget, setReturnFocusTarget] = useState<HTMLElement | null>(null)
  const isAttach = task.project_id == null

  const handleOpen = (event: MouseEvent<HTMLButtonElement>) => {
    setReturnFocusTarget(event.currentTarget)
    setDialog(task.project_id == null ? 'attach' : 'detach')
  }

  const handleClose = () => {
    setDialog(null)
  }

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
      {dialog === 'detach' && task.project_id != null && (
        <DetachProjectDialog
          task={task}
          projectId={task.project_id}
          onClose={handleClose}
          returnFocusTarget={returnFocusTarget}
        />
      )}
    </>
  )
}

export default TaskProjectLinkAction
