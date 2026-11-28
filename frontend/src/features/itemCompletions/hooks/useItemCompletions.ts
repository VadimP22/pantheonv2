import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts';
import { itemCompletionKeys } from '../../../shared/api/keys.ts';

/** Дефолтный лимит — 10. */
const DEFAULT_LIMIT = 10;
/** Верхняя граница лимита; зеркалит backend lib.MaxPageSize=100 (101 -> 400). */
const MAX_LIMIT = 100;

/** Хук автодополнения названий предметов по подстроке; limit передаётся и форвардится. Пустой/пробельный query -> запрос не уходит (backend вернул бы 400). keepPreviousData держит старый список при наборе, чтобы не мигало. */
export function useItemCompletions(query: string, limit: number = DEFAULT_LIMIT) {
  const trimmed = query.trim();
  const safeLimit = Math.min(Math.max(limit, 1), MAX_LIMIT);
  const params = { query: trimmed, limit: safeLimit };
  return useQuery({
    queryKey: itemCompletionKeys.list(params),
    queryFn: () => getItemCompletions(params),
    enabled: trimmed.length > 0,
    placeholderData: keepPreviousData,
  });
}
