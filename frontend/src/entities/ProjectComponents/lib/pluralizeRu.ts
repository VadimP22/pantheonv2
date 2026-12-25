export function pluralizeRu(n: number, forms: readonly [string, string, string]): string {
  const abs = Math.abs(n) % 100
  const last = abs % 10
  if (abs > 10 && abs < 20) return forms[2]
  if (last > 1 && last < 5) return forms[1]
  if (last === 1) return forms[0]
  return forms[2]
}

export function formatTaskCount(count: number): string {
  if (!Number.isFinite(count)) return '—'
  return `${count} ${pluralizeRu(count, ['задача', 'задачи', 'задач'])}`
}
