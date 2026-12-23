import type { IconDefinition } from '@imumd/mcicons/svg'
import barrier from '@imumd/mcicons/definitions/barrier'
import { iconBucketByName, loadIconBucket } from 'virtual:minecraft-icons'

const loadedIcons = new Map<string, IconDefinition>()
const inFlightBuckets = new Map<number, Promise<Record<string, IconDefinition>>>()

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

function loadBucket(bucketId: number): Promise<Record<string, IconDefinition>> {
  const existing = inFlightBuckets.get(bucketId)
  if (existing) return existing

  const promise = loadIconBucket(bucketId)
    .then((bucket) => {
      for (const [name, icon] of Object.entries(bucket)) {
        loadedIcons.set(name, icon)
      }
      return bucket
    })
    .finally(() => {
      inFlightBuckets.delete(bucketId)
    })

  inFlightBuckets.set(bucketId, promise)
  return promise
}

export async function loadMinecraftIcon(name: string): Promise<IconDefinition> {
  const key = normalizeMinecraftIconName(name)
  const cached = loadedIcons.get(key)
  if (cached) return cached

  const bucketId = Object.hasOwn(iconBucketByName, key) ? iconBucketByName[key] : undefined
  if (typeof bucketId !== 'number') return fallbackMinecraftIcon

  const bucket = await loadBucket(bucketId)
  const icon = Object.hasOwn(bucket, key) ? bucket[key] : undefined
  return icon ?? fallbackMinecraftIcon
}
