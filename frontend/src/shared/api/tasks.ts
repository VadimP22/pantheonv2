import type { CreateTaskInputDTO, DepositTaskInputDTO, TaskDTO, TaskPageDTO, UpdateTaskInputDTO } from '../generated/dto.ts'
import { request } from './http.ts'

export interface ListTasksParams {
  page?: number
  pageSize?: number
  mine?: boolean
  projectId?: number
  done?: boolean
}

export async function getTask(id: number): Promise<TaskDTO> {
  return request<TaskDTO>(`/api/tasks/${id}`)
}

export async function depositTask(id: number, input: DepositTaskInputDTO): Promise<TaskDTO> {
  return request<TaskDTO>(`/api/tasks/${id}/deposit`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export async function createTask(input: CreateTaskInputDTO): Promise<TaskDTO> {
  return request<TaskDTO>('/api/tasks', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export async function updateTask(id: number, input: UpdateTaskInputDTO): Promise<TaskDTO> {
  return request<TaskDTO>(`/api/tasks/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export async function listTasks(params: ListTasksParams = {}): Promise<TaskPageDTO> {
  const { page = 1, pageSize = 6, mine } = params
  const qs = new URLSearchParams({
    page: String(page),
    page_size: String(pageSize),
  })
  if (mine) {
    qs.set('mine', 'true')
  }
  if (params.projectId !== undefined) {
    qs.set('project_id', String(params.projectId))
  }
  if (params.done !== undefined) {
    qs.set('done', params.done ? 'true' : 'false')
  }
  return request<TaskPageDTO>(`/api/tasks?${qs.toString()}`)
}

export async function deleteTask(id: number): Promise<void> {
  await request<void>(`/api/tasks/${id}`, { method: 'DELETE' })
}
