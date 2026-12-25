import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createProject, getProject, listProjects, updateProject } from './projects.ts'

const projectResponse = {
  id: 1,
  name: 'Проект',
  description: '',
  icon_id: '',
  priority: 0,
  task_count: 0,
  progress_percent: 0,
  updated_at: '',
}

describe('projects api', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>())
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('createProject добавляет Content-Type application/json', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify(projectResponse), { status: 200 }),
    )
    const input = { name: 'Проект', description: '', icon_id: '', priority: 0 }

    await createProject(input)

    expect(fetch).toHaveBeenCalledWith('/api/projects', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input),
    })
  })

  it('updateProject сохраняет точную форму опций', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify(projectResponse), { status: 200 }),
    )
    const input = { name: 'Новое имя' }

    await updateProject(1, input)

    expect(fetch).toHaveBeenCalledWith('/api/projects/1', {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input),
    })
  })

  it('getProject не передаёт init', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify(projectResponse), { status: 200 }),
    )

    await getProject(1)

    expect(fetch).toHaveBeenCalledWith('/api/projects/1', undefined)
  })

  it('listProjects не передаёт init', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify({ items: [], total: 0, page: 1, page_size: 10, total_pages: 0 }), {
        status: 200,
      }),
    )

    await listProjects({ page: 1, pageSize: 10 })

    expect(fetch).toHaveBeenCalledWith('/api/projects?page=1&page_size=10', undefined)
  })
})
