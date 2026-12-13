import { useQuery } from '@tanstack/react-query'
import { getMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import { markdownFileKeys } from '../../../shared/api/keys.ts'

export function useAnnouncementMarkdown(id: number, enabled: boolean) {
  return useQuery({
    queryKey: markdownFileKeys.detail(id),
    queryFn: () => getMarkdownFile(id),
    enabled: enabled && id > 0,
  })
}
