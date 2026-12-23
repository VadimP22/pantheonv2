import { Fragment, memo } from 'react'
import type { TaskDTO } from '../../../shared/generated/dto.ts'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import TaskRow from '../../../entities/TaskComponents/ui/TaskRow.tsx'
import { describeTasksLoadError } from '../../../features/Project/lib/projectErrors.ts'
import { useProjectTasks } from '../hooks/useProjectTasks.ts'
import styles from './ProjectTasksList.module.css'

export interface ProjectTasksListProps {
  projectId: number
}

const TaskRowItem = memo(function TaskRowItem({ task }: { task: TaskDTO }) {
  return (
    <TaskRow
      taskId={task.id}
      name={task.name}
      iconItemName={task.icon_item_name}
      isCheckbox={task.is_checkbox}
      done={task.done}
      itemCount={task.item_count}
      targetItemCount={task.target_item_count}
      stockpileId={task.stockpile_id ?? undefined}
      stockpileName={task.stockpile_name}
    />
  )
})

export function ProjectTasksList({ projectId }: ProjectTasksListProps) {
  const { data, isPending, isError } = useProjectTasks(projectId)
  const tasks = data?.items ?? []

  if (isPending && !data) {
    return <AppText>{'Загрузка задач…'}</AppText>
  }

  if (isError) {
    return <AppText>{describeTasksLoadError()}</AppText>
  }

  return (
    <AppCard className={styles.root}>
      <AppTitle level={2} className={styles.heading}>
        {'Задачи проекта'}
      </AppTitle>
      <div className={styles.headers}>
        <AppText className={styles.column}>{'Задача'}</AppText>
        <AppText className={styles.column}>{'Собрано / нужно'}</AppText>
      </div>
      <AppHorizontalLine />
      {tasks.length === 0 ? (
        <AppText className={styles.empty}>{'У проекта пока нет задач'}</AppText>
      ) : (
        tasks.map((task, index) => (
          <Fragment key={task.id}>
            {index > 0 && <AppHorizontalLine />}
            <TaskRowItem task={task} />
          </Fragment>
        ))
      )}
    </AppCard>
  )
}

export default ProjectTasksList
