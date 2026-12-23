const MINUTE_MS = 60 * 1000
const HOUR_MS = 60 * MINUTE_MS
const DAY_MS = 24 * HOUR_MS

const dateFormatter = new Intl.DateTimeFormat('ru-RU', {
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
})

function pluralizeRu(n: number, forms: [one: string, few: string, many: string]): string {
  const abs = Math.abs(n) % 100
  const last = abs % 10
  if (abs > 10 && abs < 20) return forms[2]
  if (last > 1 && last < 5) return forms[1]
  if (last === 1) return forms[0]
  return forms[2]
}

export function formatUpdatedAt(iso: string): string {
  if (!iso) return ''
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return ''

  const diff = Date.now() - date.getTime()
  if (diff < HOUR_MS) return 'обновлено недавно'
  if (diff < DAY_MS) {
    const hours = Math.max(1, Math.floor(diff / HOUR_MS))
    return `изменено ${hours} ${pluralizeRu(hours, ['час', 'часа', 'часов'])} назад`
  }

  const formatted = dateFormatter.format(date)
  return `изменено ${formatted}`
}
