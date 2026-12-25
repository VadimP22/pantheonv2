export class ApiError extends Error {
  readonly status: number

  constructor(message: string, status: number) {
    super(message)
    this.name = 'ApiError'
    this.status = status
  }
}

function hasContentType(headers: HeadersInit): boolean {
  if (headers instanceof Headers) {
    return headers.has('Content-Type')
  }
  if (Array.isArray(headers)) {
    return headers.some(([name]) => name.toLowerCase() === 'content-type')
  }
  return Object.keys(headers).some((name) => name.toLowerCase() === 'content-type')
}

function ensureJsonContentType(init: RequestInit): RequestInit {
  if (typeof init.body !== 'string') {
    return init
  }
  if (init.headers !== undefined && hasContentType(init.headers)) {
    return init
  }

  let headers: HeadersInit
  if (init.headers === undefined) {
    headers = { 'Content-Type': 'application/json' }
  } else if (init.headers instanceof Headers) {
    const cloned = new Headers(init.headers)
    cloned.set('Content-Type', 'application/json')
    headers = cloned
  } else if (Array.isArray(init.headers)) {
    headers = [...init.headers, ['Content-Type', 'application/json']]
  } else {
    headers = { ...init.headers, 'Content-Type': 'application/json' }
  }

  return { ...init, headers }
}

export async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const effectiveInit = init === undefined ? undefined : ensureJsonContentType(init)
  const res = await fetch(url, effectiveInit)

  if (!res.ok) {
    let message = `HTTP ${res.status} ${res.statusText}`
    const body = (await res.json().catch(() => ({ error: undefined }))) as {
      error?: string
    }
    if (body.error) {
      message = body.error
    }
    throw new ApiError(message, res.status)
  }

  if (res.status === 204) {
    return undefined as T
  }

  return res.json() as Promise<T>
}
