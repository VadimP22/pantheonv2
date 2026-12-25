import { memo, useCallback } from 'react'
import { useNavigate } from 'react-router-dom'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import TaskCard from '../../../entities/TaskComponents/ui/TaskCard.tsx'
import AppPaginator from '../../../shared/AppPaginator/ui/AppPaginator.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import { useTasksViewStore } from '../../../features/Task/store/tasksViewStore.ts'
import { useUpdateTask } from '../../../features/Task/hooks/useUpdateTask.ts'
import { TASKS_PAGE_SIZE, useTasks } from '../hooks/useTasks.ts'
import styles from './TasksList.module.css'

export interface TasksListProps {
  className?: string
}

interface TaskCardItemProps {
  task: TaskDTO
  onDeposit: (taskId: number) => void
  onComplete: (task: TaskDTO) => void
}

const TaskCardItem = memo(function TaskCardItem({
  task,
  onDeposit,
  onComplete,
}: TaskCardItemProps) {
  const handleDeposit = useCallback(() => onDeposit(task.id), [onDeposit, task.id])
  const handleComplete = useCallback(() => onComplete(task), [onComplete, task])
  const hasStockpile = !task.is_checkbox && task.stockpile_id != null
  const canToggleDone =
    task.is_checkbox ||
    (task.stockpile_id != null &&
      (task.done || task.item_count >= task.target_item_count))

  return (
    <TaskCard
      name={task.name}
      description={task.description ?? ''}
      iconItemName={task.icon_item_name}
      isCheckbox={task.is_checkbox}
      itemCount={task.item_count}
      targetItemCount={task.target_item_count}
      done={task.done}
      stockpileId={task.stockpile_id ?? undefined}
      stockpileName={task.stockpile_name}
      taskId={task.id}
      onDepositClick={hasStockpile ? handleDeposit : undefined}
      onCompleteClick={canToggleDone ? handleComplete : undefined}
    />
  )
})

export function TasksList({ className }: TasksListProps) {
  const { tab, page, setPage } = useTasksViewStore()
  const navigate = useNavigate()
  const { mutate: updateTask } = useUpdateTask()
  const handleDeposit = useCallback(
    (taskId: number) => navigate('/tasks/' + taskId + '/deposit'),
    [navigate],
  )
  const handleComplete = useCallback(
    (task: TaskDTO) => {
      updateTask({
        id: task.id,
        input: { done: !task.done },
        previousProjectId: task.project_id ?? null,
      })
    },
    [updateTask],
  )
  const { data, isPending, isError, error } = useTasks({
    page,
    pageSize: TASKS_PAGE_SIZE,
    mine: tab === 'mine',
  })
  const rootClassName = className ? `${styles.root} ${className}` : styles.root

  if (isPending && !data) {
    return <AppText className={rootClassName}>{'Загрузка задач…'}</AppText>
  }

  if (isError) {
    return (
      <AppText className={rootClassName}>
        {`Не удалось загрузить задачи: ${error instanceof Error ? error.message : String(error)}`}
      </AppText>
    )
  }

  const totalPages = data?.total_pages ?? 0

  return (
    <section className={rootClassName}>
      <div className={styles.grid}>
        {(data?.items ?? []).map((task) => (
          <TaskCardItem
            key={task.id}
            task={task}
            onDeposit={handleDeposit}
            onComplete={handleComplete}
          />
        ))}
      </div>
      {totalPages > 1 && (
        <AppPaginator page={page} totalPages={totalPages} onPageChange={setPage} />
      )}
    </section>
  )
}

export default TasksList
