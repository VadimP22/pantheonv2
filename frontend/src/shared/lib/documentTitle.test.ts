// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import indexHtml from '../../../index.html?raw'
import {
  formatDocumentTitle,
  getRouteTitle,
  useDocumentTitle,
} from './documentTitle.ts'

afterEach(cleanup)

describe('getRouteTitle', () => {
  it.each([
    ['/', 'Обзор'],
    ['/projects', 'Проекты'],
    ['/projects/create', 'Создать проект'],
    ['/projects/42', 'Обзор проекта'],
    ['/projects/42/edit', 'Редактировать проект'],
    ['/stockpiles', 'Склады'],
    ['/stockpiles/create', 'Создание склада'],
    ['/stockpiles/7', 'Обзор склада'],
    ['/stockpiles/7/deposit', 'Внесение ресурса'],
    ['/stockpiles/7/deposit/minecraft:stone', 'Внесение ресурса'],
    ['/tasks', 'Задачи'],
    ['/tasks/create', 'Создать задачу'],
    ['/tasks/5', 'Обзор задачи'],
    ['/tasks/5/edit', 'Редактировать задачу'],
    ['/tasks/5/deposit', 'Внесение ресурса'],
    ['/announcements', 'Объявления'],
    ['/announcements/create', 'Создать объявление'],
    ['/Projects', 'Проекты'],
    ['/PROJECTS/42/EDIT', 'Редактировать проект'],
    ['/Tasks/Create', 'Создать задачу'],
    ['/StOcKpIlEs/7/DePoSiT', 'Внесение ресурса'],
    ['/Tasks/Create/', 'Создать задачу'],
    ['/projects//42/edit', 'Страница не найдена'],
    ['/unknown/path', 'Страница не найдена'],
    ['/projects/', 'Проекты'],
  ])('для %s возвращает %s', (pathname, expected) => {
    expect(getRouteTitle(pathname)).toBe(expected)
  })

  it('форматирует заголовок единообразно', () => {
    expect(formatDocumentTitle('Обзор')).toBe('Обзор — Pantheon')
    expect(formatDocumentTitle('')).toBe('Pantheon')
  })
})

describe('useDocumentTitle', () => {
  it('устанавливает заголовок и не сбрасывает его при размонтировании', () => {
    const { unmount } = renderHook(() => useDocumentTitle('Вход'))

    expect(document.title).toBe('Вход — Pantheon')
    unmount()
    expect(document.title).toBe('Вход — Pantheon')
  })
})

describe('index.html', () => {
  it('объявляет русский язык и базовый заголовок', () => {
    expect(indexHtml).toContain('<html lang="ru">')
    expect(indexHtml).toContain('<title>Pantheon — штаб вашего клана</title>')
    expect(indexHtml).not.toContain('<title>frontend</title>')
  })
})
