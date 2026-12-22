import { useState } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import TabSelector from '../../../shared/TabSelector/ui/TabSelector.tsx'
import ProjectProgressCard from '../../../entities/ProjectComponents/ui/ProjectProgressCard.tsx'
import ProjectTasksList from '../../../widgets/ProjectTasksList/ui/ProjectTasksList.tsx'
import { useProject } from '../../../features/Project/hooks/useProject.ts'
import { describeProjectLoadError } from '../../../features/Project/lib/projectErrors.ts'
import styles from './ProjectOverviewPage.module.css'

export function ProjectOverviewPage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const { data, isError, error } = useProject(id)
  const [tab, setTab] = useState('tasks')

  const isValidId = Number.isFinite(id) && id > 0
  const title = data?.name ?? 'Обзор проекта'
  const breadcrumbs = data?.name ? `Главная / Проекты / ${data.name}` : 'Главная / Проекты'
  const description = !isValidId
    ? 'Некорректный идентификатор проекта.'
    : isError
      ? describeProjectLoadError(error)
      : data
        ? data.description
        : 'Загрузка данных проекта…'

  return (
    <section className={styles.root}>
      <PageHeader
        breadcrumbs={breadcrumbs}
        title={title}
        description={description}
        actions={
          <AppButton
            primary
            disabled={!isValidId}
            onClick={() => navigate(`/projects/${id}/edit`)}
          >
            {'Редактировать'}
          </AppButton>
        }
      />
      {data && (
        <div className={styles.body}>
          <ProjectProgressCard iconId={data.icon_id} progressPercent={data.progress_percent} />
          <TabSelector
            tabs={[{ value: 'tasks', label: 'Задачи', count: data.task_count }]}
            value={tab}
            onChange={setTab}
          />
          <ProjectTasksList projectId={id} />
        </div>
      )}
    </section>
  )
}

export default ProjectOverviewPage
