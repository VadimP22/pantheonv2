import { describe, expect, it, vi } from 'vitest'
import type { TaskDTO, TaskPageDTO } from '../generated/dto.ts'
import type { ListTasksParams } from './tasks.ts'
import { fetchAllTasks } from './taskPages.ts'

function makeTask(id: number): TaskDTO {
  return {
    id,
    name: `Задача ${id}`,
    description: '',
    icon_item_name: 'minecraft:stick',
    is_checkbox: true,
    done: false,
    deleted: false,
    item_id: '',
    item_count: 0,
    target_item_count: 0,
  }
}

function makePage(items: TaskDTO[], overrides: Partial<TaskPageDTO> = {}): TaskPageDTO {
  return {
    items,
    total: items.length,
    total_all: items.length,
    total_mine: items.length,
    page: 1,
    page_size: 100,
    total_pages: items.length === 0 ? 0 : 1,
    ...overrides,
  }
}

function createDeferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

describe('fetchAllTasks', () => {
  it('запрашивает одну страницу с { page, pageSize: 100 }', async () => {
    const loader = vi.fn(async () =>
      makePage([makeTask(1), makeTask(2)], { total_pages: 1 }),
    )

    await expect(fetchAllTasks(loader)).resolves.toEqual([makeTask(1), makeTask(2)])
    expect(loader).toHaveBeenCalledTimes(1)
    expect(loader).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
  })

  it('загружает страницы после первой параллельно и сохраняет порядок страниц', async () => {
    const second = createDeferred<TaskPageDTO>()
    const third = createDeferred<TaskPageDTO>()
    const loader = vi.fn((params: ListTasksParams) => {
      if (params.page === 1) {
        return Promise.resolve(
          makePage([makeTask(1)], { page: 1, total_pages: 3 }),
        )
      }
      if (params.page === 2) return second.promise
      return third.promise
    })

    const resultPromise = fetchAllTasks(loader)
    await vi.waitFor(() => {
      expect(loader).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
      expect(loader).toHaveBeenCalledWith({ page: 3, pageSize: 100 })
    })

    third.resolve(makePage([makeTask(3)], { page: 3, total_pages: 3 }))
    second.resolve(makePage([makeTask(2)], { page: 2, total_pages: 3 }))

    await expect(resultPromise).resolves.toEqual([makeTask(1), makeTask(2), makeTask(3)])
  })

  it('останавливается на первой пустой странице', async () => {
    const loader = vi.fn(async (params: ListTasksParams) => {
      if (params.page === 1) {
        return makePage([makeTask(1)], { page: 1, total_pages: 3 })
      }
      if (params.page === 2) {
        return makePage([], { page: 2, total_pages: 3 })
      }
      return makePage([makeTask(3)], { page: 3, total_pages: 3 })
    })

    await expect(fetchAllTasks(loader)).resolves.toEqual([makeTask(1)])
  })

  it('не запрашивает следующие страницы при пустой первой странице', async () => {
    const loader = vi.fn(async () => makePage([], { page: 1, total_pages: 2 }))
    await expect(fetchAllTasks(loader)).resolves.toEqual([])
    expect(loader).toHaveBeenCalledTimes(1)
    expect(loader).toHaveBeenCalledWith({ page: 1, pageSize: 100 })
  })

  it('отклоняет запрос при ошибке любой страницы', async () => {
    const loader = vi.fn(async (params: ListTasksParams) => {
      if (params.page === 1) {
        return makePage([makeTask(1)], { page: 1, total_pages: 3 })
      }
      if (params.page === 2) {
        throw new Error('boom')
      }
      return makePage([makeTask(3)], { page: 3, total_pages: 3 })
    })

    await expect(fetchAllTasks(loader)).rejects.toThrow('boom')
    expect(loader).toHaveBeenCalledWith({ page: 2, pageSize: 100 })
    expect(loader).toHaveBeenCalledWith({ page: 3, pageSize: 100 })
  })

  it('догружает страницы следующей волной при росте total_pages', async () => {
    const loader = vi.fn(async (params: ListTasksParams) => {
      if (params.page === 1) {
        return makePage([makeTask(1)], { page: 1, total_pages: 2 })
      }
      if (params.page === 2) {
        return makePage([makeTask(2)], { page: 2, total_pages: 3 })
      }
      return makePage([makeTask(3)], { page: 3, total_pages: 3 })
    })

    await expect(fetchAllTasks(loader)).resolves.toEqual([
      makeTask(1),
      makeTask(2),
      makeTask(3),
    ])
    expect(loader.mock.calls.map(([params]) => params)).toEqual([
      { page: 1, pageSize: 100 },
      { page: 2, pageSize: 100 },
      { page: 3, pageSize: 100 },
    ])
  })
})
