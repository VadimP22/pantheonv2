import { useCallback, useEffect, useRef, useState } from 'react'
import type { ChangeEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import { PageHeader } from '../../../shared/PageHeader/ui/PageHeader'
import { AppButton } from '../../../shared/AppButton/ui/AppButton'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import { useDebounce } from '../../../shared/lib/useDebounce.ts'
import { ProjectsList } from '../../../widgets/ProjectsList/ui/ProjectsList'
import { useProjectsUrlSync } from '../hooks/useProjectsUrlSync.ts'
import styles from './ProjectsPage.module.css'

interface ProjectsSearchProps {
  query: string
  onQueryChange: (value: string) => void
}

function ProjectsSearch({ query, onQueryChange }: ProjectsSearchProps) {
  const [searchInput, setSearchInput] = useState(query)
  const debouncedInput = useDebounce(searchInput, 200)
  const lastQueryRef = useRef(query)
  const skipSettledEmitRef = useRef(false)

  useEffect(() => {
    if (lastQueryRef.current === query) return
    lastQueryRef.current = query
    skipSettledEmitRef.current = true
    setSearchInput(query)
  }, [query])

  useEffect(() => {
    const trimmedInput = searchInput.trim()
    const trimmedDebounced = debouncedInput.trim()
    if (trimmedDebounced !== trimmedInput) return
    if (skipSettledEmitRef.current) {
      if (trimmedInput === lastQueryRef.current) {
        skipSettledEmitRef.current = false
      }
      return
    }
    if (trimmedDebounced === lastQueryRef.current) return
    lastQueryRef.current = trimmedDebounced
    onQueryChange(trimmedDebounced)
  }, [debouncedInput, onQueryChange, searchInput])

  const handleChange = useCallback((event: ChangeEvent<HTMLInputElement>) => {
    skipSettledEmitRef.current = false
    setSearchInput(event.target.value)
  }, [])

  return (
    <AppTextInput
      className={styles.search}
      placeholder="⌕  Поиск проекта по названию..."
      aria-label="Поиск проектов по названию"
      value={searchInput}
      onChange={handleChange}
    />
  )
}

export function ProjectsPage() {
  const navigate = useNavigate()
  const { query, page, handleQueryChange, handlePageChange } = useProjectsUrlSync()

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
      <ProjectsSearch query={query} onQueryChange={handleQueryChange} />
      <ProjectsList query={query} page={page} onPageChange={handlePageChange} />
    </section>
  )
}

export default ProjectsPage
