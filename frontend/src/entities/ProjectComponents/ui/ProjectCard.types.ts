/** Пропсы карточки проекта. */
export interface ProjectCardProps {
  /** DTO проекта (ProjectDTO). */
  item: {
    id: number
    name: string
    description: string
    icon_id: string
    priority: number
    task_count: number
    progress_percent: number
    updated_at: string
  }
}
