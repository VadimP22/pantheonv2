// @vitest-environment jsdom

import '@testing-library/jest-dom/vitest'
import type { SVGProps } from 'react'
import { Icon } from '@imumd/mcicons/react'
import barrier from '@imumd/mcicons/definitions/barrier'
import diamond from '@imumd/mcicons/definitions/diamond'
import { cleanup, render, waitFor } from '@testing-library/react'
import { afterEach, beforeAll, describe, expect, it } from 'vitest'
import { iconBucketByName, loadIconBucket } from 'virtual:minecraft-icons'
import { AppMinecraftIcon } from './AppMinecraftIcon.tsx'

beforeAll(async () => {
  await loadIconBucket(iconBucketByName['diamond'])
}, 30_000)

afterEach(cleanup)

describe('AppMinecraftIcon', () => {
  it(
    'показывает placeholder, затем инлайн SVG, совпадающий с прямым Icon',
    { timeout: 20_000 },
    async () => {
      const svgProps: SVGProps<SVGSVGElement> = {
        className: 'custom-icon',
        'aria-label': 'Алмаз',
        style: { opacity: 0.5 },
      }
      const { container } = render(
        <AppMinecraftIcon name="diamond" size={32} title="Алмаз" svgProps={svgProps} />,
      )

      const placeholder = container.querySelector('span')
      expect(placeholder).not.toBeNull()
      expect(placeholder).toHaveAttribute('aria-hidden', 'true')
      expect(placeholder).toHaveStyle({
        display: 'inline-block',
        width: '32px',
        height: '32px',
      })
      expect(container.querySelector('svg')).toBeNull()
      expect(container.querySelector('img')).toBeNull()

      await waitFor(
        () => {
          expect(container.querySelector('svg')).not.toBeNull()
        },
        { timeout: 15_000 },
      )

      const { container: expectedContainer } = render(
        <Icon icon={diamond} size={32} title="Алмаз" {...svgProps} />,
      )
      expect(container.innerHTML).toBe(expectedContainer.innerHTML)
      expect(container.querySelector('svg')).not.toBeNull()
      expect(container.querySelector('img')).toBeNull()
    },
  )

  it(
    'показывает barrier для неизвестного имени как раньше',
    { timeout: 20_000 },
    async () => {
      const { container } = render(
        <AppMinecraftIcon name="definitely-not-a-real-icon" size={24} title="Неизвестно" />,
      )

      expect(container.querySelector('span[aria-hidden="true"]')).not.toBeNull()
      expect(container.querySelector('svg')).toBeNull()

      await waitFor(
        () => {
          expect(container.querySelector('svg')).not.toBeNull()
        },
        { timeout: 15_000 },
      )

      const { container: expectedContainer } = render(
        <Icon icon={barrier} size={24} title="Неизвестно" />,
      )
      expect(container.innerHTML).toBe(expectedContainer.innerHTML)
      expect(container.querySelector('svg')).not.toBeNull()
    },
  )
})
