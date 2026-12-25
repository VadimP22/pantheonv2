// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AnnouncementForm from './AnnouncementForm.tsx'
import type { AnnouncementFormProps } from './AnnouncementForm.tsx'

function renderForm(overrides: Partial<AnnouncementFormProps> = {}) {
  const onSubmit = vi.fn()
  const props: AnnouncementFormProps = {
    formId: 'test-announcement-form',
    initialValues: { title: '', description: '', content: '' },
    errorMessage: null,
    onSubmit,
    ...overrides,
  }
  const view = render(
    <>
      <AnnouncementForm {...props} />
      <button type="submit" form={props.formId}>
        Отправить
      </button>
    </>,
  )
  return { ...view, onSubmit }
}

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

describe('AnnouncementForm', () => {
  it('связывает подписи с полями и требует title', () => {
    renderForm()

    const title = screen.getByLabelText('Название')
    const description = screen.getByLabelText('Описание')
    const content = screen.getByLabelText('Содержимое (markdown)')
    expect(title).toHaveAttribute('placeholder', 'Название')
    expect(description).toHaveAttribute('placeholder', 'Описание')
    expect(content).toHaveAttribute('placeholder', 'Текст в формате markdown')
    expect(title).toBeRequired()
    expect(description).not.toBeRequired()
    expect(content).not.toBeRequired()
  })

  it('показывает inline-ошибку для пустого и пробельного title без window.alert и фокусирует title', async () => {
    const alertSpy = vi.spyOn(window, 'alert').mockImplementation(() => {})
    const user = userEvent.setup()
    const { onSubmit } = renderForm()
    const title = screen.getByLabelText('Название')

    await user.click(screen.getByRole('button', { name: 'Отправить' }))

    const alert = screen.getByRole('alert')
    expect(alert).toHaveTextContent('Название объявления не может быть пустым')
    expect(title).toHaveAttribute('aria-invalid', 'true')
    expect(title).toHaveAttribute('aria-describedby', alert.id)
    expect(title).toHaveFocus()
    expect(onSubmit).not.toHaveBeenCalled()
    expect(alertSpy).not.toHaveBeenCalled()

    await user.type(title, '   ')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: 'Отправить' }))

    expect(screen.getByRole('alert')).toHaveTextContent(
      'Название объявления не может быть пустым',
    )
    expect(onSubmit).not.toHaveBeenCalled()
    expect(alertSpy).not.toHaveBeenCalled()
  })

  it('очищает ошибку title при вводе и отправляет обрезанные title/description с исходным content', async () => {
    const user = userEvent.setup()
    const { onSubmit } = renderForm()
    const title = screen.getByLabelText('Название')

    await user.click(screen.getByRole('button', { name: 'Отправить' }))
    expect(screen.getByRole('alert')).toBeInTheDocument()
    await user.type(title, '  Заголовок  ')
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
    await user.type(screen.getByLabelText('Описание'), '  Описание  ')
    await user.type(screen.getByLabelText('Содержимое (markdown)'), '  # Текст  ')
    await user.click(screen.getByRole('button', { name: 'Отправить' }))

    expect(onSubmit).toHaveBeenCalledWith({
      title: 'Заголовок',
      description: 'Описание',
      content: '  # Текст  ',
    })
  })

  it('показывает серверную ошибку с role=alert', () => {
    renderForm({ errorMessage: 'Ошибка: Не удалось сохранить' })

    expect(screen.getByRole('alert')).toHaveTextContent('Ошибка: Не удалось сохранить')
  })
})
