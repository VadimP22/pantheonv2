import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { PageHeader } from '../../../shared/PageHeader/ui/PageHeader'
import { AppButton } from '../../../shared/AppButton/ui/AppButton'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import { useDebounce } from '../../../shared/lib/useDebounce.ts'
import { useProjectsViewStore } from '../../../features/Project/store/projectsViewStore.ts'
import { ProjectsList } from '../../../widgets/ProjectsList/ui/ProjectsList'
import styles from './ProjectsPage.module.css'

interface ProjectsSearchProps {
  setQuery: (value: string) => void
}

function ProjectsSearch({ setQuery }: ProjectsSearchProps) {
  const [searchInput, setSearchInput] = useState('')
  const debouncedQuery = useDebounce(searchInput, 200)
  const query = debouncedQuery.trim()

  useEffect(() => {
    setQuery(query)
  }, [query, setQuery])

  return (
    <AppTextInput
      className={styles.search}
      placeholder="⌕  Поиск проекта по названию..."
      aria-label="Поиск проектов по названию"
      value={searchInput}
      onChange={event => setSearchInput(event.target.value)}
    />
  )
}

export function ProjectsPage() {
  const navigate = useNavigate()
  const setQuery = useProjectsViewStore((state) => state.setQuery)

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
      <ProjectsSearch setQuery={setQuery} />
      <ProjectsList />
    </section>
  )
}

export default ProjectsPage
