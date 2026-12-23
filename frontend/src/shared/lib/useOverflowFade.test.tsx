// @vitest-environment jsdom

import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useOverflowFade } from './useOverflowFade.ts'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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

function OverflowHarness({ dependency }: { dependency: string }) {
  const { ref, overflowing } = useOverflowFade<HTMLDivElement>(dependency)
  return (
    <div ref={ref} data-testid="target" data-overflowing={overflowing ? 'true' : 'false'}>
      {dependency}
    </div>
  )
}

let mountedRoot: Root | undefined
let mountedContainer: HTMLDivElement | undefined

beforeEach(() => {
  observers = []
  vi.stubGlobal('ResizeObserver', ResizeObserverStub)
})

afterEach(() => {
  if (mountedRoot != null) {
    act(() => {
      mountedRoot?.unmount()
    })
  }
  mountedContainer?.remove()
  mountedRoot = undefined
  mountedContainer = undefined
  vi.unstubAllGlobals()
})

describe('useOverflowFade', () => {
  it('создаёт один observer и обновляет overflowing только при изменении ширины', () => {
    const container = document.createElement('div')
    document.body.append(container)
    const root = createRoot(container)
    mountedRoot = root
    mountedContainer = container

    act(() => {
      root.render(<OverflowHarness dependency="first" />)
    })

    const target = container.querySelector<HTMLDivElement>('[data-testid="target"]')
    if (target == null) throw new Error('Не найден тестовый элемент')

    let scrollWidth = 100
    const clientWidth = 100
    Object.defineProperty(target, 'scrollWidth', {
      configurable: true,
      get: () => scrollWidth,
    })
    Object.defineProperty(target, 'clientWidth', {
      configurable: true,
      get: () => clientWidth,
    })

    expect(target.getAttribute('data-overflowing')).toBe('false')
    expect(observers).toHaveLength(1)
    expect(observers[0]?.elements).toEqual([target])

    scrollWidth = 150
    act(() => {
      root.render(<OverflowHarness dependency="second" />)
    })
    expect(target.getAttribute('data-overflowing')).toBe('true')
    expect(observers).toHaveLength(1)

    scrollWidth = 80
    const observer = observers[0]
    if (observer == null) throw new Error('Не создан ResizeObserver')
    act(() => {
      observer.callback([], observer)
    })
    expect(target.getAttribute('data-overflowing')).toBe('false')

    act(() => {
      root.unmount()
    })
    mountedRoot = undefined
    expect(observer.disconnected).toBe(true)

    container.remove()
    mountedContainer = undefined
  })
})
