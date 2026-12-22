import { useQuery } from '@tanstack/react-query'
import { taskKeys } from '../../../shared/api/keys.ts'
import { listTasks } from '../../../shared/api/tasks.ts'
import type { TaskDTO } from '../../../shared/generated/dto.ts'

const PAGE_SIZE = 100

async function fetchAllTasks(): Promise<TaskDTO[]> {
  const first = await listTasks({ page: 1, pageSize: PAGE_SIZE })
  const items = [...first.items]
  let page = 1
  let totalPages = first.total_pages
  while (page < totalPages) {
    page += 1
    const next = await listTasks({ page, pageSize: PAGE_SIZE })
    if (next.items.length === 0) {
      break
    }
    items.push(...next.items)
    totalPages = next.total_pages
  }
  return items
}

export function useAllTasks(id: number) {
  return useQuery({
    queryKey: taskKeys.allPages(),
    queryFn: fetchAllTasks,
    enabled: Number.isFinite(id) && id > 0,
  })
}
