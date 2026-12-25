import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { getMe, login, logout } from './auth.ts'

describe('auth api', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>())
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('login добавляет Content-Type application/json', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify({ id: 1, nickname: 'admin' }), { status: 200 }),
    )
    const input = { nickname: 'admin', password: 'secret', remember: false }

    await login(input)

    expect(fetch).toHaveBeenCalledWith('/api/auth/login', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(input),
    })
  })

  it('logout не добавляет заголовок без тела', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response(null, { status: 204 }))

    await logout()

    expect(fetch).toHaveBeenCalledWith('/api/auth/logout', { method: 'POST' })
  })

  it('getMe не передаёт init', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify({ id: 1, nickname: 'admin' }), { status: 200 }),
    )

    await getMe()

    expect(fetch).toHaveBeenCalledWith('/api/auth/me', undefined)
  })
})
