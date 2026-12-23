import { memo } from 'react'
import type { ProjectDTO } from '../../../shared/generated/dto.ts'
import { AppPaginator } from '../../../shared/AppPaginator/ui/AppPaginator'
import { AppText } from '../../../shared/AppText/ui/AppText'
import { ProjectCard } from '../../../entities/ProjectComponents/ui/ProjectCard'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'
import { useProjects } from '../hooks/useProjects'
import styles from './ProjectsList.module.css'

const PAGE_SIZE = 6

const ProjectListItem = memo(function ProjectListItem({ item }: { item: ProjectDTO }) {
  return <ProjectCard item={item} />
})

export function ProjectsList() {
  const { query, page, setPage } = useProjectsViewStore()
  const { data, isPending, isError, error } = useProjects(page, PAGE_SIZE, query)

  if (isPending && !data) return <div className={styles.loading}>Загрузка…</div>
  if (isError) return <div className={styles.error}>Ошибка: {error instanceof Error ? error.message : 'неизвестная'}</div>
  if (!data) return null

  return (
    <div className={styles.root}>
      <div className={styles.grid}>
        {data.items.length === 0 ? (
          <AppText className={styles.empty}>
            {query ? 'Проекты по вашему запросу не найдены' : 'Нет проектов'}
          </AppText>
        ) : (
          data.items.map(item => <ProjectListItem key={item.id} item={item} />)
        )}
      </div>
      <AppPaginator
        page={page}
        totalPages={data.total_pages}
        onPageChange={setPage}
        className={styles.paginator}
      />
    </div>
  )
}

export default ProjectsList
