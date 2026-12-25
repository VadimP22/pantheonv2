import { useQuery } from '@tanstack/react-query'
import { searchGlobal } from '../../../shared/api/globalSearch.ts'
import { globalSearchKeys } from '../../../shared/api/keys.ts'
import { listProjects } from '../../../shared/api/projects.ts'
import type {
  GlobalSearchRequestDTO,
  GlobalSearchResponseDTO,
  GlobalSearchResultDTO,
  ProjectDTO,
} from '../../../shared/generated/dto.ts'

const PROJECT_CATEGORIES: string[] = ['projects']
const PAGE_SIZE = 100
const PICKER_LIST_KEY = ['projects', 'list', 'picker'] as const

function priorityLabel(priority: number): string {
  if (priority === 1) return 'Низкий'
  if (priority === 2) return 'Средний'
  if (priority === 3) return 'Высокий'
  return ''
}

function toSearchResult(project: ProjectDTO): GlobalSearchResultDTO {
  return {
    id: String(project.id),
    kind: 'project',
    glyph: project.icon_id,
    title: project.name,
    description: project.description,
    badge: priorityLabel(project.priority),
  }
}

async function fetchAllProjects(): Promise<GlobalSearchResultDTO[]> {
  const first = await listProjects({ page: 1, pageSize: PAGE_SIZE })
  const remainingPages =
    first.total_pages > 1
      ? await Promise.all(
          Array.from({ length: first.total_pages - 1 }, (_, index) =>
            listProjects({ page: index + 2, pageSize: PAGE_SIZE }),
          ),
        )
      : []
  return [first, ...remainingPages].flatMap((page) => page.items).map(toSearchResult)
}

export function useProjectSuggestions(query: string, active = true) {
  const trimmed = query.trim()
  const isSearch = trimmed.length > 0
  const params: GlobalSearchRequestDTO = {
    query: trimmed,
    categories: PROJECT_CATEGORIES,
  }
  return useQuery({
    queryKey: isSearch ? globalSearchKeys.search(params) : PICKER_LIST_KEY,
    queryFn: async (): Promise<GlobalSearchResponseDTO> => {
      if (isSearch) {
        return searchGlobal(params)
      }
      const results = await fetchAllProjects()
      return {
        sections: [{ id: 'projects', title: 'Проекты', results }],
      }
    },
    enabled: active,
    staleTime: 0,
  })
}
