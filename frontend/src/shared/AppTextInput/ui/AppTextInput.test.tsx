// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import AppTextInput from './AppTextInput.tsx'

afterEach(cleanup)

describe('AppTextInput', () => {
  it('пробрасывает id, name, required и aria-атрибуты на нативный input', () => {
    render(
      <AppTextInput
        id="nickname"
        name="nickname"
        required
        aria-label="Никнейм"
        aria-invalid="true"
        aria-describedby="nickname-error"
      />,
    )

    const input = screen.getByRole('textbox', { name: 'Никнейм' })
    expect(input).toHaveAttribute('id', 'nickname')
    expect(input).toHaveAttribute('name', 'nickname')
    expect(input).toBeRequired()
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(input).toHaveAttribute('aria-describedby', 'nickname-error')
  })
})
