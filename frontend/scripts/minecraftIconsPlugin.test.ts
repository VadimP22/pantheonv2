import { describe, expect, it } from 'vitest'
import {
  MINECRAFT_ICON_BUCKET_COUNT,
  MINECRAFT_ICON_BUCKET_PREFIX,
  MINECRAFT_ICONS_VIRTUAL_ID,
  assignIconBuckets,
  createMinecraftIconsPlugin,
  renderMinecraftIconBucket,
  renderMinecraftIconManifest,
  type MinecraftIconFile,
} from './minecraftIconsPlugin.ts'

function makeFiles(count: number): MinecraftIconFile[] {
  return Array.from({ length: count }, (_, index) => ({
    name: `icon-${String(index).padStart(3, '0')}`,
    bytes: 10 + ((index * 17) % 90),
  }))
}

describe('minecraftIconsPlugin', () => {
  it('распределяет файлы по 32 бакетам детерминированно и сбалансированно', () => {
    const files = makeFiles(100)
    const buckets = assignIconBuckets(files)
    const reversedBuckets = assignIconBuckets([...files].reverse())

    expect(buckets).toHaveLength(MINECRAFT_ICON_BUCKET_COUNT)
    expect(reversedBuckets).toEqual(buckets)

    const assigned = buckets.flatMap((bucket) => bucket.entries)
    expect(assigned).toHaveLength(files.length)
    expect(new Set(assigned.map((entry) => entry.name)).size).toBe(files.length)
    expect(assigned.reduce((sum, entry) => sum + entry.bytes, 0)).toBe(
      files.reduce((sum, entry) => sum + entry.bytes, 0),
    )

    const totalBytes = files.reduce((sum, entry) => sum + entry.bytes, 0)
    const maxFileBytes = Math.max(...files.map((entry) => entry.bytes))
    const maxBucketBytes = Math.max(...buckets.map((bucket) => bucket.bytes))
    expect(maxBucketBytes).toBeLessThanOrEqual(totalBytes / MINECRAFT_ICON_BUCKET_COUNT + maxFileBytes)
    expect(buckets.every((bucket) => bucket.entries.length > 0)).toBe(true)
  })

  it('сохраняет точные имена без нормализации и разрешает равенство размеров по меньшему id', () => {
    const buckets = assignIconBuckets(
      [
        { name: 'UpperCase', bytes: 5 },
        { name: 'weird_name', bytes: 5 },
        { name: 'minecraft:test', bytes: 5 },
      ],
      2,
    )

    expect(buckets.map((bucket) => bucket.entries.map((entry) => entry.name))).toEqual([
      ['UpperCase', 'weird_name'],
      ['minecraft:test'],
    ])
  })

  it('формирует компактный манифест с 32 статическими загрузчиками бакетов', () => {
    const buckets = assignIconBuckets(
      [
        { name: 'alpha', bytes: 10 },
        { name: 'beta', bytes: 5 },
        { name: 'gamma', bytes: 7 },
      ],
      2,
    )
    const manifest = renderMinecraftIconManifest(buckets)

    expect(manifest).toContain('export const iconBucketByName = {"alpha":0,"beta":1,"gamma":1}')
    expect(manifest.match(/import\("virtual:minecraft-icons\/bucket-/g)).toHaveLength(2)
    expect(manifest.match(/\.then\(\(module\) => module\.default\)/g)).toHaveLength(2)
    expect(manifest).not.toContain('@imumd/mcicons/definitions')
  })

  it('резолвит и загружает виртуальный манифест и бакетные модули', () => {
    const plugin = createMinecraftIconsPlugin()
    const resolveId = plugin.resolveId as unknown as (id: string) => string | null
    const load = plugin.load as unknown as (id: string) => string | null

    const manifestId = resolveId(MINECRAFT_ICONS_VIRTUAL_ID)
    expect(manifestId).toBe(`\0${MINECRAFT_ICONS_VIRTUAL_ID}`)
    expect(load(manifestId as string)).toContain('export const iconBucketByName')

    const bucketId = resolveId(`${MINECRAFT_ICON_BUCKET_PREFIX}0`)
    expect(bucketId).toBe(`\0${MINECRAFT_ICON_BUCKET_PREFIX}0`)
    expect(load(bucketId as string)).toContain('export default')

    expect(resolveId('virtual:unknown')).toBeNull()
    expect(load('\0virtual:unknown')).toBeNull()
  })

  it('генерирует собственный ключ __proto__ в манифесте и бакете через computed-свойство', () => {
    const bucket = {
      id: 0,
      entries: [
        { name: 'alpha', bytes: 5 },
        { name: '__proto__', bytes: 5 },
        { name: 'beta', bytes: 5 },
      ],
      bytes: 15,
    }
    const manifest = renderMinecraftIconManifest([bucket])
    const bucketCode = renderMinecraftIconBucket(bucket)

    expect(manifest).toContain(
      'export const iconBucketByName = {"alpha":0,["__proto__"]:0,"beta":0}',
    )
    expect(manifest).not.toContain('"__proto__":0')

    expect(bucketCode).toBe(
      [
        'import icon0 from "@imumd/mcicons/definitions/alpha"',
        'import icon1 from "@imumd/mcicons/definitions/__proto__"',
        'import icon2 from "@imumd/mcicons/definitions/beta"',
        'export default {"alpha":icon0,["__proto__"]:icon1,"beta":icon2}',
      ].join('\n'),
    )

    const manifestLiteral = manifest.match(/iconBucketByName = (\{.*\})/)?.[1]
    expect(manifestLiteral).toBeDefined()
    const manifestObject = new Function(`return (${manifestLiteral})`)() as Record<string, number>
    expect(Object.getPrototypeOf(manifestObject)).toBe(Object.prototype)
    expect(Object.hasOwn(manifestObject, '__proto__')).toBe(true)
    expect(manifestObject.__proto__).toBe(0)
    expect(Object.keys(manifestObject)).toEqual(['alpha', '__proto__', 'beta'])

    const bucketLiteral = bucketCode.match(/export default (\{.*\})/)?.[1]
    expect(bucketLiteral).toBeDefined()
    const icon0 = { id: 'alpha' }
    const icon1 = { id: '__proto__' }
    const icon2 = { id: 'beta' }
    const bucketObject = new Function(
      'icon0',
      'icon1',
      'icon2',
      `return (${bucketLiteral})`,
    )(icon0, icon1, icon2) as Record<string, unknown>
    expect(Object.getPrototypeOf(bucketObject)).toBe(Object.prototype)
    expect(Object.hasOwn(bucketObject, '__proto__')).toBe(true)
    expect(bucketObject.__proto__).toBe(icon1)
    expect(Object.keys(bucketObject)).toEqual(['alpha', '__proto__', 'beta'])
  })

  it('формирует бакетный модуль с точными stem-ключами и импортами определений', () => {
    const code = renderMinecraftIconBucket({
      id: 0,
      entries: [
        { name: 'alpha', bytes: 10 },
        { name: 'weird_name', bytes: 7 },
      ],
      bytes: 17,
    })

    expect(code).toContain('import icon0 from "@imumd/mcicons/definitions/alpha"')
    expect(code).toContain('import icon1 from "@imumd/mcicons/definitions/weird_name"')
    expect(code).toContain('export default {"alpha":icon0,"weird_name":icon1}')
    expect(code).not.toContain('weird-name')
  })
})
