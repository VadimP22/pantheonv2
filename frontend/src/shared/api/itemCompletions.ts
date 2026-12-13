import type { ItemCompletionDTO } from '../generated/dto.ts';
import { request } from './http.ts';

export interface ItemCompletionsParams {
  query: string;
  limit: number;
}

export async function getItemCompletions(params: ItemCompletionsParams): Promise<ItemCompletionDTO> {
  return request<ItemCompletionDTO>('/api/itemcompletions', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(params),
  });
}
