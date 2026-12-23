// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import type { IconDefinition } from '@imumd/mcicons/svg'
import { act, cleanup, renderHook } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useMinecraftIcon } from './useMinecraftIcon.ts'

const mocks = vi.hoisted(() => ({
  getLoadedMinecraftIcon: vi.fn(),
  loadMinecraftIcon: vi.fn(),
}))

vi.mock('../lib/minecraftIconMap.ts', () => ({
  getLoadedMinecraftIcon: mocks.getLoadedMinecraftIcon,
  loadMinecraftIcon: mocks.loadMinecraftIcon,
}))

function makeIcon(id: string): IconDefinition {
  return { id } as unknown as IconDefinition
}

function deferred<T>() {
  let resolve!: (value: T) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

beforeEach(() => {
  mocks.getLoadedMinecraftIcon.mockReset()
  mocks.loadMinecraftIcon.mockReset()
  mocks.getLoadedMinecraftIcon.mockReturnValue(undefined)
})

afterEach(cleanup)

describe('useMinecraftIcon', () => {
  it('возвращает закэшированную иконку синхронно и не запускает загрузку', () => {
    const icon = makeIcon('cached')
    mocks.getLoadedMinecraftIcon.mockImplementation((name: string) =>
      name === 'cached' ? icon : undefined,
    )

    const { result } = renderHook(() => useMinecraftIcon('cached'))

    expect(result.current).toBe(icon)
    expect(mocks.loadMinecraftIcon).not.toHaveBeenCalled()
  })

  it('показывает placeholder до разрешения и иконку после', async () => {
    const request = deferred<IconDefinition>()
    mocks.loadMinecraftIcon.mockReturnValue(request.promise)

    const { result } = renderHook(() => useMinecraftIcon('async'))
    expect(result.current).toBeUndefined()

    const icon = makeIcon('async')
    await act(async () => {
      request.resolve(icon)
      await request.promise
    })

    expect(result.current).toBe(icon)
  })

  it('оставляет placeholder при ошибке загрузки без unhandled rejection', async () => {
    const request = deferred<IconDefinition>()
    mocks.loadMinecraftIcon.mockReturnValue(request.promise)

    const { result } = renderHook(() => useMinecraftIcon('failed'))
    expect(result.current).toBeUndefined()

    await act(async () => {
      request.reject(new Error('boom'))
      await Promise.resolve()
    })

    expect(result.current).toBeUndefined()
  })

  it('игнорирует устаревший результат после смены имени', async () => {
    const first = deferred<IconDefinition>()
    const second = deferred<IconDefinition>()
    mocks.loadMinecraftIcon
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise)

    const { result, rerender } = renderHook(({ name }) => useMinecraftIcon(name), {
      initialProps: { name: 'first' },
    })
    rerender({ name: 'second' })

    const secondIcon = makeIcon('second')
    await act(async () => {
      second.resolve(secondIcon)
      await second.promise
    })
    expect(result.current).toBe(secondIcon)

    const firstIcon = makeIcon('first')
    await act(async () => {
      first.resolve(firstIcon)
      await first.promise
    })
    expect(result.current).toBe(secondIcon)
  })

  it('не обновляет состояние после размонтирования', async () => {
    const request = deferred<IconDefinition>()
    mocks.loadMinecraftIcon.mockReturnValue(request.promise)
    let renders = 0

    const { unmount } = renderHook(() => {
      renders += 1
      return useMinecraftIcon('unmount')
    })
    const rendersBeforeResolve = renders

    unmount()
    await act(async () => {
      request.resolve(makeIcon('unmount'))
      await request.promise
    })

    expect(renders).toBe(rendersBeforeResolve)
  })

  it('отображает barrier после эффекта для неизвестного имени', async () => {
    const fallback = makeIcon('barrier')
    const promise = Promise.resolve(fallback)
    mocks.loadMinecraftIcon.mockReturnValue(promise)

    const { result } = renderHook(() => useMinecraftIcon('unknown'))
    expect(result.current).toBeUndefined()

    await act(async () => {
      await promise
    })

    expect(result.current).toBe(fallback)
  })
})
