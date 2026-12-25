// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import AppTextArea from './AppTextArea.tsx'

afterEach(cleanup)

describe('AppTextArea', () => {
  it('пробрасывает id, name, required и aria-атрибуты на нативный textarea', () => {
    render(
      <AppTextArea
        id="description"
        name="description"
        required
        aria-label="Описание"
        aria-invalid="true"
        aria-describedby="description-error"
      />,
    )

    const area = screen.getByRole('textbox', { name: 'Описание' })
    expect(area).toHaveAttribute('id', 'description')
    expect(area).toHaveAttribute('name', 'description')
    expect(area).toBeRequired()
    expect(area).toHaveAttribute('aria-invalid', 'true')
    expect(area).toHaveAttribute('aria-describedby', 'description-error')
  })
})
