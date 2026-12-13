export const STACK_SIZE = 64

export function plural(n: number, forms: [string, string, string]): string {
  const abs = Math.abs(n)
  const mod100 = abs % 100
  const mod10 = abs % 10
  if (mod100 >= 11 && mod100 <= 14) return forms[2]
  if (mod10 === 1) return forms[0]
  if (mod10 >= 2 && mod10 <= 4) return forms[1]
  return forms[2]
}

export function formatCount(n: number): string {
  const sign = n < 0 ? '-' : ''
  return sign + String(Math.abs(Math.trunc(n))).replace(/\B(?=(\d{3})+(?!\d))/g, ' ')
}

export function formatStacks(n: number): string {
  return `${formatCount(n)} ${plural(n, ['стак', 'стака', 'стаков'])}`
}

export function formatItems(n: number): string {
  return `${formatCount(n)} ${plural(n, ['предмет', 'предмета', 'предметов'])}`
}
