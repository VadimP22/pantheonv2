import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { PageHeader } from '../../../shared/PageHeader/ui/PageHeader'
import { AppButton } from '../../../shared/AppButton/ui/AppButton'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import { useDebounce } from '../../../shared/lib/useDebounce.ts'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'
import { ProjectsList } from '../../../widgets/ProjectsList/ui/ProjectsList'
import styles from './ProjectsPage.module.css'

/** Страница /projects: PageHeader (breadcrumbs/title/description + actions) + поиск + ProjectsList. */
export function ProjectsPage() {
  const navigate = useNavigate()
  const [searchInput, setSearchInput] = useState('')
  const debouncedQuery = useDebounce(searchInput, 200)
  const query = debouncedQuery.trim()
  const { setQuery } = useProjectsViewStore()

  useEffect(() => {
    setQuery(query)
  }, [query, setQuery])

  return (
    <section>
      <PageHeader
        breadcrumbs="Главная / Проекты"
        title="Проекты"
        description="Большие планы. Общий мир."
        actions={
          <AppButton primary onClick={() => navigate('/projects/create')}>
            Создать проект
          </AppButton>
        }
      />
      <AppTextInput
        className={styles.search}
        placeholder="⌕  Поиск проекта по названию..."
        aria-label="Поиск проектов по названию"
        value={searchInput}
        onChange={event => setSearchInput(event.target.value)}
      />
      <ProjectsList />
    </section>
  )
}

export default ProjectsPage
