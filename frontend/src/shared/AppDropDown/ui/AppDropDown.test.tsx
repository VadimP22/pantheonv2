// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { cleanup, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import AppDropDown from './AppDropDown.tsx'

afterEach(cleanup)

describe('AppDropDown', () => {
  it('связывает label с select по переданному id и пробрасывает атрибуты', () => {
    render(
      <AppDropDown
        label="Приоритет"
        id="priority"
        name="priority"
        required
        aria-invalid="true"
        aria-describedby="priority-error"
        defaultValue="1"
      >
        <option value="1">Низкий</option>
        <option value="2">Высокий</option>
      </AppDropDown>,
    )

    const select = screen.getByLabelText('Приоритет')
    expect(select).toHaveAttribute('id', 'priority')
    expect(select).toHaveAttribute('name', 'priority')
    expect(select).toBeRequired()
    expect(select).toHaveAttribute('aria-invalid', 'true')
    expect(select).toHaveAttribute('aria-describedby', 'priority-error')
  })

  it('генерирует id и связывает label, если id не передан', () => {
    render(
      <AppDropDown label="Статус" defaultValue="open">
        <option value="open">Открыт</option>
      </AppDropDown>,
    )

    const select = screen.getByLabelText('Статус')
    expect(select.id).not.toBe('')
    expect(select).toHaveAttribute('id', select.id)
  })

  it('пробрасывает onChange', () => {
    const onChange = vi.fn()
    render(
      <AppDropDown label="Приоритет" defaultValue="1" onChange={onChange}>
        <option value="1">Низкий</option>
        <option value="2">Высокий</option>
      </AppDropDown>,
    )

    fireEvent.change(screen.getByLabelText('Приоритет'), { target: { value: '2' } })
    expect(onChange).toHaveBeenCalledTimes(1)
  })
})
