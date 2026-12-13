
export async function request<T>(url: string, init?: RequestInit): Promise<T> {
  const res = await fetch(url, init)

  if (!res.ok) {
    let message = `HTTP ${res.status} ${res.statusText}`
    const body = (await res.json().catch(() => ({ error: undefined }))) as {
      error?: string
    }
    if (body.error) {
      message = body.error
    }
    throw new Error(message)
  }

  if (res.status === 204) {
    return undefined as T
  }

  return res.json() as Promise<T>
}