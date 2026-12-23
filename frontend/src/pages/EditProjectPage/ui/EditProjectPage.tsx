import { memo, useCallback, useMemo, useState } from 'react'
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
import ItemPicker from '../../../features/itemCompletions/ui/ItemPicker.tsx'
import { useEditProject } from '../hooks/useEditProject.ts'
import { useProjectTasks } from '../hooks/useProjectTasks.ts'
import { useUpdateProject } from '../hooks/useUpdateProject.ts'
import {
  describeProjectLoadError,
  describeTasksLoadError,
} from '../../../features/Project/lib/projectErrors.ts'
import {
  describeProjectSaveError,
  isProjectSaveConflict,
} from '../lib/projectSaveErrors.ts'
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
    isPending: isProjectPending,
    isFetching: isProjectFetching,
    isError: isProjectError,
    error: projectError,
    refetch: refetchProject,
  } = useEditProject(id)
  const projectVersion =
    project?.version != null && project.version !== '' ? project.version : null
  const projectSettled =
    isValidId &&
    !isProjectPending &&
    !isProjectFetching &&
    !isProjectError &&
    project != null
  const hasProjectVersion = projectVersion != null
  const isVersionMissing = projectSettled && !hasProjectVersion
  const initialTasksEnabled = projectSettled && hasProjectVersion
  const {
    allTasks: tasks,
    isTasksPending,
    isTasksFetching,
    isTasksError,
    refetch: refetchTasks,
  } = useProjectTasks(id, initialTasksEnabled)
  const {
    mutate,
    isPending,
    isError: isSaveError,
    error: saveError,
  } = useUpdateProject(id)
  const [formGeneration, setFormGeneration] = useState(0)
  const [isRecovering, setIsRecovering] = useState(false)

  const hasDraftData =
    isValidId &&
    !isProjectError &&
    !isTasksError &&
    project != null &&
    projectVersion != null &&
    tasks != null
  const isSavingDisabled =
    !hasDraftData ||
    isPending ||
    isRecovering ||
    isProjectPending ||
    isProjectFetching ||
    isTasksPending ||
    isTasksFetching ||
    isProjectError ||
    isTasksError

  const description = !isValidId
    ? 'Некорректный идентификатор проекта.'
    : isProjectError
      ? describeProjectLoadError(projectError)
      : isVersionMissing
        ? 'Не удалось определить версию проекта. Обновите страницу.'
        : isTasksError
          ? describeTasksLoadError()
          : !hasDraftData
            ? 'Загрузка данных проекта…'
            : 'Измените параметры проекта и привязку задач.'

  const handleSave = (fields: UpdateProjectInputDTO, taskIds: number[]) => {
    if (isSavingDisabled || projectVersion == null) return
    const submittedVersion = projectVersion
    mutate(
      { fields, taskIds, expectedVersion: submittedVersion },
      {
        onError: async (error) => {
          if (!isProjectSaveConflict(error)) return
          setIsRecovering(true)
          try {
            const projectResult = await refetchProject()
            if (projectResult.isError || projectResult.data == null) return
            const refreshedVersion =
              projectResult.data.version != null && projectResult.data.version !== ''
                ? projectResult.data.version
                : null
            const tasksResult = await refetchTasks()
            if (tasksResult.isError) return
            if (refreshedVersion !== submittedVersion) {
              setFormGeneration((prev) => prev + 1)
            }
          } finally {
            setIsRecovering(false)
          }
        },
      },
    )
  }

  return (
    <section className={styles.root}>
      <PageHeader
        breadcrumbs="Главная / Проекты / Редактирование"
        title="Редактировать проект"
        description={description}
        actions={
          <>
            <AppButton primary type="submit" form={FORM_ID} disabled={isSavingDisabled}>
              {'Сохранить'}
            </AppButton>
            <AppButton onClick={() => navigate(isValidId ? `/projects/${id}` : '/projects')}>
              {'Отмена'}
            </AppButton>
          </>
        }
      />
      {hasDraftData && project != null && tasks != null && (
        <EditProjectForm
          key={`${project.id}:${formGeneration}`}
          project={project}
          tasks={tasks}
          errorMessage={isSaveError ? describeProjectSaveError(saveError) : null}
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

  const attachableTaskIds = useMemo(
    () =>
      new Set(
        tasks
          .filter((task) => isAttachable(task, project.id))
          .map((task) => task.id),
      ),
    [tasks, project.id],
  )
  const selectedTaskIds = useMemo(
    () => selectedIds.filter((id) => attachableTaskIds.has(id)),
    [selectedIds, attachableTaskIds],
  )
  const selectedTaskIdSet = useMemo(
    () => new Set(selectedTaskIds),
    [selectedTaskIds],
  )

  const setField = useCallback(
    (key: keyof typeof fields) => (value: string) =>
      setFields((prev) => ({ ...prev, [key]: value })),
    [],
  )

  const attachedTasks = useMemo(
    () => tasks.filter((task) => selectedTaskIdSet.has(task.id)),
    [tasks, selectedTaskIdSet],
  )
  const trimmedSearch = useMemo(() => search.trim().toLowerCase(), [search])
  const availableTasks = useMemo(
    () =>
      tasks.filter(
        (task) =>
          !selectedTaskIdSet.has(task.id) &&
          attachableTaskIds.has(task.id) &&
          (trimmedSearch === '' || task.name.toLowerCase().includes(trimmedSearch)),
      ),
    [tasks, selectedTaskIdSet, attachableTaskIds, trimmedSearch],
  )

  const reconcileSelection = useCallback(
    (ids: number[]) => ids.filter((id) => attachableTaskIds.has(id)),
    [attachableTaskIds],
  )

  const unbindTask = useCallback(
    (taskId: number) =>
      setSelectedIds((prev) => reconcileSelection(prev).filter((id) => id !== taskId)),
    [reconcileSelection],
  )

  const bindTask = useCallback(
    (taskId: number) =>
      setSelectedIds((prev) => {
        const next = reconcileSelection(prev)
        return next.includes(taskId) ? next : [...next, taskId]
      }),
    [reconcileSelection],
  )

  const handleSubmit = (event: FormEvent) => {
    event.preventDefault()
    const name = fields.name.trim()
    if (name === '') {
      window.alert('Название проекта не может быть пустым')
      return
    }
    if (fields.iconId.trim() === '') {
      window.alert('Укажите иконку')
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
            <ItemPicker
              value={fields.iconId || null}
              onChange={(next) => setField('iconId')(next ?? '')}
              placeholder="minecraft:iron"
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

          <AttachedTasksSection tasks={attachedTasks} onUnbind={unbindTask} />

          <AppHorizontalLine />

          <AvailableTasksSection
            tasks={availableTasks}
            trimmedSearch={trimmedSearch}
            onBind={bindTask}
          />
        </div>
      </AppCard>
    </>
  )
}

interface EditableTaskRowProps {
  task: TaskDTO
  actionLabel: 'Отвязать' | 'Привязать'
  onAction: (taskId: number) => void
}

const EditableTaskRow = memo(function EditableTaskRow({
  task,
  actionLabel,
  onAction,
}: EditableTaskRowProps) {
  const handleAction = useCallback(() => onAction(task.id), [onAction, task.id])

  return (
    <div className={styles.taskRow}>
      <AppMinecraftIcon name={task.icon_item_name} size={20} />
      <AppText className={styles.taskName}>{task.name}</AppText>
      <AppButton type="button" onClick={handleAction}>
        {actionLabel}
      </AppButton>
    </div>
  )
})

interface AttachedTasksSectionProps {
  tasks: TaskDTO[]
  onUnbind: (taskId: number) => void
}

const AttachedTasksSection = memo(function AttachedTasksSection({
  tasks,
  onUnbind,
}: AttachedTasksSectionProps) {
  return (
    <div className={styles.section}>
      <AppTitle level={3} className={styles.sectionTitle}>{'Привязанные задачи'}</AppTitle>
      {tasks.length === 0 ? (
        <AppText className={styles.empty}>{'К проекту пока не привязаны задачи'}</AppText>
      ) : (
        tasks.map((task) => (
          <EditableTaskRow
            key={task.id}
            task={task}
            actionLabel="Отвязать"
            onAction={onUnbind}
          />
        ))
      )}
    </div>
  )
})

interface AvailableTasksSectionProps {
  tasks: TaskDTO[]
  trimmedSearch: string
  onBind: (taskId: number) => void
}

const AvailableTasksSection = memo(function AvailableTasksSection({
  tasks,
  trimmedSearch,
  onBind,
}: AvailableTasksSectionProps) {
  return (
    <div className={styles.section}>
      <AppTitle level={3} className={styles.sectionTitle}>{'Доступные задачи'}</AppTitle>
      {tasks.length === 0 ? (
        <AppText className={styles.empty}>
          {trimmedSearch !== '' ? 'Ничего не найдено' : 'Нет доступных задач'}
        </AppText>
      ) : (
        tasks.map((task) => (
          <EditableTaskRow
            key={task.id}
            task={task}
            actionLabel="Привязать"
            onAction={onBind}
          />
        ))
      )}
    </div>
  )
})

export default EditProjectPage
