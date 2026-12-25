import { memo, useCallback, useEffect } from 'react'
import type { ProjectDTO } from '../../../shared/generated/dto.ts'
import { AppPaginator } from '../../../shared/AppPaginator/ui/AppPaginator'
import { AppButton } from '../../../shared/AppButton/ui/AppButton'
import { AppText } from '../../../shared/AppText/ui/AppText'
import { ProjectCard } from '../../../entities/ProjectComponents/ui/ProjectCard'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'
import { describeProjectsListError } from '../../../features/Project/lib/projectErrors.ts'
import { useProjects } from '../hooks/useProjects'
import styles from './ProjectsList.module.css'

const PAGE_SIZE = 6

const ProjectListItem = memo(function ProjectListItem({ item }: { item: ProjectDTO }) {
  return <ProjectCard item={item} />
})

export interface ProjectsListProps {
  query?: string
  page?: number
  onPageChange?: (page: number, options?: { replace?: boolean }) => void
}

export function ProjectsList({ query: queryProp, page: pageProp, onPageChange }: ProjectsListProps) {
  const { query: storeQuery, page: storePage, setPage } = useProjectsViewStore()
  const query = queryProp ?? storeQuery
  const page = pageProp ?? storePage
  const { data, isPending, isError, error, refetch, isFetching, isPlaceholderData } =
    useProjects(page, PAGE_SIZE, query)

  const handlePageChange = useCallback(
    (nextPage: number, options?: { replace?: boolean }) => {
      if (onPageChange != null) onPageChange(nextPage, options)
      else setPage(nextPage)
    },
    [onPageChange, setPage],
  )

  useEffect(() => {
    if (data == null || isPlaceholderData || data.page !== page) return
    const lastPage = Math.max(1, data.total_pages)
    if (page > lastPage) handlePageChange(lastPage, { replace: true })
  }, [data, handlePageChange, isPlaceholderData, page])

  if (isPending && !data) return <div className={styles.loading}>Загрузка…</div>
  if (isError) {
    return (
      <div className={styles.errorState} role="alert">
        <AppText>{describeProjectsListError(error)}</AppText>
        <AppButton
          type="button"
          disabled={isFetching}
          onClick={() => {
            void refetch()
          }}
        >
          Повторить
        </AppButton>
      </div>
    )
  }
  if (!data) return null

  return (
    <div className={styles.root}>
      <div className={styles.grid}>
        {data.items.length === 0 ? (
          <AppText className={styles.empty}>
            {query.trim() !== '' ? 'Проекты по вашему запросу не найдены' : 'Нет проектов'}
          </AppText>
        ) : (
          data.items.map((item) => <ProjectListItem key={item.id} item={item} />)
        )}
      </div>
      {data.total_pages > 1 && (
        <AppPaginator
          page={page}
          totalPages={data.total_pages}
          onPageChange={(nextPage) => handlePageChange(nextPage)}
          className={styles.paginator}
        />
      )}
    </div>
  )
}

export default ProjectsList
