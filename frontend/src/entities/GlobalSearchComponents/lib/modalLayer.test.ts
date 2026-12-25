// @vitest-environment jsdom
import '@testing-library/jest-dom/vitest'
import { afterEach, describe, expect, it } from 'vitest'
import { acquireModalLayer } from './modalLayer.ts'

let createdElements: Element[] = []

function createElement(tag = 'div'): HTMLElement {
  const element = document.createElement(tag)
  createdElements.push(element)
  return element
}

function appendToBody(...elements: Element[]) {
  for (const element of elements) {
    document.body.append(element)
  }
}

afterEach(() => {
  for (const element of createdElements) {
    element.remove()
  }
  createdElements = []
  document.body.style.removeProperty('overflow')
  document.body.style.removeProperty('overflow-x')
  document.body.style.removeProperty('overflow-y')
})

describe('modalLayer', () => {
  it('восстанавливает отсутствовавшие и существовавшие атрибуты фона', () => {
    const root = createElement()
    const plain = createElement()
    const hidden = createElement()
    hidden.setAttribute('inert', '')
    hidden.setAttribute('aria-hidden', 'false')
    appendToBody(plain, hidden, root)

    const release = acquireModalLayer(root)

    expect(root).not.toHaveAttribute('inert')
    expect(root).not.toHaveAttribute('aria-hidden')
    expect(plain).toHaveAttribute('inert', '')
    expect(plain).toHaveAttribute('aria-hidden', 'true')
    expect(hidden).toHaveAttribute('inert', '')
    expect(hidden).toHaveAttribute('aria-hidden', 'true')

    release()

    expect(plain).not.toHaveAttribute('inert')
    expect(plain).not.toHaveAttribute('aria-hidden')
    expect(hidden).toHaveAttribute('inert', '')
    expect(hidden).toHaveAttribute('aria-hidden', 'false')
  })

  it('блокирует прокрутку при исходном important и точно восстанавливает стили', () => {
    const root = createElement()
    appendToBody(root)
    document.body.style.setProperty('overflow', 'auto', 'important')
    document.body.style.setProperty('overflow-x', 'scroll', 'important')
    const originalOverflow = document.body.style.getPropertyValue('overflow')
    const originalOverflowPriority = document.body.style.getPropertyPriority('overflow')
    const originalOverflowX = document.body.style.getPropertyValue('overflow-x')
    const originalOverflowXPriority = document.body.style.getPropertyPriority('overflow-x')
    const originalOverflowY = document.body.style.getPropertyValue('overflow-y')
    const originalOverflowYPriority = document.body.style.getPropertyPriority('overflow-y')

    const release = acquireModalLayer(root)

    expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')
    expect(document.body.style.getPropertyPriority('overflow')).toBe('important')

    release()

    expect(document.body.style.getPropertyValue('overflow')).toBe(originalOverflow)
    expect(document.body.style.getPropertyPriority('overflow')).toBe(
      originalOverflowPriority,
    )
    expect(document.body.style.getPropertyValue('overflow-x')).toBe(originalOverflowX)
    expect(document.body.style.getPropertyPriority('overflow-x')).toBe(
      originalOverflowXPriority,
    )
    expect(document.body.style.getPropertyValue('overflow-y')).toBe(originalOverflowY)
    expect(document.body.style.getPropertyPriority('overflow-y')).toBe(
      originalOverflowYPriority,
    )
  })

  it('идемпотентно освобождает слой при последовательных открытиях', () => {
    const root = createElement()
    const background = createElement()
    appendToBody(background, root)

    const releaseFirst = acquireModalLayer(root)
    releaseFirst()
    releaseFirst()
    expect(background).not.toHaveAttribute('inert')
    expect(document.body.style.getPropertyValue('overflow')).toBe('')

    const releaseSecond = acquireModalLayer(root)
    expect(background).toHaveAttribute('inert', '')
    expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')
    releaseSecond()
    expect(background).not.toHaveAttribute('inert')
    expect(document.body.style.getPropertyValue('overflow')).toBe('')
  })

  it('помечает освобождённый корень как фон при активном втором корне', () => {
    const rootA = createElement()
    const rootB = createElement()
    const background = createElement()
    appendToBody(background, rootA, rootB)
    document.body.style.setProperty('overflow', 'auto')

    const releaseA = acquireModalLayer(rootA)
    expect(background).toHaveAttribute('inert', '')
    expect(rootB).toHaveAttribute('inert', '')

    const releaseB = acquireModalLayer(rootB)
    expect(rootA).not.toHaveAttribute('inert')
    expect(rootB).not.toHaveAttribute('inert')
    expect(rootB).not.toHaveAttribute('aria-hidden')
    expect(background).toHaveAttribute('inert', '')
    expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')

    releaseA()
    expect(rootA).toHaveAttribute('inert', '')
    expect(rootA).toHaveAttribute('aria-hidden', 'true')
    expect(rootB).not.toHaveAttribute('inert')
    expect(rootB).not.toHaveAttribute('aria-hidden')
    expect(background).toHaveAttribute('inert', '')
    expect(background).toHaveAttribute('aria-hidden', 'true')
    expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')

    releaseB()
    expect(rootA).not.toHaveAttribute('inert')
    expect(rootA).not.toHaveAttribute('aria-hidden')
    expect(background).not.toHaveAttribute('inert')
    expect(background).not.toHaveAttribute('aria-hidden')
    expect(document.body.style.getPropertyValue('overflow')).toBe('auto')
  })

  it('возвращает исходные атрибуты элементу, прошедшему путь фон — корень — фон', () => {
    const rootA = createElement()
    const elementX = createElement()
    appendToBody(rootA, elementX)

    const releaseA = acquireModalLayer(rootA)
    expect(elementX).toHaveAttribute('inert', '')
    expect(elementX).toHaveAttribute('aria-hidden', 'true')

    const releaseX = acquireModalLayer(elementX)
    expect(elementX).not.toHaveAttribute('inert')
    expect(elementX).not.toHaveAttribute('aria-hidden')
    expect(rootA).not.toHaveAttribute('inert')
    expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')

    releaseX()
    expect(elementX).toHaveAttribute('inert', '')
    expect(elementX).toHaveAttribute('aria-hidden', 'true')
    expect(rootA).not.toHaveAttribute('inert')
    expect(document.body.style.getPropertyValue('overflow')).toBe('hidden')

    releaseA()
    expect(elementX).not.toHaveAttribute('inert')
    expect(elementX).not.toHaveAttribute('aria-hidden')
    expect(rootA).not.toHaveAttribute('inert')
    expect(document.body.style.getPropertyValue('overflow')).toBe('')
  })
})
