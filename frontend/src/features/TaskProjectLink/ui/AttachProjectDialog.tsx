import { useCallback, useState } from 'react'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import { ApiError } from '../../../shared/api/http.ts'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import ProjectPicker from '../../ProjectPicker/ui/ProjectPicker.tsx'
import { useReplaceProjectTasks } from '../hooks/useReplaceProjectTasks.ts'
import { useTaskLinkProject } from '../hooks/useTaskLinkProject.ts'
import { useTaskProjectLinkTasks } from '../hooks/useTaskProjectLinkTasks.ts'
import { describeTaskProjectLinkError } from '../lib/taskProjectLinkErrors.ts'
import TaskProjectLinkDialog from './TaskProjectLinkDialog.tsx'
import TaskProjectLinkProjectStatus from './TaskProjectLinkProjectStatus.tsx'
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
  const [isRecovering, setIsRecovering] = useState(false)
  const {
    mutate,
    isPending: isMutating,
    isError: isMutationError,
    error: mutationError,
  } = useReplaceProjectTasks()

  const parsedProjectId =
    selectedProjectId == null ? Number.NaN : Number(selectedProjectId)
  const hasValidProject = Number.isFinite(parsedProjectId) && parsedProjectId > 0
  const targetProjectId = hasValidProject ? parsedProjectId : 0
  const {
    data: project,
    isPending: isProjectPending,
    isFetching: isProjectFetching,
    isError: isProjectError,
    refetch: refetchProject,
  } = useTaskLinkProject('attach', hasValidProject ? parsedProjectId : undefined)
  const projectVersion =
    project?.version != null && project.version !== '' ? project.version : null
  const projectReady =
    hasValidProject &&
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
  } = useTaskProjectLinkTasks('attach', task.id, targetProjectId, projectReady)
  const busy = isMutating || isRecovering
  const canConfirm = hasValidProject && projectReady && tasksReady && !busy

  const handleConfirm = useCallback(() => {
    if (!canConfirm || allTasks == null || projectVersion == null) return
    const taskIds = Array.from(
      new Set([
        ...allTasks
          .filter((item) => item.project_id === parsedProjectId)
          .map((item) => item.id),
        task.id,
      ]),
    ).sort((a, b) => a - b)
    mutate(
      { projectId: parsedProjectId, taskIds, expectedVersion: projectVersion },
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
    parsedProjectId,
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
      title="Привязать к проекту"
      description={`Выберите проект для задачи «${task.name}».`}
      onClose={onClose}
      closeDisabled={busy}
      busy={busy}
      busyLabel="Привязка…"
      returnFocusTarget={returnFocusTarget}
      initialFocusSelector="input"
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
          disabled={busy}
        />
      </div>
      <TaskProjectLinkTasksStatus
        isPending={isTasksPending}
        isFetching={isTasksFetching}
        isError={isTasksError}
        onRetry={handleRetryTasks}
      />
      {hasValidProject && (
        <TaskProjectLinkProjectStatus
          isPending={isProjectPending}
          isFetching={isProjectFetching}
          isError={isProjectError}
          onRetry={handleRetryProject}
        />
      )}
      {isMutationError && (
        <AppText className={styles.error} role="alert">
          {describeTaskProjectLinkError(mutationError)}
        </AppText>
      )}
    </TaskProjectLinkDialog>
  )
}

export default AttachProjectDialog
