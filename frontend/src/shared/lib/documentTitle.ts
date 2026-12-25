import { useEffect } from 'react'

export const APP_NAME = 'Pantheon'

export function formatDocumentTitle(title: string): string {
  return title ? `${title} — ${APP_NAME}` : APP_NAME
}

function normalizePathname(pathname: string): string {
  const lower = pathname.toLowerCase()
  if (lower.length <= 1) return lower || '/'
  const trimmed = lower.replace(/\/+$/, '')
  return trimmed || '/'
}

export function getRouteTitle(pathname: string): string {
  const normalized = normalizePathname(pathname)
  if (normalized === '/') return 'Обзор'
  if (normalized === '/projects') return 'Проекты'
  if (normalized === '/projects/create') return 'Создать проект'
  if (/^\/projects\/[^/]+\/edit$/.test(normalized)) return 'Редактировать проект'
  if (/^\/projects\/[^/]+$/.test(normalized)) return 'Обзор проекта'
  if (normalized === '/stockpiles') return 'Склады'
  if (normalized === '/stockpiles/create') return 'Создание склада'
  if (/^\/stockpiles\/[^/]+\/deposit\/[^/]+$/.test(normalized)) return 'Внесение ресурса'
  if (/^\/stockpiles\/[^/]+\/deposit$/.test(normalized)) return 'Внесение ресурса'
  if (/^\/stockpiles\/[^/]+$/.test(normalized)) return 'Обзор склада'
  if (normalized === '/tasks') return 'Задачи'
  if (normalized === '/tasks/create') return 'Создать задачу'
  if (/^\/tasks\/[^/]+\/edit$/.test(normalized)) return 'Редактировать задачу'
  if (/^\/tasks\/[^/]+\/deposit$/.test(normalized)) return 'Внесение ресурса'
  if (/^\/tasks\/[^/]+$/.test(normalized)) return 'Обзор задачи'
  if (normalized === '/announcements') return 'Объявления'
  if (normalized === '/announcements/create') return 'Создать объявление'
  return 'Страница не найдена'
}

export function useDocumentTitle(title: string): void {
  useEffect(() => {
    document.title = formatDocumentTitle(title)
  }, [title])
}
