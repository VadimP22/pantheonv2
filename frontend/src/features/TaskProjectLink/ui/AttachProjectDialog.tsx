import { useState } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import ProjectPicker from '../../ProjectPicker/ui/ProjectPicker.tsx'
import { useReplaceProjectTasks } from '../hooks/useReplaceProjectTasks.ts'
import { useTaskProjectLinkTasks } from '../hooks/useTaskProjectLinkTasks.ts'
import { describeTaskProjectLinkError } from '../lib/taskProjectLinkErrors.ts'
import TaskProjectLinkDialog from './TaskProjectLinkDialog.tsx'
import TaskProjectLinkTasksStatus from './TaskProjectLinkTasksStatus.tsx'
import styles from './TaskProjectLink.module.css'

export interface AttachProjectDialogProps {
  task: TaskDTO
  onClose: () => void
  returnFocusTarget: HTMLElement | null
}

export function AttachProjectDialog({
  task,
  onClose,
  returnFocusTarget,
}: AttachProjectDialogProps) {
  const [selectedProjectId, setSelectedProjectId] = useState<string | null>(null)
  const {
    allTasks,
    isTasksPending,
    isTasksFetching,
    isTasksError,
    tasksReady,
    refetch,
  } = useTaskProjectLinkTasks(task.id)
  const {
    mutate,
    isPending: isMutating,
    isError: isMutationError,
    error: mutationError,
  } = useReplaceProjectTasks()

  const parsedProjectId =
    selectedProjectId == null ? Number.NaN : Number(selectedProjectId)
  const hasValidProject = Number.isFinite(parsedProjectId) && parsedProjectId > 0
  const canConfirm = hasValidProject && tasksReady && !isMutating

  const handleConfirm = () => {
    if (!canConfirm || allTasks == null) return
    const taskIds = Array.from(
      new Set([
        ...allTasks
          .filter((item) => item.project_id === parsedProjectId)
          .map((item) => item.id),
        task.id,
      ]),
    ).sort((a, b) => a - b)
    mutate(
      { projectId: parsedProjectId, taskIds },
      { onSuccess: () => onClose() },
    )
  }

  return (
    <TaskProjectLinkDialog
      title="Привязать к проекту"
      description={`Выберите проект для задачи «${task.name}».`}
      onClose={onClose}
      closeDisabled={isMutating}
      busy={isMutating}
      busyLabel="Привязка…"
      returnFocusTarget={returnFocusTarget}
      initialFocusSelector="input"
      footer={
        <>
          <AppButton
            data-dialog-cancel="true"
            disabled={isMutating}
            onClick={onClose}
          >
            {'Отмена'}
          </AppButton>
          <AppButton primary disabled={!canConfirm} onClick={handleConfirm}>
            {'Привязать'}
          </AppButton>
        </>
      }
    >
      <div className={styles.field}>
        <AppText className={styles.label}>{'Проект'}</AppText>
        <ProjectPicker
          value={selectedProjectId}
          onChange={setSelectedProjectId}
          optional={false}
          placeholder="Выберите проект…"
          ariaLabel="Проект"
          disabled={isMutating}
        />
      </div>
      <TaskProjectLinkTasksStatus
        isPending={isTasksPending}
        isFetching={isTasksFetching}
        isError={isTasksError}
        onRetry={() => {
          void refetch()
        }}
      />
      {isMutationError && (
        <AppText className={styles.error} role="alert">
          {describeTaskProjectLinkError(mutationError)}
        </AppText>
      )}
    </TaskProjectLinkDialog>
  )
}

export default AttachProjectDialog
