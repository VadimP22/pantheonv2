import { useQuery } from '@tanstack/react-query'
import { getMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import { markdownFileKeys } from '../../../shared/api/keys.ts'

/**
 * Хук подгрузки содержимого markdown-файла объявления.
 * `enabled` управляет загрузкой: запрос уходит только когда true и id > 0.
 */
export function useAnnouncementMarkdown(id: number, enabled: boolean) {
  return useQuery({
    queryKey: markdownFileKeys.detail(id),
    queryFn: () => getMarkdownFile(id),
    enabled: enabled && id > 0,
  })
}
