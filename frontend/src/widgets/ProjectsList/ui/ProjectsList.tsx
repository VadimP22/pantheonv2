import { useState } from 'react'
import { AppPaginator } from '../../../shared/AppPaginator/ui/AppPaginator'
import { AppText } from '../../../shared/AppText/ui/AppText'
import { ProjectCard } from '../../../entities/ProjectComponents/ui/ProjectCard'
import { useProjects } from '../hooks/useProjects'
import styles from './ProjectsList.module.css'

const PAGE_SIZE = 6

/** Список проектов: грид 360×280, пагинатор, состояния loading/error/пустой. */
export function ProjectsList() {
  const [page, setPage] = useState(1)
  const { data, isPending, isError, error } = useProjects(page, PAGE_SIZE)

  if (isPending) return <div className={styles.loading}>Загрузка…</div>
  if (isError) return <div className={styles.error}>Ошибка: {error instanceof Error ? error.message : 'неизвестная'}</div>
  if (!data) return null

  return (
    <div className={styles.root}>
      <div className={styles.grid}>
        {data.items.length === 0 ? (
          <AppText className={styles.empty}>Нет проектов</AppText>
        ) : (
          data.items.map(item => <ProjectCard item={item} key={item.id} />)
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
