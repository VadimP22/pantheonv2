import type { IconDefinition } from '@imumd/mcicons/svg'
import barrier from '@imumd/mcicons/definitions/barrier'

const iconLoaders = import.meta.glob<IconDefinition>(
  '/node_modules/@imumd/mcicons/dist/definitions/*.mjs',
  { import: 'default' },
)

const loadersByName = new Map<string, () => Promise<IconDefinition>>(
  Object.entries(iconLoaders).map(([path, load]) => [
    path.split('/').pop()!.replace(/\.mjs$/, ''),
    load,
  ]),
)

const loadedIcons = new Map<string, IconDefinition>()

export const fallbackMinecraftIcon: IconDefinition = barrier

export function normalizeMinecraftIconName(name: string): string {
  return name
    .trim()
    .toLowerCase()
    .replace(/^minecraft(?::|_)/, '')
    .replace(/_/g, '-')
}

export function getLoadedMinecraftIcon(name: string): IconDefinition | undefined {
  return loadedIcons.get(normalizeMinecraftIconName(name))
}

export async function loadMinecraftIcon(name: string): Promise<IconDefinition> {
  const key = normalizeMinecraftIconName(name)

  const cached = loadedIcons.get(key)
  if (cached) return cached

  const load = loadersByName.get(key)
  if (!load) return fallbackMinecraftIcon

  const icon = await load()
  loadedIcons.set(key, icon)
  return icon
}
