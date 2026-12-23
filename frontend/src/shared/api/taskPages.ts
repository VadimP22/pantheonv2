import type { TaskDTO, TaskPageDTO } from '../generated/dto.ts'
import type { ListTasksParams } from './tasks.ts'
import { listTasks } from './tasks.ts'

const PAGE_SIZE = 100

export async function fetchAllTasks(
  loadPage: (params: ListTasksParams) => Promise<TaskPageDTO> = listTasks,
): Promise<TaskDTO[]> {
  const first = await loadPage({ page: 1, pageSize: PAGE_SIZE })
  if (first.items.length === 0) {
    return []
  }
  const pages = new Map<number, TaskPageDTO>([[1, first]])
  let requestedThrough = 1
  let totalPages = first.total_pages
  while (requestedThrough < totalPages) {
    const numbers: number[] = []
    for (let page = requestedThrough + 1; page <= totalPages; page += 1) {
      numbers.push(page)
    }
    const results = await Promise.all(
      numbers.map((page) => loadPage({ page, pageSize: PAGE_SIZE })),
    )
    let nextTotalPages = totalPages
    results.forEach((result, index) => {
      const page = numbers[index]
      if (page == null) return
      pages.set(page, result)
      if (result.total_pages > nextTotalPages) {
        nextTotalPages = result.total_pages
      }
    })
    requestedThrough = numbers[numbers.length - 1] ?? requestedThrough
    totalPages = nextTotalPages
  }
  const items: TaskDTO[] = []
  for (let page = 1; page <= requestedThrough; page += 1) {
    const result = pages.get(page)
    if (result == null || result.items.length === 0) {
      break
    }
    items.push(...result.items)
  }
  return items
}
