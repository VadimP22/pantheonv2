// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router-dom'
import { afterEach, describe, expect, it } from 'vitest'
import type { ProjectDTO } from '../../../shared/generated/dto.ts'
import ProjectCard from './ProjectCard.tsx'

function makeProject(overrides: Partial<ProjectDTO>): ProjectDTO {
  return {
    id: 1,
    name: 'Проект',
    description: 'Описание',
    icon_id: 'minecraft:chest',
    priority: 1,
    task_count: 0,
    progress_percent: 0,
    updated_at: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

function renderCards(items: ProjectDTO[]) {
  return render(
    <MemoryRouter>
      {items.map((item) => (
        <ProjectCard key={item.id} item={item} />
      ))}
    </MemoryRouter>,
  )
}

afterEach(cleanup)

describe('ProjectCard', () => {
  it('склоняет количество задач по-русски', () => {
    renderCards([
      makeProject({ id: 1, name: 'Один', task_count: 1 }),
      makeProject({ id: 2, name: 'Два', task_count: 2 }),
      makeProject({ id: 3, name: 'Пять', task_count: 5 }),
      makeProject({ id: 4, name: 'Одиннадцать', task_count: 11 }),
      makeProject({ id: 5, name: 'Двадцать один', task_count: 21 }),
    ])

    expect(screen.getByText('1 задача')).toBeInTheDocument()
    expect(screen.getByText('2 задачи')).toBeInTheDocument()
    expect(screen.getByText('5 задач')).toBeInTheDocument()
    expect(screen.getByText('11 задач')).toBeInTheDocument()
    expect(screen.getByText('21 задача')).toBeInTheDocument()
  })

  it('даёт кнопкам открытия уникальные доступные имена с названием проекта', () => {
    renderCards([
      makeProject({ id: 1, name: 'Альфа' }),
      makeProject({ id: 2, name: 'Бета' }),
    ])

    const alphaButton = screen.getByRole('button', { name: 'Открыть проект «Альфа»' })
    const betaButton = screen.getByRole('button', { name: 'Открыть проект «Бета»' })
    expect(alphaButton).toHaveTextContent('Открыть')
    expect(betaButton).toHaveTextContent('Открыть')
  })
})
