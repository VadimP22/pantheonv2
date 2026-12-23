// @vitest-environment jsdom

import type { SVGProps } from 'react'
import { act, type ReactElement } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { Icon } from '@imumd/mcicons/react'
import barrier from '@imumd/mcicons/definitions/barrier'
import diamond from '@imumd/mcicons/definitions/diamond'
import { afterEach, describe, expect, it } from 'vitest'
import { loadMinecraftIcon } from '../lib/minecraftIconMap.ts'
import { AppMinecraftIcon } from './AppMinecraftIcon.tsx'

;(globalThis as unknown as { IS_REACT_ACT_ENVIRONMENT: boolean }).IS_REACT_ACT_ENVIRONMENT = true

const mounted: Array<{ root: Root; container: HTMLDivElement }> = []

function mount(element: ReactElement): HTMLDivElement {
  const container = document.createElement('div')
  const root = createRoot(container)
  document.body.appendChild(container)
  mounted.push({ root, container })
  act(() => {
    root.render(element)
  })
  return container
}

afterEach(() => {
  for (const { root, container } of mounted) {
    act(() => {
      root.unmount()
    })
    container.remove()
  }
  mounted.length = 0
})

describe('AppMinecraftIcon', () => {
  it('показывает placeholder, затем инлайн SVG, совпадающий с прямым Icon', async () => {
    const svgProps: SVGProps<SVGSVGElement> = {
      className: 'custom-icon',
      'aria-label': 'Алмаз',
      style: { opacity: 0.5 },
    }
    const container = mount(
      <AppMinecraftIcon name="diamond" size={32} title="Алмаз" svgProps={svgProps} />,
    )

    const placeholder = container.querySelector('span')
    expect(placeholder).not.toBeNull()
    expect(placeholder?.getAttribute('aria-hidden')).toBe('true')
    expect(placeholder?.style.display).toBe('inline-block')
    expect(placeholder?.style.width).toBe('32px')
    expect(placeholder?.style.height).toBe('32px')
    expect(container.querySelector('svg')).toBeNull()
    expect(container.querySelector('img')).toBeNull()

    await act(async () => {
      await loadMinecraftIcon('diamond')
      await Promise.resolve()
    })

    const expected = mount(
      <Icon icon={diamond} size={32} title="Алмаз" {...svgProps} />,
    )
    expect(container.innerHTML).toBe(expected.innerHTML)
    expect(container.querySelector('svg')).not.toBeNull()
    expect(container.querySelector('img')).toBeNull()
  })

  it('показывает barrier для неизвестного имени как раньше', async () => {
    const container = mount(
      <AppMinecraftIcon name="definitely-not-a-real-icon" size={24} title="Неизвестно" />,
    )

    expect(container.querySelector('span[aria-hidden="true"]')).not.toBeNull()
    expect(container.querySelector('svg')).toBeNull()

    await act(async () => {
      await loadMinecraftIcon('definitely-not-a-real-icon')
      await Promise.resolve()
    })

    const expected = mount(<Icon icon={barrier} size={24} title="Неизвестно" />)
    expect(container.innerHTML).toBe(expected.innerHTML)
    expect(container.querySelector('svg')).not.toBeNull()
  })
})
