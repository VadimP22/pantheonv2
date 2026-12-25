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

  it('передаёт undefined для GET без init', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))

    await request('/api/tasks')

    expect(fetch).toHaveBeenCalledWith('/api/tasks', undefined)
  })

  it('не добавляет заголовок для запроса без тела', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response(null, { status: 204 }))
    const init: RequestInit = { method: 'POST' }

    await request('/api/auth/logout', init)

    expect(vi.mocked(fetch).mock.calls[0][1]).toBe(init)
    expect(init).not.toHaveProperty('headers')
  })

  it('добавляет Content-Type для строкового тела без headers', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const init: RequestInit = { method: 'POST', body: JSON.stringify({ a: 1 }) }

    await request('/api/projects', init)

    expect(fetch).toHaveBeenCalledWith('/api/projects', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ a: 1 }),
    })
    expect(vi.mocked(fetch).mock.calls[0][1]).not.toBe(init)
    expect(init).not.toHaveProperty('headers')
  })

  it('добавляет Content-Type для пустой строки тела', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const init: RequestInit = { method: 'POST', body: '' }

    await request('/api/tasks', init)

    expect(fetch).toHaveBeenCalledWith('/api/tasks', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: '',
    })
  })

  it('сохраняет существующие заголовки при добавлении Content-Type', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const headers: Record<string, string> = { 'X-Test': '1' }
    const init: RequestInit = { method: 'POST', headers, body: '{}' }

    await request('/api/tasks', init)

    expect(fetch).toHaveBeenCalledWith('/api/tasks', {
      method: 'POST',
      headers: { 'X-Test': '1', 'Content-Type': 'application/json' },
      body: '{}',
    })
    expect(headers).toEqual({ 'X-Test': '1' })
    expect(init.headers).toBe(headers)
  })

  it('не дублирует Content-Type в plain-object без учёта регистра', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const init: RequestInit = {
      method: 'PUT',
      headers: { 'content-type': 'application/json' },
      body: '{}',
    }

    await request('/api/tasks/1', init)

    expect(vi.mocked(fetch).mock.calls[0][1]).toBe(init)
    expect(fetch).toHaveBeenCalledWith('/api/tasks/1', init)
  })

  it('клонирует Headers без Content-Type и не мутирует исходный объект', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const headers = new Headers({ 'X-Test': '1' })
    const init: RequestInit = { method: 'POST', headers, body: '{}' }

    await request('/api/tasks', init)

    const passed = vi.mocked(fetch).mock.calls[0][1] as RequestInit
    expect(passed).not.toBe(init)
    expect(passed.headers).toBeInstanceOf(Headers)
    const passedHeaders = passed.headers as Headers
    expect(passedHeaders.get('Content-Type')).toBe('application/json')
    expect(passedHeaders.get('X-Test')).toBe('1')
    expect(headers.has('Content-Type')).toBe(false)
  })

  it('не меняет init при Content-Type в Headers', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const headers = new Headers({ 'content-type': 'application/json' })
    const init: RequestInit = { method: 'POST', headers, body: '{}' }

    await request('/api/tasks', init)

    const passed = vi.mocked(fetch).mock.calls[0][1] as RequestInit
    expect(passed).toBe(init)
    expect(passed.headers).toBe(headers)
  })

  it('добавляет Content-Type в массив кортежей заголовков', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const headers: [string, string][] = [['X-Test', '1']]
    const init: RequestInit = { method: 'POST', headers, body: '{}' }

    await request('/api/tasks', init)

    expect(fetch).toHaveBeenCalledWith('/api/tasks', {
      method: 'POST',
      headers: [
        ['X-Test', '1'],
        ['Content-Type', 'application/json'],
      ],
      body: '{}',
    })
    expect(headers).toEqual([['X-Test', '1']])
  })

  it('не дублирует Content-Type в массиве кортежей без учёта регистра', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const headers: [string, string][] = [['content-type', 'application/json']]
    const init: RequestInit = { method: 'POST', headers, body: '{}' }

    await request('/api/tasks', init)

    expect(vi.mocked(fetch).mock.calls[0][1]).toBe(init)
  })

  it('не добавляет Content-Type для URLSearchParams', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const body = new URLSearchParams({ a: '1' })
    const init: RequestInit = { method: 'POST', body }

    await request('/api/tasks', init)

    expect(vi.mocked(fetch).mock.calls[0][1]).toBe(init)
    expect(init).not.toHaveProperty('headers')
  })

  it('не добавляет Content-Type для Blob', async () => {
    vi.mocked(fetch).mockResolvedValueOnce(new Response('{}', { status: 200 }))
    const body = new Blob(['payload'])
    const init: RequestInit = { method: 'POST', body }

    await request('/api/tasks', init)

    expect(vi.mocked(fetch).mock.calls[0][1]).toBe(init)
    expect(init).not.toHaveProperty('headers')
  })
})
