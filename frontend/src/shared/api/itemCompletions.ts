import type { ItemCompletionDTO } from '../generated/dto.ts';
import { request } from './http.ts';

/** Поиск совпадений названий предметов (substring) для автодополнения. */
export interface ItemCompletionsParams {
  /** поисковая подстрока; пустая строка на сервер не уходит (hook отсекает) */
  query: string;
  /** 1..100, валидируется сервером; wrapper передаёт как есть */
  limit: number;
}

/** POST /api/itemcompletions — возвращает канонические item_id в порядке ранжирования. */
export async function getItemCompletions(params: ItemCompletionsParams): Promise<ItemCompletionDTO> {
  return request<ItemCompletionDTO>('/api/itemcompletions', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(params),
  });
}
