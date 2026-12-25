import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { listTasks, updateTask } from './tasks.ts'

const taskResponse = {
  id: 5,
  name: 'Задача',
  description: '',
  icon_item_name: 'minecraft:stick',
  is_checkbox: true,
  done: true,
  deleted: false,
  item_id: '',
  item_count: 0,
  target_item_count: 0,
}

const emptyPage = {
  items: [],
  total: 0,
  total_all: 0,
  total_mine: 0,
  page: 1,
  page_size: 6,
  total_pages: 0,
}

describe('listTasks', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>())
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('использует дефолты пагинации и не добавляет лишние параметры', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response(JSON.stringify(emptyPage), { status: 200 }))
    await listTasks()
    expect(fetch).toHaveBeenCalledWith('/api/tasks?page=1&page_size=6', undefined)
  })

  it('сериализует mine и projectId', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response(JSON.stringify(emptyPage), { status: 200 }))
    await listTasks({ page: 2, pageSize: 50, mine: true, projectId: 42 })
    expect(fetch).toHaveBeenCalledWith(
      '/api/tasks?page=2&page_size=50&mine=true&project_id=42',
      undefined,
    )
  })

  it('не добавляет project_id при отсутствии projectId и mine=false', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response(JSON.stringify(emptyPage), { status: 200 }))
    await listTasks({ page: 3, pageSize: 10, mine: false })
    expect(fetch).toHaveBeenCalledWith('/api/tasks?page=3&page_size=10', undefined)
  })

  it('сериализует done=true и done=false только когда параметр определён', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response(JSON.stringify(emptyPage), { status: 200 }))
    await listTasks({ done: false })
    expect(fetch).toHaveBeenCalledWith('/api/tasks?page=1&page_size=6&done=false', undefined)

    vi.mocked(fetch).mockResolvedValueOnce(new Response(JSON.stringify(emptyPage), { status: 200 }))
    await listTasks({ page: 2, pageSize: 10, mine: true, projectId: 42, done: true })
    expect(fetch).toHaveBeenCalledWith(
      '/api/tasks?page=2&page_size=10&mine=true&project_id=42&done=true',
      undefined,
    )

    vi.mocked(fetch).mockResolvedValueOnce(new Response(JSON.stringify(emptyPage), { status: 200 }))
    await listTasks({ done: undefined })
    expect(fetch).toHaveBeenCalledWith('/api/tasks?page=1&page_size=6', undefined)
  })
})

describe('updateTask', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>())
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('отправляет PUT с JSON-телом', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify(taskResponse), { status: 200 }),
    )
    const input = { done: true, project_id: 0 }
    const result = await updateTask(5, input)
    expect(fetch).toHaveBeenCalledWith('/api/tasks/5', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input),
    })
    expect(result).toEqual(taskResponse)
  })
})
