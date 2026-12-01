import { Fragment } from 'react'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import TaskRow from '../../../entities/TaskComponents/ui/TaskRow.tsx'
import { useProjectTasks } from '../hooks/useProjectTasks.ts'
import styles from './ProjectTasksList.module.css'

export interface ProjectTasksListProps {
  /** Идентификатор проекта: по нему фильтруются задачи (клиентски, по task.project_id). */
  projectId: number
}

/**
 * Виджет списка задач проекта: карточка с заголовком, шапкой колонок и строками.
 * Серверного фильтра по проекту нет — задачи фильтруются клиентски по project_id.
 */
export function ProjectTasksList({ projectId }: ProjectTasksListProps) {
  const { data, isPending, isError, error } = useProjectTasks()

  if (isPending && !data) {
    return <AppText>{'Загрузка задач…'}</AppText>
  }

  if (isError) {
    return (
      <AppText>
        {`Не удалось загрузить задачи: ${error instanceof Error ? error.message : String(error)}`}
      </AppText>
    )
  }

  const tasks = (data?.items ?? []).filter((task) => task.project_id === projectId)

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
            <TaskRow
              name={task.name}
              iconItemName={task.icon_item_name}
              isCheckbox={task.is_checkbox}
              done={task.done}
              itemCount={task.item_count}
              targetItemCount={task.target_item_count}
              stockpileId={task.stockpile_id ?? undefined}
            />
          </Fragment>
        ))
      )}
    </AppCard>
  )
}

export default ProjectTasksList
