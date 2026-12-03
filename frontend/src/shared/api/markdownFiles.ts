// Модуль fetch-обёрток для HTTP API markdown-файлов.
import type {
  CreateMarkdownFileInputDTO,
  MarkdownFileDTO,
  UpdateMarkdownFileInputDTO,
} from '../generated/dto.ts'
import { request } from './http.ts'

/**
 * Возвращает markdown-файл по идентификатору.
 * GET /api/markdownfiles/{id}
 */
export async function getMarkdownFile(id: number): Promise<MarkdownFileDTO> {
  return request<MarkdownFileDTO>(`/api/markdownfiles/${id}`)
}

/**
 * Создаёт markdown-файл.
 * POST /api/markdownfiles
 */
export async function createMarkdownFile(
  input: CreateMarkdownFileInputDTO,
): Promise<MarkdownFileDTO> {
  return request<MarkdownFileDTO>('/api/markdownfiles', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}

/**
 * Обновляет markdown-файл по идентификатору.
 * PUT /api/markdownfiles/{id}
 */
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
