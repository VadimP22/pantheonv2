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
  const { tab, page, setTab } = useTasksViewStore()
  const { data } = useTasks({ page, pageSize: TASKS_PAGE_SIZE, mine: tab === 'mine' })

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
        <TabSelector
          tabs={[
            { value: 'all', label: 'Все задачи', count: data?.total_all },
            { value: 'mine', label: 'Мои задачи', count: data?.total_mine },
          ]}
          value={tab}
          onChange={(value) => {
            if (value === 'all' || value === 'mine') {
              setTab(value)
            }
          }}
        />
        <TasksList />
      </div>
    </section>
  )
}

export default TasksPage
