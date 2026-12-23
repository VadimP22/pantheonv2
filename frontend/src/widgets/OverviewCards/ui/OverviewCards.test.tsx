// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { ProjectPageDTO, StockpilePageDTO, TaskPageDTO } from '../../../shared/generated/dto.ts'
import { listProjects } from '../../../shared/api/projects.ts'
import { listStockpiles } from '../../../shared/api/stockpile.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import { getUsersCount } from '../../../shared/api/users.ts'
import { OverviewCards } from './OverviewCards.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

vi.mock('../../../shared/api/projects.ts', () => ({ listProjects: vi.fn() }))
vi.mock('../../../shared/api/tasks.ts', () => ({ listTasks: vi.fn() }))
vi.mock('../../../shared/api/stockpile.ts', () => ({ listStockpiles: vi.fn() }))
vi.mock('../../../shared/api/users.ts', () => ({ getUsersCount: vi.fn() }))

const listProjectsMock = vi.mocked(listProjects)
const listTasksMock = vi.mocked(listTasks)
const listStockpilesMock = vi.mocked(listStockpiles)
const getUsersCountMock = vi.mocked(getUsersCount)

function createDeferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((res) => {
    resolve = res
  })
  return { promise, resolve }
}

function makePages<T>(total: number) {
  return {
    items: [],
    total,
    total_all: total,
    total_mine: total,
    page: 1,
    page_size: 1,
    total_pages: 1,
  } as T
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

afterEach(() => {
  if (mountedRoot != null) {
    act(() => {
      mountedRoot?.unmount()
    })
  }
  mountedContainer?.remove()
  mountedRoot = undefined
  mountedContainer = undefined
})

describe('OverviewCards', () => {
  it('показывает подписи и независимо обновляет карточки по мере ответов', async () => {
    const projectsDeferred = createDeferred<ProjectPageDTO>()
    const tasksDeferred = createDeferred<TaskPageDTO>()
    const stockpilesDeferred = createDeferred<StockpilePageDTO>()
    const usersDeferred = createDeferred<{ count: number }>()
    listProjectsMock.mockReturnValue(projectsDeferred.promise)
    listTasksMock.mockReturnValue(tasksDeferred.promise)
    listStockpilesMock.mockReturnValue(stockpilesDeferred.promise)
    getUsersCountMock.mockReturnValue(usersDeferred.promise)

    const container = document.createElement('div')
    document.body.append(container)
    const root = createRoot(container)
    const queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    act(() => {
      root.render(
        <QueryClientProvider client={queryClient}>
          <OverviewCards />
        </QueryClientProvider>,
      )
    })
    mountedRoot = root
    mountedContainer = container

    const getSection = () => {
      const section = container.querySelector('section')
      if (section == null) throw new Error('Не найден блок сводки')
      return section
    }
    const getValues = () =>
      Array.from(getSection().querySelectorAll('h2')).map((node) => node.textContent)
    const getLabels = () =>
      Array.from(getSection().querySelectorAll('p')).map((node) => node.textContent)

    expect(getLabels()).toEqual([
      'Активных проектов',
      'Открытых задач',
      'Складов клана',
      'Участников клана',
    ])
    expect(getValues()).toEqual(['…', '…', '…', '…'])
    expect(listProjectsMock).toHaveBeenCalledTimes(1)
    expect(listTasksMock).toHaveBeenCalledTimes(1)
    expect(listStockpilesMock).toHaveBeenCalledTimes(1)
    expect(getUsersCountMock).toHaveBeenCalledTimes(1)

    await act(async () => {
      projectsDeferred.resolve(makePages<ProjectPageDTO>(7))
      await projectsDeferred.promise
    })
    await vi.waitFor(() => {
      expect(getValues()).toEqual(['7', '…', '…', '…'])
    })
    expect(listProjectsMock).toHaveBeenCalledTimes(1)
    expect(listTasksMock).toHaveBeenCalledTimes(1)

    await act(async () => {
      tasksDeferred.resolve(makePages<TaskPageDTO>(3))
      await tasksDeferred.promise
    })
    await vi.waitFor(() => {
      expect(getValues()).toEqual(['7', '3', '…', '…'])
    })

    await act(async () => {
      stockpilesDeferred.resolve(makePages<StockpilePageDTO>(5))
      usersDeferred.resolve({ count: 9 })
      await Promise.all([stockpilesDeferred.promise, usersDeferred.promise])
    })
    await vi.waitFor(() => {
      expect(getValues()).toEqual(['7', '3', '5', '9'])
    })
    expect(listStockpilesMock).toHaveBeenCalledTimes(1)
    expect(getUsersCountMock).toHaveBeenCalledTimes(1)
  })
})
