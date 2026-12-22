import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import { useReplaceProjectTasks } from '../hooks/useReplaceProjectTasks.ts'
import { useTaskProjectLinkTasks } from '../hooks/useTaskProjectLinkTasks.ts'
import { describeTaskProjectLinkError } from '../lib/taskProjectLinkErrors.ts'
import TaskProjectLinkDialog from './TaskProjectLinkDialog.tsx'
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

  const canConfirm = tasksReady && !isMutating

  const handleConfirm = () => {
    if (!canConfirm || allTasks == null) return
    const taskIds = Array.from(
      new Set(
        allTasks
          .filter((item) => item.project_id === projectId && item.id !== task.id)
          .map((item) => item.id),
      ),
    ).sort((a, b) => a - b)
    mutate({ projectId, taskIds }, { onSuccess: () => onClose() })
  }

  return (
    <TaskProjectLinkDialog
      title="Отвязать от проекта"
      description={`Отвязать задачу «${task.name}» от проекта? Задача останется в списке задач.`}
      onClose={onClose}
      closeDisabled={isMutating}
      busy={isMutating}
      busyLabel="Отвязка…"
      returnFocusTarget={returnFocusTarget}
      initialFocusSelector="[data-dialog-cancel]"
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
            {'Подтвердить'}
          </AppButton>
        </>
      }
    >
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

export default DetachProjectDialog
