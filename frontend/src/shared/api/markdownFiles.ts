import type {
  CreateMarkdownFileInputDTO,
  MarkdownFileDTO,
  UpdateMarkdownFileInputDTO,
} from '../generated/dto.ts'
import { request } from './http.ts'

export async function getMarkdownFile(id: number): Promise<MarkdownFileDTO> {
  return request<MarkdownFileDTO>(`/api/markdownfiles/${id}`)
}

export async function createMarkdownFile(
  input: CreateMarkdownFileInputDTO,
): Promise<MarkdownFileDTO> {
  return request<MarkdownFileDTO>('/api/markdownfiles', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

export async function updateMarkdownFile(
  id: number,
  input: UpdateMarkdownFileInputDTO,
): Promise<MarkdownFileDTO> {
  return request<MarkdownFileDTO>(`/api/markdownfiles/${id}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}
