import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ApiError, request } from './http.ts'

describe('http', () => {
  beforeEach(() => {
    vi.stubGlobal('fetch', vi.fn<typeof fetch>())
  })

  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('возвращает разобранный JSON при ответе 200', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify({ id: 1, name: 'клад' }), {
        status: 200,
        statusText: 'OK',
        headers: { 'Content-Type': 'application/json' },
      }),
    )

    await expect(request<{ id: number; name: string }>('/api/stockpiles/1')).resolves.toEqual({
      id: 1,
      name: 'клад',
    })
  })

  it('возвращает undefined при ответе 204', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(null, { status: 204, statusText: 'No Content' }),
    )

    await expect(request<void>('/api/stockpiles/1')).resolves.toBeUndefined()
  })

  it('бросает ошибку с сообщением из поля error при не-2xx ответе', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response(JSON.stringify({ error: 'неверный запрос' }), {
        status: 400,
        statusText: 'Bad Request',
      }),
    )

    const error = await request('/api/stockpiles').catch((reason: unknown) => reason)
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toBeInstanceOf(Error)
    expect(error).toMatchObject({ message: 'неверный запрос', status: 400 })
  })

  it('бросает ошибку со статусом и statusText при не-JSON теле не-2xx ответа', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(
      new Response('plain failure', {
        status: 500,
        statusText: 'Internal Server Error',
      }),
    )

    const error = await request('/api/stockpiles').catch((reason: unknown) => reason)
    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({
      message: 'HTTP 500 Internal Server Error',
      status: 500,
    })
  })
})
