import { useCallback, useState } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import { ApiError } from '../../../shared/api/http.ts'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import { useReplaceProjectTasks } from '../hooks/useReplaceProjectTasks.ts'
import { useTaskLinkProject } from '../hooks/useTaskLinkProject.ts'
import { useTaskProjectLinkTasks } from '../hooks/useTaskProjectLinkTasks.ts'
import { describeTaskProjectLinkError } from '../lib/taskProjectLinkErrors.ts'
import TaskProjectLinkDialog from './TaskProjectLinkDialog.tsx'
import TaskProjectLinkProjectStatus from './TaskProjectLinkProjectStatus.tsx'
import TaskProjectLinkTasksStatus from './TaskProjectLinkTasksStatus.tsx'
import styles from './TaskProjectLink.module.css'

export interface DetachProjectDialogProps {
  task: TaskDTO
  projectId: number
  onClose: () => void
  returnFocusTarget: HTMLElement | null
}

export function DetachProjectDialog({
  task,
  projectId,
  onClose,
  returnFocusTarget,
}: DetachProjectDialogProps) {
  const [isRecovering, setIsRecovering] = useState(false)
  const {
    mutate,
    isPending: isMutating,
    isError: isMutationError,
    error: mutationError,
  } = useReplaceProjectTasks()
  const {
    data: project,
    isPending: isProjectPending,
    isFetching: isProjectFetching,
    isError: isProjectError,
    refetch: refetchProject,
  } = useTaskLinkProject('detach', projectId)
  const projectVersion =
    project?.version != null && project.version !== '' ? project.version : null
  const projectReady =
    project != null &&
    projectVersion != null &&
    !isProjectPending &&
    !isProjectFetching &&
    !isProjectError
  const {
    allTasks,
    isTasksPending,
    isTasksFetching,
    isTasksError,
    tasksReady,
    refetch: refetchTasks,
  } = useTaskProjectLinkTasks('detach', task.id, projectId, projectReady)
  const busy = isMutating || isRecovering
  const canConfirm = projectReady && tasksReady && !busy

  const handleConfirm = useCallback(() => {
    if (!canConfirm || allTasks == null || projectVersion == null) return
    const taskIds = Array.from(
      new Set(
        allTasks
          .filter((item) => item.project_id === projectId && item.id !== task.id)
          .map((item) => item.id),
      ),
    ).sort((a, b) => a - b)
    mutate(
      { projectId, taskIds, expectedVersion: projectVersion },
      {
        onSuccess: () => onClose(),
        onError: async (error) => {
          if (!(error instanceof ApiError) || error.status !== 409) return
          setIsRecovering(true)
          try {
            const projectResult = await refetchProject()
            if (projectResult.isError || projectResult.data == null) return
            const tasksResult = await refetchTasks()
            if (tasksResult.isError) return
          } finally {
            setIsRecovering(false)
          }
        },
      },
    )
  }, [
    allTasks,
    canConfirm,
    mutate,
    onClose,
    projectId,
    projectVersion,
    refetchProject,
    refetchTasks,
    task.id,
  ])

  const handleRetryTasks = useCallback(() => {
    void refetchTasks()
  }, [refetchTasks])

  const handleRetryProject = useCallback(() => {
    void refetchProject()
  }, [refetchProject])

  return (
    <TaskProjectLinkDialog
      title="Отвязать от проекта"
      description={`Отвязать задачу «${task.name}» от проекта? Задача останется в списке задач.`}
      onClose={onClose}
      closeDisabled={busy}
      busy={busy}
      busyLabel="Отвязка…"
      returnFocusTarget={returnFocusTarget}
      initialFocusSelector="[data-dialog-cancel]"
      footer={
        <>
          <AppButton
            data-dialog-cancel="true"
            disabled={busy}
            onClick={onClose}
          >
            {'Отмена'}
          </AppButton>
          <AppButton primary disabled={!canConfirm} onClick={handleConfirm}>
            {'Подтвердить'}
          </AppButton>
        </>
      }
    >
      <TaskProjectLinkTasksStatus
        isPending={isTasksPending}
        isFetching={isTasksFetching}
        isError={isTasksError}
        onRetry={handleRetryTasks}
      />
      <TaskProjectLinkProjectStatus
        isPending={isProjectPending}
        isFetching={isProjectFetching}
        isError={isProjectError}
        onRetry={handleRetryProject}
      />
      {isMutationError && (
        <AppText className={styles.error} role="alert">
          {describeTaskProjectLinkError(mutationError)}
        </AppText>
      )}
    </TaskProjectLinkDialog>
  )
}

export default DetachProjectDialog
