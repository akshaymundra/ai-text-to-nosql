import { API_BASE } from '@/constants/api'
import { ERROR_CODES } from '@/constants/codes'
import type { ApiErrorBody } from '@/types/api'
import { loadSession } from './session'

export class ApiError extends Error {
  readonly status: number
  readonly code: string

  constructor(status: number, code: string, message: string) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
  }
}

type RequestOptions = {
  method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
  body?: unknown
  signal?: AbortSignal
}

type Envelope<T> = {
  data?: T
  error?: ApiErrorBody
}

let handleUnauthorized = () => {}

// AuthProvider registers its sign-out here, so an expired or revoked token ends the session.
export function setUnauthorizedHandler(handler: () => void) {
  handleUnauthorized = handler
}

export async function apiRequest<T>(
  path: string,
  { method = 'GET', body, signal }: RequestOptions = {},
): Promise<T> {
  const token = loadSession()?.token
  const headers: Record<string, string> = { Accept: 'application/json' }
  if (body !== undefined) {
    headers['Content-Type'] = 'application/json'
  }
  if (token) {
    headers.Authorization = `Bearer ${token}`
  }

  let response: Response
  try {
    response = await fetch(`${API_BASE}${path}`, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      signal,
    })
  } catch (error) {
    if (signal?.aborted) {
      throw error
    }
    throw new ApiError(0, ERROR_CODES.network, 'Cannot reach the server. Is the API running?')
  }

  const envelope: Envelope<T> | null =
    response.status === 204 ? null : await response.json().catch(() => null)
  if (response.ok) {
    return envelope?.data as T
  }
  if (response.status === 401 && token) {
    handleUnauthorized()
  }
  throw new ApiError(
    response.status,
    envelope?.error?.code ?? ERROR_CODES.unknown,
    envelope?.error?.message ?? `Request failed with status ${response.status}`,
  )
}
