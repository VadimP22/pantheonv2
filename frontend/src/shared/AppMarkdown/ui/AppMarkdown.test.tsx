// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import AppMarkdownDefault, { AppMarkdown } from './AppMarkdown.tsx'

describe('AppMarkdown', () => {
  it('рендерит заголовки, абзацы, списки, выделение, ссылки, код и цитаты', () => {
    render(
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

    expect(screen.getByRole('heading', { level: 1, name: 'Заголовок' })).toBeInTheDocument()
    expect(screen.getByRole('heading', { level: 2, name: 'Подзаголовок' })).toBeInTheDocument()
    expect(screen.getByText('жирным').tagName).toBe('STRONG')
    expect(screen.getByText('курсивом').tagName).toBe('EM')
    const lists = screen.getAllByRole('list')
    expect(lists).toHaveLength(2)
    expect(lists[0]?.tagName).toBe('UL')
    expect(lists[1]?.tagName).toBe('OL')
    const listItems = screen.getAllByRole('listitem')
    expect(listItems.map((item) => item.textContent)).toEqual(['первый', 'второй', 'один', 'два'])
    const link = screen.getByRole('link', { name: 'ссылкой' })
    expect(link).toHaveAttribute('href', 'https://example.com')
    const inlineCode = screen.getByText('код')
    expect(inlineCode.tagName).toBe('CODE')
    expect(inlineCode.closest('pre')).toBeNull()
    const codeBlock = screen.getByText(/const x = 1/)
    expect(codeBlock.tagName).toBe('CODE')
    expect(codeBlock.closest('pre')).not.toBeNull()
    const quote = screen.getByText('цитата')
    expect(quote.closest('blockquote')).not.toBeNull()
  })

  it('не создаёт DOM-элементы и не исполняет сырой HTML', () => {
    const xssWindow = window as unknown as { __appMarkdownXss?: boolean }
    xssWindow.__appMarkdownXss = false
    const { container } = render(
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
    expect(xssWindow.__appMarkdownXss).toBe(false)
    expect(screen.getByText('До')).toBeInTheDocument()
    expect(screen.getByText('После')).toBeInTheDocument()
    delete xssWindow.__appMarkdownXss
  })

  it('применяет className к корневому контейнеру и экспортируется по умолчанию', () => {
    const { container } = render(
      <AppMarkdownDefault content="Текст" className="custom-markdown" />,
    )
    const root = container.querySelector('.custom-markdown')
    expect(root).not.toBeNull()
    expect(root).toHaveTextContent('Текст')
  })
})
