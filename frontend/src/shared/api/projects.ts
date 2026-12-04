import { request } from './http'
import type { ProjectDTO, CreateProjectInputDTO, ProjectPageDTO } from '../../shared/generated/dto'

/** Параметры запроса списка проектов. */
export interface ListProjectsParams {
  /** Номер страницы (1-based). */
  page?: number
  /** Размер страницы. */
  pageSize?: number
  /** Подстрока названия проекта для серверного поиска; пустая не отправляется. */
  query?: string
}

/** Возвращает страницу проектов. GET /api/projects. */
export function listProjects(params: ListProjectsParams = {}): Promise<ProjectPageDTO> {
  const q = new URLSearchParams()
  if (params.page !== undefined) q.set('page', String(params.page))
  if (params.pageSize !== undefined) q.set('page_size', String(params.pageSize))
  const query = params.query?.trim()
  if (query) q.set('query', query)
  return request<ProjectPageDTO>(`/api/projects?${q.toString()}`)
}

export function createProject(input: CreateProjectInputDTO): Promise<ProjectDTO> {
  return request<ProjectDTO>('/api/projects', { method: 'POST', body: JSON.stringify(input) })
}

export function getProject(id: number): Promise<ProjectDTO> {
  return request<ProjectDTO>(`/api/projects/${id}`)
}
