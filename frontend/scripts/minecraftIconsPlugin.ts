import { readdirSync, statSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import type { Plugin } from 'vite'

export interface MinecraftIconFile {
  name: string
  bytes: number
}

export interface MinecraftIconBucket {
  id: number
  entries: MinecraftIconFile[]
  bytes: number
}

export const MINECRAFT_ICON_BUCKET_COUNT = 32
export const MINECRAFT_ICONS_VIRTUAL_ID = 'virtual:minecraft-icons'
export const MINECRAFT_ICON_BUCKET_PREFIX = `${MINECRAFT_ICONS_VIRTUAL_ID}/bucket-`

const RESOLVED_VIRTUAL_ID = `\0${MINECRAFT_ICONS_VIRTUAL_ID}`
const RESOLVED_BUCKET_PREFIX = `\0${MINECRAFT_ICON_BUCKET_PREFIX}`

function compareNames(left: string, right: string): number {
  if (left < right) return -1
  if (left > right) return 1
  return 0
}

function renderObjectProperty(name: string, value: string): string {
  if (name === '__proto__') {
    return `[${JSON.stringify(name)}]:${value}`
  }
  return `${JSON.stringify(name)}:${value}`
}

export function assignIconBuckets(
  files: readonly MinecraftIconFile[],
  bucketCount = MINECRAFT_ICON_BUCKET_COUNT,
): MinecraftIconBucket[] {
  if (bucketCount < 1) {
    throw new Error('Minecraft icon bucket count must be positive')
  }

  const sorted = [...files].sort(
    (left, right) => right.bytes - left.bytes || compareNames(left.name, right.name),
  )
  const buckets: MinecraftIconBucket[] = Array.from({ length: bucketCount }, (_, id) => ({
    id,
    entries: [],
    bytes: 0,
  }))

  for (const entry of sorted) {
    let target = buckets[0]
    for (let index = 1; index < buckets.length; index += 1) {
      if (buckets[index].bytes < target.bytes) {
        target = buckets[index]
      }
    }
    target.entries.push(entry)
    target.bytes += entry.bytes
  }

  return buckets
    .filter((bucket) => bucket.entries.length > 0)
    .map((bucket, id) => ({
      id,
      entries: [...bucket.entries].sort((left, right) => compareNames(left.name, right.name)),
      bytes: bucket.bytes,
    }))
}

export function renderMinecraftIconManifest(
  buckets: readonly MinecraftIconBucket[],
): string {
  const entries = buckets.flatMap((bucket) =>
    bucket.entries.map((entry) => renderObjectProperty(entry.name, String(bucket.id))),
  )
  const loaders = buckets.map(
    (bucket) =>
      `() => import(${JSON.stringify(`${MINECRAFT_ICON_BUCKET_PREFIX}${bucket.id}`)}).then((module) => module.default)`,
  )

  return [
    `export const iconBucketByName = {${entries.join(',')}}`,
    `const bucketLoaders = [${loaders.join(',')}]`,
    'export function loadIconBucket(id) {',
    '  const load = bucketLoaders[id]',
    '  if (!load) return Promise.reject(new Error(`Unknown Minecraft icon bucket: ${id}`))',
    '  return load()',
    '}',
  ].join('\n')
}

export function renderMinecraftIconBucket(bucket: MinecraftIconBucket): string {
  const imports = bucket.entries.map(
    (entry, index) =>
      `import icon${index} from ${JSON.stringify(`@imumd/mcicons/definitions/${entry.name}`)}`,
  )
  const properties = bucket.entries.map((entry, index) =>
    renderObjectProperty(entry.name, `icon${index}`),
  )

  return [...imports, `export default {${properties.join(',')}}`].join('\n')
}

function readMinecraftIconFiles(): MinecraftIconFile[] {
  const definitionsDir = dirname(
    fileURLToPath(import.meta.resolve('@imumd/mcicons/definitions/barrier')),
  )
  const files = readdirSync(definitionsDir, { withFileTypes: true })
    .filter((entry) => entry.isFile() && entry.name.endsWith('.mjs'))
    .map((entry) => ({
      name: entry.name.slice(0, -'.mjs'.length),
      bytes: statSync(join(definitionsDir, entry.name)).size,
    }))

  if (files.length === 0) {
    throw new Error(`No Minecraft icon definitions found in ${definitionsDir}`)
  }

  return files
}

export function createMinecraftIconsPlugin(): Plugin {
  const buckets = assignIconBuckets(readMinecraftIconFiles())
  const manifestCode = renderMinecraftIconManifest(buckets)
  const bucketCodes = new Map(
    buckets.map((bucket) => [
      `${MINECRAFT_ICON_BUCKET_PREFIX}${bucket.id}`,
      renderMinecraftIconBucket(bucket),
    ]),
  )

  return {
    name: 'pantheon-minecraft-icons',
    resolveId(id) {
      if (id === MINECRAFT_ICONS_VIRTUAL_ID || bucketCodes.has(id)) {
        return `\0${id}`
      }
      return null
    },
    load(id) {
      if (id === RESOLVED_VIRTUAL_ID) {
        return manifestCode
      }
      if (id.startsWith(RESOLVED_BUCKET_PREFIX)) {
        return bucketCodes.get(id.slice(1)) ?? null
      }
      return null
    },
  }
}
