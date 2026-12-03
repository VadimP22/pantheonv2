import { useMutation, useQueryClient } from '@tanstack/react-query'
import type { AnnouncementDTO } from '../../../shared/generated/dto.ts'
import { createAnnouncement } from '../../../shared/api/announcements.ts'
import { createMarkdownFile } from '../../../shared/api/markdownFiles.ts'
import { announcementKeys } from '../../../shared/api/keys.ts'

/** Черновик формы создания объявления (markdown + объявление). */
export interface CreateAnnouncementDraftDTO {
  /** Заголовок объявления. */
  title: string
  /** Описание объявления (может быть пустым). */
  description: string
  /** Содержимое markdown-файла (может быть пустым). */
  content: string
}

/**
 * Мутация создания объявления: сначала создаётся markdown-файл,
 * затем объявление со ссылкой на него. Инвалидирует список объявлений.
 */
export function useCreateAnnouncement() {
  const queryClient = useQueryClient()
  return useMutation<AnnouncementDTO, Error, CreateAnnouncementDraftDTO>({
    mutationFn: async (draft) => {
      const file = await createMarkdownFile({ content: draft.content })
      return createAnnouncement({
        title: draft.title,
        description: draft.description,
        markdown_file_id: file.id,
      })
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: announcementKeys.all })
    },
  })
}
