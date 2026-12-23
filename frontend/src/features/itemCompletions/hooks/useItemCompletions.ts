import { keepPreviousData, useQuery } from '@tanstack/react-query';
import { getItemCompletions } from '../../../shared/api/itemCompletions.ts';
import { itemCompletionKeys } from '../../../shared/api/keys.ts';

const DEFAULT_LIMIT = 10;
const MAX_LIMIT = 100;

export function useItemCompletions(query: string, limit: number = DEFAULT_LIMIT) {
  const trimmed = query.trim();
  const safeLimit = Math.min(Math.max(limit, 1), MAX_LIMIT);
  const params = { query: trimmed, limit: safeLimit };
  return useQuery({
    queryKey: itemCompletionKeys.list(params),
    queryFn: () => getItemCompletions(params),
    enabled: trimmed.length > 0,
    placeholderData: keepPreviousData,
    staleTime: 0,
  });
}
