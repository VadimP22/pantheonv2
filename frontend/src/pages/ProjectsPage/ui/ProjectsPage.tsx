import { useNavigate } from 'react-router-dom'
import { PageHeader } from '../../../shared/PageHeader/ui/PageHeader'
import { AppButton } from '../../../shared/AppButton/ui/AppButton'
import { ProjectsList } from '../../../widgets/ProjectsList/ui/ProjectsList'
import styles from './ProjectsPage.module.css'

/** Страница /projects: PageHeader (breadcrumbs/title/description + actions) + ProjectsList. */
export function ProjectsPage() {
  const navigate = useNavigate()

  return (
    <section className={styles.section}>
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
      <ProjectsList />
    </section>
  )
}

export default ProjectsPage
