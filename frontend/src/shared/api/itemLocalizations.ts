import type { ItemLocalizationDTO } from '../generated/dto.ts'
import { request } from './http.ts'

export async function getItemLocalization(
  lang: string,
  itemId: string,
): Promise<ItemLocalizationDTO> {
  return request<ItemLocalizationDTO>(
    `/api/loc/${encodeURIComponent(lang)}/${encodeURIComponent(itemId)}`,
  )
}
