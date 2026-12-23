import { useCallback, useMemo } from 'react'
import { useNavigate } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import TabSelector from '../../../shared/TabSelector/ui/TabSelector.tsx'
import TasksList from '../../../widgets/TasksList/ui/TasksList.tsx'
import { useTasksViewStore } from '../../../features/Task/store/tasksViewStore.ts'
import { TASKS_PAGE_SIZE, useTasks } from '../../../widgets/TasksList/hooks/useTasks.ts'
import styles from './TasksPage.module.css'

export function TasksPage() {
  const navigate = useNavigate()
  const tab = useTasksViewStore((state) => state.tab)
  const page = useTasksViewStore((state) => state.page)
  const setTab = useTasksViewStore((state) => state.setTab)
  const { data } = useTasks({ page, pageSize: TASKS_PAGE_SIZE, mine: tab === 'mine' })
  const tabs = useMemo(
    () => [
      { value: 'all', label: 'Все задачи', count: data?.total_all },
      { value: 'mine', label: 'Мои задачи', count: data?.total_mine },
    ],
    [data?.total_all, data?.total_mine],
  )
  const handleTabChange = useCallback(
    (value: string) => {
      if (value === 'all' || value === 'mine') {
        setTab(value)
      }
    },
    [setTab],
  )

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Задачи"
        title="Задачи"
        description="Список задач: чекбоксы и задачи с прогрессом."
        actions={
          <AppButton primary onClick={() => navigate('/tasks/create')}>
            {'Создать задачу'}
          </AppButton>
        }
      />
      <div className={styles.body}>
        <TabSelector tabs={tabs} value={tab} onChange={handleTabChange} />
        <TasksList />
      </div>
    </section>
  )
}

export default TasksPage
