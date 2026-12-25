import { memo, useCallback, useMemo } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import TabSelector from '../../../shared/TabSelector/ui/TabSelector.tsx'
import ProjectProgressCard from '../../../entities/ProjectComponents/ui/ProjectProgressCard.tsx'
import ProjectTasksList from '../../../widgets/ProjectTasksList/ui/ProjectTasksList.tsx'
import ProjectInfoSidebar from '../../../widgets/ProjectInfoSidebar/ui/ProjectInfoSidebar.tsx'
import { useProject } from '../../../features/Project/hooks/useProject.ts'
import { parseProjectId } from '../../../features/Project/lib/projectId.ts'
import { describeProjectLoadError } from '../../../features/Project/lib/projectErrors.ts'
import ProjectDeleteAction from '../../../features/Project/ui/ProjectDeleteAction.tsx'
import styles from './ProjectOverviewPage.module.css'

const MemoProjectTasksList = memo(ProjectTasksList)

export function ProjectOverviewPage() {
  const navigate = useNavigate()
  const params = useParams()
  const projectId = parseProjectId(params.id)
  const id = projectId ?? 0
  const isValidId = projectId != null
  const { data, isError, error } = useProject(projectId)
  const tabs = useMemo(
    () => [{ value: 'tasks', label: 'Задачи', count: data?.task_count }],
    [data?.task_count],
  )
  const handleTabChange = useCallback(() => {}, [])

  const title = data?.name ?? 'Обзор проекта'
  const breadcrumbs = data?.name ? `Главная / Проекты / ${data.name}` : 'Главная / Проекты'
  const description = !isValidId
    ? 'Некорректный идентификатор проекта.'
    : isError
      ? describeProjectLoadError(error)
      : data
        ? data.description
        : 'Загрузка данных проекта…'
  const isEditDisabled = !isValidId || isError || data == null

  return (
    <section className={styles.root}>
      <PageHeader
        breadcrumbs={breadcrumbs}
        title={title}
        description={description}
        actions={
          <>
            <AppButton
              primary
              disabled={isEditDisabled}
              onClick={() => {
                if (projectId == null) return
                navigate(`/projects/${projectId}/edit`)
              }}
            >
              {'Редактировать'}
            </AppButton>
            {data && <ProjectDeleteAction project={data} />}
          </>
        }
      />
      {data && (
        <div className={styles.layout}>
          <div className={styles.main}>
            <ProjectProgressCard iconId={data.icon_id} progressPercent={data.progress_percent} />
            <TabSelector tabs={tabs} value="tasks" onChange={handleTabChange} />
            <MemoProjectTasksList projectId={id} />
          </div>
          <aside className={styles.aside} aria-label="Сведения о проекте">
            <ProjectInfoSidebar project={data} />
          </aside>
        </div>
      )}
    </section>
  )
}

export default ProjectOverviewPage
