import { Icon } from '@imumd/mcicons/react'
import type { SVGProps } from 'react'
import { useMinecraftIcon } from '../hooks/useMinecraftIcon.ts'

export interface AppMinecraftIconProps {
  name: string
  size?: number | string
  title?: string
  svgProps?: SVGProps<SVGSVGElement>
}

export function AppMinecraftIcon({ name, size, title, svgProps }: AppMinecraftIconProps) {
  const icon = useMinecraftIcon(name)

  if (!icon) {
    return (
      <span
        aria-hidden="true"
        style={{ display: 'inline-block', width: size ?? '1em', height: size ?? '1em' }}
      />
    )
  }

  return <Icon icon={icon} size={size} title={title} {...svgProps} />
}

export default AppMinecraftIcon
