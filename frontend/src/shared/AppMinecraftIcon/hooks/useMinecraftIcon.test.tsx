// @vitest-environment jsdom

import type { IconDefinition } from '@imumd/mcicons/svg'
import { act } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useMinecraftIcon } from './useMinecraftIcon.ts'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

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

interface ProbeProps {
  name: string
  onValue: (value: IconDefinition | undefined) => void
}

function Probe({ name, onValue }: ProbeProps) {
  const icon = useMinecraftIcon(name)
  onValue(icon)
  return <span>{icon ? 'icon' : 'placeholder'}</span>
}

let container: HTMLDivElement
let root: Root | undefined

beforeEach(() => {
  mocks.getLoadedMinecraftIcon.mockReset()
  mocks.loadMinecraftIcon.mockReset()
  mocks.getLoadedMinecraftIcon.mockReturnValue(undefined)
  container = document.createElement('div')
  document.body.appendChild(container)
  root = createRoot(container)
})

afterEach(() => {
  if (root) {
    act(() => root?.unmount())
    root = undefined
  }
  container.remove()
})

describe('useMinecraftIcon', () => {
  it('возвращает закэшированную иконку синхронно и не запускает загрузку', () => {
    const icon = makeIcon('cached')
    mocks.getLoadedMinecraftIcon.mockImplementation((name: string) =>
      name === 'cached' ? icon : undefined,
    )
    let latest: IconDefinition | undefined

    act(() => {
      root?.render(<Probe name="cached" onValue={(value) => (latest = value)} />)
    })

    expect(latest).toBe(icon)
    expect(container.textContent).toBe('icon')
    expect(mocks.loadMinecraftIcon).not.toHaveBeenCalled()
  })

  it('показывает placeholder до разрешения и иконку после', async () => {
    const request = deferred<IconDefinition>()
    mocks.loadMinecraftIcon.mockReturnValue(request.promise)
    let latest: IconDefinition | undefined

    act(() => {
      root?.render(<Probe name="async" onValue={(value) => (latest = value)} />)
    })
    expect(latest).toBeUndefined()
    expect(container.textContent).toBe('placeholder')

    const icon = makeIcon('async')
    await act(async () => {
      request.resolve(icon)
      await request.promise
    })

    expect(latest).toBe(icon)
    expect(container.textContent).toBe('icon')
  })

  it('оставляет placeholder при ошибке загрузки без unhandled rejection', async () => {
    const request = deferred<IconDefinition>()
    mocks.loadMinecraftIcon.mockReturnValue(request.promise)
    let latest: IconDefinition | undefined

    act(() => {
      root?.render(<Probe name="failed" onValue={(value) => (latest = value)} />)
    })
    expect(container.textContent).toBe('placeholder')

    await act(async () => {
      request.reject(new Error('boom'))
      await Promise.resolve()
    })

    expect(latest).toBeUndefined()
    expect(container.textContent).toBe('placeholder')
  })

  it('игнорирует устаревший результат после смены имени', async () => {
    const first = deferred<IconDefinition>()
    const second = deferred<IconDefinition>()
    mocks.loadMinecraftIcon
      .mockReturnValueOnce(first.promise)
      .mockReturnValueOnce(second.promise)
    let latest: IconDefinition | undefined

    act(() => {
      root?.render(<Probe name="first" onValue={(value) => (latest = value)} />)
    })
    act(() => {
      root?.render(<Probe name="second" onValue={(value) => (latest = value)} />)
    })

    const secondIcon = makeIcon('second')
    await act(async () => {
      second.resolve(secondIcon)
      await second.promise
    })
    expect(latest).toBe(secondIcon)

    const firstIcon = makeIcon('first')
    await act(async () => {
      first.resolve(firstIcon)
      await first.promise
    })

    expect(latest).toBe(secondIcon)
    expect(container.textContent).toBe('icon')
  })

  it('не обновляет состояние после размонтирования', async () => {
    const request = deferred<IconDefinition>()
    mocks.loadMinecraftIcon.mockReturnValue(request.promise)
    let renders = 0

    act(() => {
      root?.render(
        <Probe
          name="unmount"
          onValue={() => {
            renders += 1
          }}
        />,
      )
    })
    const rendersBeforeResolve = renders

    act(() => {
      root?.unmount()
      root = undefined
    })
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
    let latest: IconDefinition | undefined

    act(() => {
      root?.render(<Probe name="unknown" onValue={(value) => (latest = value)} />)
    })
    expect(latest).toBeUndefined()

    await act(async () => {
      await promise
    })

    expect(latest).toBe(fallback)
    expect(container.textContent).toBe('icon')
  })
})
