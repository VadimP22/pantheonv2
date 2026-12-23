import type { IconDefinition } from '@imumd/mcicons/svg'
import barrier from '@imumd/mcicons/definitions/barrier'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

const mocks = vi.hoisted(() => ({
  iconBucketByName: {
    alpha: 0,
    beta: 0,
    solo: 1,
    ghost: 2,
    weird_name: 3,
    UpperCase: 3,
  } as Record<string, number>,
  loadIconBucket: vi.fn(),
}))

vi.mock('virtual:minecraft-icons', () => ({
  iconBucketByName: mocks.iconBucketByName,
  loadIconBucket: mocks.loadIconBucket,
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

async function importMap() {
  vi.resetModules()
  return import('./minecraftIconMap.ts')
}

beforeEach(() => {
  mocks.loadIconBucket.mockReset()
})

afterEach(() => {
  Reflect.deleteProperty(mocks.iconBucketByName, 'constructor')
})

describe('minecraftIconMap', () => {
  it('сохраняет нормализацию имён', async () => {
    const { normalizeMinecraftIconName } = await importMap()

    expect(normalizeMinecraftIconName('  Minecraft:Diamond_Pickaxe ')).toBe('diamond-pickaxe')
    expect(normalizeMinecraftIconName('minecraft_ender_eye')).toBe('ender-eye')
    expect(normalizeMinecraftIconName('Plain_Name')).toBe('plain-name')
  })

  it('сохраняет eager fallback barrier', async () => {
    const { fallbackMinecraftIcon } = await importMap()

    expect(fallbackMinecraftIcon).toBe(barrier)
  })

  it('возвращает barrier для неизвестного имени и не кэширует его', async () => {
    const { fallbackMinecraftIcon, getLoadedMinecraftIcon, loadMinecraftIcon } = await importMap()

    await expect(loadMinecraftIcon('unknown-icon')).resolves.toBe(fallbackMinecraftIcon)
    expect(getLoadedMinecraftIcon('unknown-icon')).toBeUndefined()
    expect(getLoadedMinecraftIcon('unknown-icon')).toBeUndefined()
    expect(mocks.loadIconBucket).not.toHaveBeenCalled()
  })

  it('не нормализует ключи манифеста и не находит регистрозависимые stem-ключи', async () => {
    const { fallbackMinecraftIcon, loadMinecraftIcon } = await importMap()

    await expect(loadMinecraftIcon('weird-name')).resolves.toBe(fallbackMinecraftIcon)
    await expect(loadMinecraftIcon('UpperCase')).resolves.toBe(fallbackMinecraftIcon)
    await expect(loadMinecraftIcon('uppercase')).resolves.toBe(fallbackMinecraftIcon)
    expect(mocks.loadIconBucket).not.toHaveBeenCalled()
  })

  it.each([
    'constructor',
    'minecraft:constructor',
    'minecraft_constructor',
    '__proto__',
    'toString',
    'valueOf',
    'hasOwnProperty',
  ])(
    'возвращает barrier для прототипного или неизвестного имени %s без загрузки бакета',
    async (name) => {
      const { fallbackMinecraftIcon, getLoadedMinecraftIcon, loadMinecraftIcon } = await importMap()

      await expect(loadMinecraftIcon(name)).resolves.toBe(fallbackMinecraftIcon)
      await expect(loadMinecraftIcon(name)).resolves.toBe(fallbackMinecraftIcon)

      expect(mocks.loadIconBucket).not.toHaveBeenCalled()
      expect(getLoadedMinecraftIcon(name)).toBeUndefined()
      expect(getLoadedMinecraftIcon('constructor')).toBeUndefined()
    },
  )

  it('не использует унаследованный constructor из загруженного бакета', async () => {
    Object.defineProperty(mocks.iconBucketByName, 'constructor', {
      value: 4,
      configurable: true,
      enumerable: true,
      writable: true,
    })
    mocks.loadIconBucket.mockResolvedValue({})
    const { fallbackMinecraftIcon, getLoadedMinecraftIcon, loadMinecraftIcon } = await importMap()

    await expect(loadMinecraftIcon('constructor')).resolves.toBe(fallbackMinecraftIcon)
    expect(mocks.loadIconBucket).toHaveBeenCalledWith(4)
    expect(getLoadedMinecraftIcon('constructor')).toBeUndefined()
  })

  it('находит собственный ключ constructor в манифесте и бакете', async () => {
    Object.defineProperty(mocks.iconBucketByName, 'constructor', {
      value: 4,
      configurable: true,
      enumerable: true,
      writable: true,
    })
    const icon = makeIcon('constructor')
    mocks.loadIconBucket.mockResolvedValue({ constructor: icon })
    const { getLoadedMinecraftIcon, loadMinecraftIcon } = await importMap()

    await expect(loadMinecraftIcon('constructor')).resolves.toBe(icon)
    expect(getLoadedMinecraftIcon('constructor')).toBe(icon)
    expect(mocks.loadIconBucket).toHaveBeenCalledWith(4)
  })

  it('лениво загружает бакет и кэширует все его иконки под точными stem-ключами', async () => {
    const iconA = makeIcon('alpha')
    const iconB = makeIcon('beta')
    mocks.loadIconBucket.mockResolvedValue({ alpha: iconA, beta: iconB })
    const { getLoadedMinecraftIcon, loadMinecraftIcon } = await importMap()

    expect(getLoadedMinecraftIcon('alpha')).toBeUndefined()
    await expect(loadMinecraftIcon('minecraft:alpha')).resolves.toBe(iconA)
    expect(mocks.loadIconBucket).toHaveBeenCalledTimes(1)
    expect(mocks.loadIconBucket).toHaveBeenCalledWith(0)
    expect(getLoadedMinecraftIcon('alpha')).toBe(iconA)
    expect(getLoadedMinecraftIcon(' ALPHA ')).toBe(iconA)
    expect(getLoadedMinecraftIcon('beta')).toBe(iconB)
  })

  it('дедуплицирует конкурентные загрузки одного бакета', async () => {
    const request = deferred<Record<string, IconDefinition>>()
    mocks.loadIconBucket.mockReturnValue(request.promise)
    const { getLoadedMinecraftIcon, loadMinecraftIcon } = await importMap()

    const alphaPromise = loadMinecraftIcon('alpha')
    const betaPromise = loadMinecraftIcon('beta')
    const alphaAgainPromise = loadMinecraftIcon('alpha')

    expect(mocks.loadIconBucket).toHaveBeenCalledTimes(1)
    expect(getLoadedMinecraftIcon('alpha')).toBeUndefined()

    const iconA = makeIcon('alpha')
    const iconB = makeIcon('beta')
    request.resolve({ alpha: iconA, beta: iconB })

    const [alpha, beta, alphaAgain] = await Promise.all([
      alphaPromise,
      betaPromise,
      alphaAgainPromise,
    ])
    expect(alpha).toBe(iconA)
    expect(beta).toBe(iconB)
    expect(alphaAgain).toBe(iconA)
    expect(getLoadedMinecraftIcon('alpha')).toBe(iconA)
    expect(getLoadedMinecraftIcon('beta')).toBe(iconB)
  })

  it('удаляет успешный in-flight Promise после кэширования бакета', async () => {
    mocks.loadIconBucket.mockResolvedValue({})
    const { getLoadedMinecraftIcon, loadMinecraftIcon } = await importMap()

    await expect(loadMinecraftIcon('ghost')).resolves.toBe(barrier)
    await expect(loadMinecraftIcon('ghost')).resolves.toBe(barrier)
    expect(mocks.loadIconBucket).toHaveBeenCalledTimes(2)
    expect(getLoadedMinecraftIcon('ghost')).toBeUndefined()
  })

  it('очищает in-flight Promise при ошибке и позволяет повторить загрузку', async () => {
    const iconA = makeIcon('alpha')
    mocks.loadIconBucket
      .mockRejectedValueOnce(new Error('boom'))
      .mockResolvedValueOnce({ alpha: iconA })
    const { getLoadedMinecraftIcon, loadMinecraftIcon } = await importMap()

    await expect(loadMinecraftIcon('alpha')).rejects.toThrow('boom')
    expect(getLoadedMinecraftIcon('alpha')).toBeUndefined()
    await expect(loadMinecraftIcon('alpha')).resolves.toBe(iconA)
    expect(mocks.loadIconBucket).toHaveBeenCalledTimes(2)
    expect(getLoadedMinecraftIcon('alpha')).toBe(iconA)
  })

  it('разделяет ошибку между конкурентными вызовами и очищает бакет после неё', async () => {
    const request = deferred<Record<string, IconDefinition>>()
    const iconA = makeIcon('alpha')
    mocks.loadIconBucket
      .mockReturnValueOnce(request.promise)
      .mockResolvedValueOnce({ alpha: iconA })
    const { loadMinecraftIcon } = await importMap()

    const first = loadMinecraftIcon('alpha')
    const second = loadMinecraftIcon('beta')
    expect(mocks.loadIconBucket).toHaveBeenCalledTimes(1)

    request.reject(new Error('network'))
    const results = await Promise.allSettled([first, second])
    expect(results.map((result) => result.status)).toEqual(['rejected', 'rejected'])
    await expect(loadMinecraftIcon('alpha')).resolves.toBe(iconA)
    expect(mocks.loadIconBucket).toHaveBeenCalledTimes(2)
  })
})
