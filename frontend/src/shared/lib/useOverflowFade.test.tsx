// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import { act, cleanup, render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useOverflowFade } from './useOverflowFade.ts'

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

function defineElementWidths(
  element: HTMLElement,
  getScrollWidth: () => number,
  clientWidth: number,
) {
  Object.defineProperty(element, 'scrollWidth', {
    configurable: true,
    get: getScrollWidth,
  })
  Object.defineProperty(element, 'clientWidth', {
    configurable: true,
    get: () => clientWidth,
  })
}

function OverflowHarness({ dependency }: { dependency: string }) {
  const { ref, overflowing } = useOverflowFade<HTMLDivElement>(dependency)
  return (
    <div ref={ref} data-testid="target" data-overflowing={overflowing ? 'true' : 'false'}>
      {dependency}
    </div>
  )
}

beforeEach(() => {
  observers = []
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
})

afterEach(cleanup)

afterEach(() => {
  vi.unstubAllGlobals()
})

describe('useOverflowFade', () => {
  it('создаёт один observer и обновляет overflowing только при изменении ширины', () => {
    const { rerender, unmount } = render(<OverflowHarness dependency="first" />)

    const target = screen.getByTestId('target')
    let scrollWidth = 100
    defineElementWidths(target, () => scrollWidth, 100)

    expect(target).toHaveAttribute('data-overflowing', 'false')
    expect(observers).toHaveLength(1)
    expect(observers[0]?.elements).toEqual([target])

    scrollWidth = 150
    rerender(<OverflowHarness dependency="second" />)
    expect(target).toHaveAttribute('data-overflowing', 'true')
    expect(observers).toHaveLength(1)

    scrollWidth = 80
    const observer = observers[0]
    if (observer == null) throw new Error('Не создан ResizeObserver')
    act(() => {
      observer.callback([], observer)
    })
    expect(target).toHaveAttribute('data-overflowing', 'false')

    unmount()
    expect(observer.disconnected).toBe(true)
  })
})
