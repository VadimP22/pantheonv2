import { STACK_SIZE, formatCount, formatItems, plural } from '../../../shared/lib/formatCount.ts'

const stackForms: [string, string, string] = ['стак', 'стака', 'стаков']

export function formatItemStacks(count: number): string {
  if (!Number.isFinite(count) || count < 0) return '—'
  if (count === 0) return formatItems(0)
  const stacks = Math.floor(count / STACK_SIZE)
  const remainder = count % STACK_SIZE
  if (stacks === 0) return formatItems(remainder)
  const stacksLabel = `${formatCount(stacks)} ${plural(stacks, stackForms)}`
  if (remainder === 0) return stacksLabel
  return `${stacksLabel} + ${formatItems(remainder)}`
}
