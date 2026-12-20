import type { GlobalSearchRequestDTO, GlobalSearchResponseDTO } from '../generated/dto.ts'
import { request } from './http.ts'

export async function searchGlobal(
  input: GlobalSearchRequestDTO,
): Promise<GlobalSearchResponseDTO> {
  return request<GlobalSearchResponseDTO>('/api/globalsearch', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(input),
  })
}
