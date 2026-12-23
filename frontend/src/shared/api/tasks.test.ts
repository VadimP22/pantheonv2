import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { listTasks } from './tasks.ts'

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
})
