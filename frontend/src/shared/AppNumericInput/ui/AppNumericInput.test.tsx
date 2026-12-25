// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import AppNumericInput from './AppNumericInput.tsx'

afterEach(cleanup)

describe('AppNumericInput', () => {
  it('пробрасывает id, name, required и aria-атрибуты на нативный input', () => {
    render(
      <AppNumericInput
        id="item-count"
        name="item_count"
        required
        aria-label="Количество"
        aria-invalid="true"
        aria-describedby="count-error"
      />,
    )

    const input = screen.getByRole('spinbutton', { name: 'Количество' })
    expect(input).toHaveAttribute('id', 'item-count')
    expect(input).toHaveAttribute('name', 'item_count')
    expect(input).toBeRequired()
    expect(input).toHaveAttribute('aria-invalid', 'true')
    expect(input).toHaveAttribute('aria-describedby', 'count-error')
  })
})
