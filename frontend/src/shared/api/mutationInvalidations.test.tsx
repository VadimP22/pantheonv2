// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import type { QueryKey } from '@tanstack/react-query'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type {
  AnnouncementDTO,
  ProjectDTO,
  StockpileDTO,
  StockpileResourceDTO,
  TaskDTO,
} from '../generated/dto.ts'
import { createAnnouncement } from './announcements.ts'
import { joinTask, leaveTask } from './participants.ts'
import {
  createProject,
  deleteProject,
  replaceProjectTasks,
  updateProject,
} from './projects.ts'
import { createStockpile, deleteStockpile } from './stockpile.ts'
import {
  depositStockpileResource,
  withdrawStockpileResource,
} from './stockpileResources.ts'
import { createTask, deleteTask, depositTask, updateTask } from './tasks.ts'
import {
  globalSearchKeys,
  projectKeys,
  stockpileKeys,
  stockpileResourceKeys,
  taskKeys,
} from './keys.ts'
import { useCreateAnnouncement } from '../../pages/CreateAnnouncementPage/hooks/useCreateAnnouncement.ts'
import { useCreateProject } from '../../pages/CreateProjectPage/hooks/useCreateProject.ts'
import { useCreateStockpile } from '../../pages/CreateStockpilePage/hooks/useCreateStockpile.ts'
import { useCreateTask } from '../../pages/CreateTaskPage/hooks/useCreateTask.ts'
import { useUpdateProject } from '../../pages/EditProjectPage/hooks/useUpdateProject.ts'
import { useDeleteProject } from '../../features/Project/hooks/useDeleteProject.ts'
import { useDeleteStockpile } from '../../features/Stockpile/hooks/useDeleteStockpile.ts'
import { useDepositStockpileResource } from '../../features/Stockpile/hooks/useDepositStockpileResource.ts'
import { useWithdrawStockpileResource } from '../../features/Stockpile/hooks/useWithdrawStockpileResource.ts'
import { useDepositTask } from '../../features/Task/hooks/useDepositTask.ts'
import { useUpdateTask } from '../../features/Task/hooks/useUpdateTask.ts'
import { useToggleParticipation } from '../../features/Task/hooks/useToggleParticipation.ts'
import { useReplaceProjectTasks } from '../../features/TaskProjectLink/hooks/useReplaceProjectTasks.ts'
import { useDeleteTask } from '../../widgets/TasksList/hooks/useDeleteTask.ts'

vi.mock('./announcements.ts', () => ({ createAnnouncement: vi.fn() }))
vi.mock('./participants.ts', () => ({
  joinTask: vi.fn(),
  leaveTask: vi.fn(),
}))
vi.mock('./projects.ts', () => ({
  createProject: vi.fn(),
  deleteProject: vi.fn(),
  updateProject: vi.fn(),
  replaceProjectTasks: vi.fn(),
}))
vi.mock('./stockpile.ts', () => ({
  createStockpile: vi.fn(),
  deleteStockpile: vi.fn(),
}))
vi.mock('./stockpileResources.ts', () => ({
  depositStockpileResource: vi.fn(),
  withdrawStockpileResource: vi.fn(),
}))
vi.mock('./tasks.ts', () => ({
  createTask: vi.fn(),
  deleteTask: vi.fn(),
  depositTask: vi.fn(),
  updateTask: vi.fn(),
}))

const createAnnouncementMock = vi.mocked(createAnnouncement)
const joinTaskMock = vi.mocked(joinTask)
const leaveTaskMock = vi.mocked(leaveTask)
const createProjectMock = vi.mocked(createProject)
const deleteProjectMock = vi.mocked(deleteProject)
const updateProjectMock = vi.mocked(updateProject)
const replaceProjectTasksMock = vi.mocked(replaceProjectTasks)
const createStockpileMock = vi.mocked(createStockpile)
const deleteStockpileMock = vi.mocked(deleteStockpile)
const depositStockpileResourceMock = vi.mocked(depositStockpileResource)
const withdrawStockpileResourceMock = vi.mocked(withdrawStockpileResource)
const createTaskMock = vi.mocked(createTask)
const deleteTaskMock = vi.mocked(deleteTask)
const depositTaskMock = vi.mocked(depositTask)
const updateTaskMock = vi.mocked(updateTask)

function makeTask(overrides: Partial<TaskDTO> = {}): TaskDTO {
  return {
    id: 5,
    name: 'Задача',
    description: '',
    icon_item_name: 'minecraft:stick',
    is_checkbox: true,
    done: false,
    deleted: false,
    item_id: '',
    item_count: 0,
    target_item_count: 0,
    ...overrides,
  }
}

function makeProject(): ProjectDTO {
  return {
    id: 42,
    name: 'Проект',
    description: '',
    icon_id: 'minecraft:chest',
    priority: 1,
    task_count: 0,
    progress_percent: 0,
    updated_at: '2026-01-01T00:00:00Z',
    version: 'v1',
  }
}

function makeStockpile(): StockpileDTO {
  return {
    id: 7,
    name: 'Склад',
    dimension: 'overworld',
    icon_name: 'minecraft:chest',
    x: 0,
    y: 64,
    z: 0,
    updated_at: '2026-01-01T00:00:00Z',
    item_count: 0,
    item_type_count: 0,
  }
}

function makeAnnouncement(): AnnouncementDTO {
  return {
    id: 1,
    markdown_file_id: 2,
    title: 'Новость',
    description: '',
  }
}

function makeResource(): StockpileResourceDTO {
  return {
    id: 1,
    stockpile_id: 7,
    item_id: 'minecraft:stone',
    item_count: 1,
  }
}

type MutationHook<V> = () => {
  mutate: (variables: V, options?: { onSuccess?: () => void }) => void
}

async function expectInvalidations<V>(
  useMutationHook: MutationHook<V>,
  variables: V,
  expected: QueryKey[],
) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
  const done = vi.fn()

  const { result } = renderHook(() => useMutationHook(), {
    wrapper: ({ children }) => (
      <QueryClientProvider client={queryClient}>
        <MemoryRouter>{children}</MemoryRouter>
      </QueryClientProvider>
    ),
  })

  act(() => {
    result.current.mutate(variables, { onSuccess: done })
  })

  await waitFor(
    () => {
      expect(done).toHaveBeenCalledTimes(1)
      expect(invalidateSpy.mock.calls.length).toBe(expected.length)
    },
    { timeout: 4_000 },
  )
  expect(invalidateSpy.mock.calls.map(([filters]) => filters?.queryKey)).toEqual(expected)
}

afterEach(cleanup)

beforeEach(() => {
  createTaskMock.mockResolvedValue(makeTask({ id: 5, project_id: 42 }))
  createProjectMock.mockResolvedValue(makeProject())
  deleteProjectMock.mockResolvedValue(undefined)
  createStockpileMock.mockResolvedValue(makeStockpile())
  deleteStockpileMock.mockResolvedValue(undefined)
  createAnnouncementMock.mockResolvedValue(makeAnnouncement())
  updateProjectMock.mockResolvedValue(makeProject())
  replaceProjectTasksMock.mockResolvedValue(makeProject())
  deleteTaskMock.mockResolvedValue(undefined)
  joinTaskMock.mockResolvedValue(undefined)
  leaveTaskMock.mockResolvedValue(undefined)
  depositTaskMock.mockResolvedValue(
    makeTask({ id: 5, project_id: 42, stockpile_id: 7 }),
  )
  updateTaskMock.mockResolvedValue(makeTask({ id: 5 }))
  depositStockpileResourceMock.mockResolvedValue(makeResource())
  withdrawStockpileResourceMock.mockResolvedValue(undefined)
})

describe('инвалидация mutation-хуков', () => {
  it('useCreateTask с проектом', async () => {
    await expectInvalidations(
      useCreateTask,
      {
        name: 'Новая',
        description: '',
        icon_item_name: 'minecraft:stick',
        is_checkbox: true,
        item_id: '',
        item_count: 0,
        target_item_count: 0,
        project_id: 42,
      },
      [
        taskKeys.lists(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
        projectKeys.lists(),
        projectKeys.detail(42),
        projectKeys.taskLink(),
        projectKeys.editPage(),
      ],
    )
  })

  it('useCreateTask без проекта', async () => {
    createTaskMock.mockResolvedValueOnce(makeTask({ id: 6 }))
    await expectInvalidations(
      useCreateTask,
      {
        name: 'Без проекта',
        description: '',
        icon_item_name: 'minecraft:stick',
        is_checkbox: true,
        item_id: '',
        item_count: 0,
        target_item_count: 0,
      },
      [
        taskKeys.lists(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
      ],
    )
  })

  it('useCreateProject', async () => {
    await expectInvalidations(
      useCreateProject,
      { name: 'Проект', description: '', icon_id: '', priority: 1 },
      [projectKeys.lists()],
    )
  })

  it('useCreateStockpile', async () => {
    await expectInvalidations(
      useCreateStockpile,
      { name: 'Склад', dimension: 'overworld', icon_name: 'minecraft:chest', x: 0, y: 64, z: 0 },
      [stockpileKeys.lists()],
    )
  })

  it('useCreateAnnouncement', async () => {
    await expectInvalidations(
      useCreateAnnouncement,
      { title: 'Новость', description: '', content: '# Текст' },
      [['announcements', 'list']],
    )
  })

  it('useUpdateProject', async () => {
    await expectInvalidations(
      () => useUpdateProject(42),
      { fields: { name: 'Новое имя' }, taskIds: [5], expectedVersion: 'v1' },
      [
        taskKeys.lists(),
        taskKeys.details(),
        taskKeys.taskLink(),
        projectKeys.lists(),
        projectKeys.detail(42),
        projectKeys.taskLink(),
      ],
    )
  })

  it('useReplaceProjectTasks', async () => {
    await expectInvalidations(
      useReplaceProjectTasks,
      { projectId: 42, taskIds: [5], expectedVersion: 'v1' },
      [
        taskKeys.lists(),
        taskKeys.details(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
        projectKeys.lists(),
        projectKeys.detail(42),
        projectKeys.taskLink(),
        projectKeys.editPage(),
      ],
    )
  })

  it('useDeleteTask', async () => {
    await expectInvalidations(
      useDeleteTask,
      5,
      [
        taskKeys.detail(5),
        taskKeys.lists(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
        projectKeys.lists(),
        projectKeys.details(),
        projectKeys.taskLink(),
        projectKeys.editPage(),
        globalSearchKeys.all,
      ],
    )
  })

  it('useDeleteProject', async () => {
    await expectInvalidations(useDeleteProject, 42, [
      projectKeys.lists(),
      projectKeys.details(),
      projectKeys.taskLink(),
      projectKeys.editPage(),
      taskKeys.lists(),
      taskKeys.details(),
      taskKeys.allPages(),
      taskKeys.taskLink(),
      taskKeys.editProject(),
      globalSearchKeys.all,
    ])
  })

  it('useDeleteStockpile', async () => {
    await expectInvalidations(useDeleteStockpile, 7, [
      stockpileKeys.lists(),
      stockpileKeys.detail(7),
      stockpileResourceKeys.forStockpile(7),
      taskKeys.lists(),
      taskKeys.details(),
      taskKeys.allPages(),
      taskKeys.taskLink(),
      taskKeys.editProject(),
      globalSearchKeys.all,
    ])
  })

  it('useToggleParticipation', async () => {
    await expectInvalidations(() => useToggleParticipation(5), true, [
      ['participants', 'me', 5],
      ['participants', 'count', 5],
      taskKeys.lists(),
    ])
  })

  it('useDepositTask с проектом и складом', async () => {
    await expectInvalidations(() => useDepositTask(5), { count: 3 }, [
      taskKeys.detail(5),
      taskKeys.lists(),
      taskKeys.allPages(),
      taskKeys.taskLink(),
      taskKeys.editProject(),
      ['participants', 'me', 5],
      ['participants', 'count', 5],
      projectKeys.lists(),
      projectKeys.detail(42),
      projectKeys.taskLink(),
      projectKeys.editPage(),
      stockpileKeys.lists(),
      stockpileKeys.detail(7),
      stockpileResourceKeys.forStockpile(7),
    ])
  })

  it('useDepositTask без проекта и склада', async () => {
    depositTaskMock.mockResolvedValueOnce(makeTask({ id: 5 }))
    await expectInvalidations(() => useDepositTask(5), { count: 1 }, [
      taskKeys.detail(5),
      taskKeys.lists(),
      taskKeys.allPages(),
      taskKeys.taskLink(),
      taskKeys.editProject(),
      ['participants', 'me', 5],
      ['participants', 'count', 5],
    ])
  })

  it('useUpdateTask без проекта', async () => {
    await expectInvalidations(
      useUpdateTask,
      { id: 5, input: { done: true }, previousProjectId: null },
      [
        taskKeys.detail(5),
        taskKeys.lists(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
      ],
    )
  })

  it('useUpdateTask с прежним и новым проектом', async () => {
    updateTaskMock.mockResolvedValueOnce(makeTask({ id: 5, project_id: 7 }))
    await expectInvalidations(
      useUpdateTask,
      { id: 5, input: { done: true }, previousProjectId: 42 },
      [
        taskKeys.detail(5),
        taskKeys.lists(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
        projectKeys.lists(),
        projectKeys.detail(42),
        projectKeys.detail(7),
        projectKeys.taskLink(),
        projectKeys.editPage(),
      ],
    )
  })

  it('useUpdateTask с тем же проектом', async () => {
    updateTaskMock.mockResolvedValueOnce(makeTask({ id: 5, project_id: 42 }))
    await expectInvalidations(
      useUpdateTask,
      { id: 5, input: { done: true }, previousProjectId: 42 },
      [
        taskKeys.detail(5),
        taskKeys.lists(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
        projectKeys.lists(),
        projectKeys.detail(42),
        projectKeys.taskLink(),
        projectKeys.editPage(),
      ],
    )
  })

  it('useUpdateTask при привязке к проекту', async () => {
    updateTaskMock.mockResolvedValueOnce(makeTask({ id: 5, project_id: 42 }))
    await expectInvalidations(
      useUpdateTask,
      { id: 5, input: { project_id: 42 }, previousProjectId: null },
      [
        taskKeys.detail(5),
        taskKeys.lists(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
        projectKeys.lists(),
        projectKeys.detail(42),
        projectKeys.taskLink(),
        projectKeys.editPage(),
      ],
    )
  })

  it('useUpdateTask при отвязке от проекта', async () => {
    updateTaskMock.mockResolvedValueOnce(makeTask({ id: 5 }))
    await expectInvalidations(
      useUpdateTask,
      { id: 5, input: { project_id: 0 }, previousProjectId: 42 },
      [
        taskKeys.detail(5),
        taskKeys.lists(),
        taskKeys.allPages(),
        taskKeys.taskLink(),
        taskKeys.editProject(),
        projectKeys.lists(),
        projectKeys.detail(42),
        projectKeys.taskLink(),
        projectKeys.editPage(),
      ],
    )
  })

  it('useDepositStockpileResource', async () => {
    await expectInvalidations(
      () => useDepositStockpileResource(7),
      { item_id: 'minecraft:stone', count: 1 },
      [
        stockpileKeys.lists(),
        stockpileKeys.detail(7),
        stockpileResourceKeys.forStockpile(7),
      ],
    )
  })

  it('useWithdrawStockpileResource', async () => {
    await expectInvalidations(
      () => useWithdrawStockpileResource(7),
      { item_id: 'minecraft:stone', count: 1 },
      [
        stockpileKeys.lists(),
        stockpileKeys.detail(7),
        stockpileResourceKeys.forStockpile(7),
      ],
    )
  })
})
