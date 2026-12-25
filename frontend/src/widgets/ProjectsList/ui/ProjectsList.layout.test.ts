import { describe, expect, it } from 'vitest'
// @ts-expect-error node builtin is unavailable in browser types
import { readFileSync } from 'node:fs'

const gridCss = readFileSync(
  new URL('./ProjectsList.module.css', import.meta.url),
  'utf8',
)
const cardCss = readFileSync(
  new URL('../../../entities/ProjectComponents/ui/ProjectCard.module.css', import.meta.url),
  'utf8',
)

describe('адаптивная сетка проектов', () => {
  it('не использует фиксированные колонки и фиксированную ширину карточки', () => {
    expect(gridCss).toContain('repeat(auto-fill, minmax(min(100%, 280px), 1fr))')
    expect(gridCss).not.toContain('repeat(3, 360px)')
    expect(gridCss).not.toContain('repeat(2, 280px)')
    expect(cardCss).toMatch(/width:\s*100%/)
    expect(cardCss).toMatch(/min-width:\s*0/)
    expect(cardCss).not.toMatch(/width:\s*360px/)
  })
})
