import { useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate, useParams } from 'react-router-dom'
import PageHeader from '../../../shared/PageHeader/ui/PageHeader.tsx'
import AppCard from '../../../shared/AppCard/ui/AppCard.tsx'
import AppText from '../../../shared/AppText/ui/AppText.tsx'
import AppTitle from '../../../shared/AppTitle/ui/AppTitle.tsx'
import AppTextInput from '../../../shared/AppTextInput/ui/AppTextInput.tsx'
import AppDropDown from '../../../shared/AppDropDown/ui/AppDropDown.tsx'
import AppButton from '../../../shared/AppButton/ui/AppButton.tsx'
import AppHorizontalLine from '../../../shared/AppHorizontalLine/ui/AppHorizontalLine.tsx'
import AppMinecraftIcon from '../../../shared/AppMinecraftIcon/ui/AppMinecraftIcon.tsx'
import { useProject } from '../../../features/Project/hooks/useProject.ts'
import { useAllTasks } from '../../../features/Task/hooks/useAllTasks.ts'
import { useUpdateProject } from '../hooks/useUpdateProject.ts'
import {
  describeProjectLoadError,
  describeSaveError,
  describeTasksLoadError,
} from '../../../features/Project/lib/projectErrors.ts'
import type { ProjectDTO, TaskDTO, UpdateProjectInputDTO } from '../../../shared/generated/dto.ts'
import styles from './EditProjectPage.module.css'

const FORM_ID = 'edit-project-form'

const PRIORITY_OPTIONS = [
  { value: '1', label: 'Низкий' },
  { value: '2', label: 'Средний' },
  { value: '3', label: 'Высокий' },
] as const

function isAttachable(task: TaskDTO, projectId: number): boolean {
  return task.project_id == null || task.project_id === projectId
}

interface EditProjectFormProps {
  project: ProjectDTO
  tasks: TaskDTO[]
  errorMessage: string | null
  onSave: (fields: UpdateProjectInputDTO, taskIds: number[]) => void
}

export function EditProjectPage() {
  const navigate = useNavigate()
  const params = useParams()
  const id = Number(params.id)
  const isValidId = Number.isFinite(id) && id > 0

  const {
    data: project,
    isError: isProjectError,
    error: projectError,
  } = useProject(id)
  const {
    data: tasks,
    isError: isTasksError,
  } = useAllTasks(id)
  const {
    mutate,
    isPending,
    isError: isSaveError,
    error: saveError,
  } = useUpdateProject(id)

  const isReady =
    isValidId && !isProjectError && !isTasksError && project != null && tasks != null

  const description = !isValidId
    ? 'Некорректный идентификатор проекта.'
    : isProjectError
      ? describeProjectLoadError(projectError)
      : isTasksError
        ? describeTasksLoadError()
        : isReady
          ? 'Измените параметры проекта и привязку задач.'
          : 'Загрузка данных проекта…'

  const handleSave = (fields: UpdateProjectInputDTO, taskIds: number[]) => {
    mutate({ fields, taskIds })
  }

  return (
    <section className={styles.root}>
      <PageHeader
        breadcrumbs="Главная / Проекты / Редактирование"
        title="Редактировать проект"
        description={description}
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={!isReady || isPending}>
              {'Сохранить'}
            </AppButton>
            <AppButton onClick={() => navigate(isValidId ? `/projects/${id}` : '/projects')}>
              {'Отмена'}
            </AppButton>
          </>
        }
      />
      {isReady && project != null && tasks != null && (
        <EditProjectForm
          key={project.id}
          project={project}
          tasks={tasks}
          errorMessage={isSaveError ? describeSaveError(saveError) : null}
          onSave={handleSave}
        />
      )}
    </section>
  )
}

function EditProjectForm({ project, tasks, errorMessage, onSave }: EditProjectFormProps) {
  const [fields, setFields] = useState({
    name: project.name,
    description: project.description,
    iconId: project.icon_id,
    priority: String(project.priority),
  })
  const [selectedIds, setSelectedIds] = useState<number[]>(() =>
    tasks.filter((task) => task.project_id === project.id).map((task) => task.id),
  )
  const [search, setSearch] = useState('')

  const reconcileSelection = (ids: number[]) =>
    ids.filter((id) =>
      tasks.some((task) => task.id === id && isAttachable(task, project.id)),
    )
  const selectedTaskIds = reconcileSelection(selectedIds)

  const setField = (key: keyof typeof fields) => (value: string) =>
    setFields((prev) => ({ ...prev, [key]: value }))

  const attachedTasks = tasks.filter((task) => selectedTaskIds.includes(task.id))
  const trimmedSearch = search.trim().toLowerCase()
  const availableTasks = tasks.filter(
    (task) =>
      !selectedTaskIds.includes(task.id) &&
      isAttachable(task, project.id) &&
      (trimmedSearch === '' || task.name.toLowerCase().includes(trimmedSearch)),
  )

  const unbindTask = (taskId: number) =>
    setSelectedIds((prev) => reconcileSelection(prev).filter((id) => id !== taskId))

  const bindTask = (taskId: number) =>
    setSelectedIds((prev) => {
      const next = reconcileSelection(prev)
      return next.includes(taskId) ? next : [...next, taskId]
    })

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    const name = fields.name.trim()
    if (name === '') {
      window.alert('Название проекта не может быть пустым')
      return
    }
    const taskIds = [...selectedTaskIds].sort((a, b) => a - b)
    onSave(
      {
        name,
        description: fields.description.trim(),
        icon_id: fields.iconId.trim(),
        priority: Number(fields.priority) as 1 | 2 | 3,
      },
      taskIds,
    )
  }

  return (
    <>
      <AppCard secondary>
        <form id={FORM_ID} className={styles.form} onSubmit={handleSubmit}>
          <div className={styles.field}>
            <AppText className={styles.label}>{'Название проекта'}</AppText>
            <AppTextInput
              value={fields.name}
              placeholder="Название"
              onChange={(e) => setField('name')(e.target.value)}
            />
          </div>
          <div className={styles.field}>
            <AppText className={styles.label}>{'Описание'}</AppText>
            <AppTextInput
              value={fields.description}
              placeholder="Описание"
              onChange={(e) => setField('description')(e.target.value)}
            />
          </div>
          <div className={styles.field}>
            <AppText className={styles.label}>{'Иконка'}</AppText>
            <AppTextInput
              value={fields.iconId}
              placeholder="minecraft:iron"
              onChange={(e) => setField('iconId')(e.target.value)}
            />
          </div>
          <div className={styles.field}>
            <AppText className={styles.label}>{'Приоритет'}</AppText>
            <AppDropDown
              value={fields.priority}
              onChange={(e) => setField('priority')(e.target.value)}
            >
              {PRIORITY_OPTIONS.map((o) => (
                <option key={o.value} value={o.value}>{o.label}</option>
              ))}
            </AppDropDown>
          </div>
          {errorMessage != null && (
            <AppText className={styles.error} role="alert">{errorMessage}</AppText>
          )}
        </form>
      </AppCard>

      <AppCard>
        <div className={styles.tasksCard}>
          <AppTitle level={2} className={styles.cardTitle}>{'Задачи проекта'}</AppTitle>
          <div className={styles.field}>
            <AppText className={styles.label}>{'Поиск по задачам'}</AppText>
            <AppTextInput
              value={search}
              placeholder="Поиск по названию…"
              aria-label="Поиск по задачам"
              onChange={(e) => setSearch(e.target.value)}
            />
          </div>

          <div className={styles.section}>
            <AppTitle level={3} className={styles.sectionTitle}>{'Привязанные задачи'}</AppTitle>
            {attachedTasks.length === 0 ? (
              <AppText className={styles.empty}>{'К проекту пока не привязаны задачи'}</AppText>
            ) : (
              attachedTasks.map((task) => (
                <div key={task.id} className={styles.taskRow}>
                  <AppMinecraftIcon name={task.icon_item_name} size={20} />
                  <AppText className={styles.taskName}>{task.name}</AppText>
                  <AppButton type="button" onClick={() => unbindTask(task.id)}>
                    {'Отвязать'}
                  </AppButton>
                </div>
              ))
            )}
          </div>

          <AppHorizontalLine />

          <div className={styles.section}>
            <AppTitle level={3} className={styles.sectionTitle}>{'Доступные задачи'}</AppTitle>
            {availableTasks.length === 0 ? (
              <AppText className={styles.empty}>
                {trimmedSearch !== '' ? 'Ничего не найдено' : 'Нет доступных задач'}
              </AppText>
            ) : (
              availableTasks.map((task) => (
                <div key={task.id} className={styles.taskRow}>
                  <AppMinecraftIcon name={task.icon_item_name} size={20} />
                  <AppText className={styles.taskName}>{task.name}</AppText>
                  <AppButton type="button" onClick={() => bindTask(task.id)}>
                    {'Привязать'}
                  </AppButton>
                </div>
              ))
            )}
          </div>
        </div>
      </AppCard>
    </>
  )
}

export default EditProjectPage
