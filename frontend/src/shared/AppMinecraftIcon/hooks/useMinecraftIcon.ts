import type { IconDefinition } from '@imumd/mcicons/svg'
import { useEffect, useState } from 'react'
import { getLoadedMinecraftIcon, loadMinecraftIcon } from '../lib/minecraftIconMap.ts'

export function useMinecraftIcon(name: string): IconDefinition | undefined {
  const [loaded, setLoaded] = useState<{ name: string; icon: IconDefinition } | undefined>(() => {
    const icon = getLoadedMinecraftIcon(name)
    return icon ? { name, icon } : undefined
  })

  useEffect(() => {
    if (getLoadedMinecraftIcon(name)) return

    let active = true
    loadMinecraftIcon(name).then(
      (icon) => {
        if (active) setLoaded({ name, icon })
      },
      () => undefined,
    )

    return () => {
      active = false
    }
  }, [name])

  const cached = getLoadedMinecraftIcon(name)
  if (cached) return cached

  return loaded?.name === name ? loaded.icon : undefined
}
