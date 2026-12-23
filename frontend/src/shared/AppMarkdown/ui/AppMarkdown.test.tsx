// @vitest-environment jsdom

import { act, type ReactElement } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, describe, expect, it } from 'vitest'
import AppMarkdownDefault, { AppMarkdown } from './AppMarkdown.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const mounted: Array<{ root: Root; container: HTMLDivElement }> = []

function mount(element: ReactElement): HTMLDivElement {
  const container = document.createElement('div')
  document.body.append(container)
  const root = createRoot(container)
  mounted.push({ root, container })
  act(() => {
    root.render(element)
  })
  return container
}

afterEach(() => {
  for (const { root, container } of mounted) {
    act(() => {
      root.unmount()
    })
    container.remove()
  }
  mounted.length = 0
})

describe('AppMarkdown', () => {
  it('рендерит заголовки, абзацы, списки, выделение, ссылки, код и цитаты', () => {
    const container = mount(
      <AppMarkdown
        content={[
          '# Заголовок',
          '',
          '## Подзаголовок',
          '',
          'Абзац с **жирным** и *курсивом* и [ссылкой](https://example.com).',
          '',
          '- первый',
          '- второй',
          '',
          '1. один',
          '2. два',
          '',
          'Инлайн `код` в строке.',
          '',
          '```',
          'const x = 1',
          '```',
          '',
          '> цитата',
        ].join('\n')}
      />,
    )

    expect(container.querySelector('h1')?.textContent).toBe('Заголовок')
    expect(container.querySelector('h2')?.textContent).toBe('Подзаголовок')
    expect(container.querySelector('strong')?.textContent).toBe('жирным')
    expect(container.querySelector('em')?.textContent).toBe('курсивом')
    const unorderedItems = container.querySelectorAll('ul li')
    expect(unorderedItems.length).toBe(2)
    expect(unorderedItems[0]?.textContent).toBe('первый')
    const orderedItems = container.querySelectorAll('ol li')
    expect(orderedItems.length).toBe(2)
    expect(orderedItems[1]?.textContent).toBe('два')
    const link = container.querySelector('a')
    expect(link?.getAttribute('href')).toBe('https://example.com')
    expect(link?.textContent).toBe('ссылкой')
    expect(container.querySelector('p code')?.textContent).toBe('код')
    expect(container.querySelector('pre code')?.textContent).toContain('const x = 1')
    expect(container.querySelector('blockquote')?.textContent).toContain('цитата')
  })

  it('не создаёт DOM-элементы и не исполняет сырой HTML', () => {
    ;(window as unknown as { __appMarkdownXss?: boolean }).__appMarkdownXss = false
    const container = mount(
      <AppMarkdown
        content={[
          'До',
          '',
          '<script>window.__appMarkdownXss = true</script>',
          '',
          '<img src="x" onerror="window.__appMarkdownXss = true">',
          '',
          '<b>не тег</b>',
          '',
          'После',
        ].join('\n')}
      />,
    )

    expect(container.querySelector('script')).toBeNull()
    expect(container.querySelector('img')).toBeNull()
    expect(container.querySelector('b')).toBeNull()
    expect((window as unknown as { __appMarkdownXss?: boolean }).__appMarkdownXss).toBe(false)
    expect(container.textContent).toContain('До')
    expect(container.textContent).toContain('После')
    delete (window as unknown as { __appMarkdownXss?: boolean }).__appMarkdownXss
  })

  it('применяет className к корневому контейнеру и экспортируется по умолчанию', () => {
    const container = mount(
      <AppMarkdownDefault content="Текст" className="custom-markdown" />,
    )
    expect(container.querySelector('.custom-markdown')?.textContent).toBe('Текст')
  })
})
