// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import AppOverflowTitle from './AppOverflowTitle.tsx'

let observers: ResizeObserverStub[] = []

class ResizeObserverStub {
  callback: ResizeObserverCallback
  elements: Element[] = []
  disconnected = false

  constructor(callback: ResizeObserverCallback) {
    this.callback = callback
    observers.push(this)
  }

  observe(element: Element) {
    this.elements.push(element)
  }

  unobserve(element: Element) {
    this.elements = this.elements.filter((item) => item !== element)
  }

  disconnect() {
    this.disconnected = true
    this.elements = []
  }
}

function defineElementWidths(element: HTMLElement, getScrollWidth: () => number, clientWidth: number) {
  Object.defineProperty(element, 'scrollWidth', {
    configurable: true,
    get: getScrollWidth,
  })
  Object.defineProperty(element, 'clientWidth', {
    configurable: true,
    get: () => clientWidth,
  })
}

beforeEach(() => {
  observers = []
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
})

afterEach(cleanup)

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('AppOverflowTitle', () => {
  it('не выставляет title без переполнения и выставляет его при переполнении', () => {
    render(<AppOverflowTitle>Длинный заголовок</AppOverflowTitle>)
    const wrapper = screen.getByRole('heading', { name: 'Длинный заголовок' }).parentElement
    if (wrapper == null) throw new Error('Не найдена обёртка заголовка')
    let scrollWidth = 100
    defineElementWidths(wrapper, () => scrollWidth, 100)

    expect(wrapper).not.toHaveAttribute('title')

    const observer = observers[0]
    if (observer == null) throw new Error('Не создан ResizeObserver')
    scrollWidth = 200
    act(() => {
      observer.callback([], observer)
    })

    expect(wrapper).toHaveAttribute('title', 'Длинный заголовок')
  })

  it('не выставляет title при переполнении для нестрокового содержимого', () => {
    render(
      <AppOverflowTitle>
        <span>Вложенный текст</span>
      </AppOverflowTitle>,
    )
    const wrapper = screen.getByText('Вложенный текст').closest('div')
    if (wrapper == null) throw new Error('Не найдена обёртка заголовка')
    let scrollWidth = 100
    defineElementWidths(wrapper, () => scrollWidth, 100)

    const observer = observers[0]
    if (observer == null) throw new Error('Не создан ResizeObserver')
    scrollWidth = 200
    act(() => {
      observer.callback([], observer)
    })

    expect(wrapper).not.toHaveAttribute('title')
  })

  it('не выставляет title при переполнении для строки из пробелов', () => {
    render(<AppOverflowTitle>{'   '}</AppOverflowTitle>)
    const wrapper = screen.getByRole('heading').parentElement
    if (wrapper == null) throw new Error('Не найдена обёртка заголовка')
    let scrollWidth = 100
    defineElementWidths(wrapper, () => scrollWidth, 100)

    const observer = observers[0]
    if (observer == null) throw new Error('Не создан ResizeObserver')
    scrollWidth = 200
    act(() => {
      observer.callback([], observer)
    })

    expect(wrapper).not.toHaveAttribute('title')
  })
})
