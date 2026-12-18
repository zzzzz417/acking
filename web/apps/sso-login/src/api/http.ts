import { config } from '@/config'

/** Default time budget for one request, covering both the response headers and the body. */
const DEFAULT_TIMEOUT_MS = 10_000

/** Describes the envelope written by the backend: code mirrors the HTTP status. */
interface ApiEnvelope<T> {
  code: number
  msg: string
  data: T | null
}

/**
 * Classifies a failed request: `http` for a non-2xx response, `network` when no response
 * arrived, `timeout` when the time budget ran out, and `parse` for a 2xx body that is not
 * a valid envelope.
 */
export type ApiErrorKind = 'http' | 'network' | 'timeout' | 'parse'

/**
 * Reports a failed API request. `status` is 0 when no response was received, and `message`
 * is the backend `msg` when one was returned. It never contains request bodies or cookies.
 */
export class ApiError extends Error {
  readonly kind: ApiErrorKind
  readonly status: number
  /** Value of the X-Request-ID response header, useful when reporting an issue. */
  readonly requestId?: string

  constructor(kind: ApiErrorKind, status: number, message: string, requestId?: string) {
    super(message)
    this.name = 'ApiError'
    this.kind = kind
    this.status = status
    this.requestId = requestId
  }
}

/** Configures a single call to {@link request}. */
export interface RequestOptions {
  method?: 'GET' | 'POST' | 'PATCH' | 'DELETE'
  /** JSON-serializable request body; omitted from the request when undefined. */
  body?: unknown
  /** Overrides the default time budget, in milliseconds. */
  timeoutMs?: number
}

/**
 * Sends a JSON request to `path`, relative to the configured API base URL, and resolves
 * with the envelope `data` of a 2xx response. Cookies are always included so that the
 * identity session cookie works for both same-origin and CORS deployments.
 *
 * `path` must start with `/` and must not repeat the `/api` prefix. It rejects with
 * {@link ApiError} for non-2xx responses, network failures, timeouts, and malformed bodies.
 */
export async function request<T>(path: string, options: RequestOptions = {}): Promise<T> {
  if (!path.startsWith('/') || path === '/api' || path.startsWith('/api/')) {
    throw new Error(`request path must start with "/" and exclude the API prefix: ${path}`)
  }

  const { method = 'GET', body, timeoutMs = DEFAULT_TIMEOUT_MS } = options
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(), timeoutMs)

  try {
    let response: Response
    try {
      response = await fetch(`${config.apiBaseUrl}${path}`, {
        method,
        headers: body === undefined
          ? { Accept: 'application/json' }
          : { Accept: 'application/json', 'Content-Type': 'application/json' },
        body: body === undefined ? undefined : JSON.stringify(body),
        credentials: 'include',
        signal: controller.signal,
      })
    } catch {
      throw controller.signal.aborted
        ? new ApiError('timeout', 0, 'Request timed out')
        : new ApiError('network', 0, 'Network request failed')
    }

    const requestId = response.headers.get('X-Request-ID') ?? undefined
    let envelope: ApiEnvelope<T> | undefined
    try {
      envelope = (await response.json()) as ApiEnvelope<T>
    } catch {
      if (controller.signal.aborted) {
        throw new ApiError('timeout', response.status, 'Request timed out', requestId)
      }
      envelope = undefined
    }

    if (!response.ok) {
      throw new ApiError('http', response.status, envelope?.msg || response.statusText, requestId)
    }
    if (!envelope || typeof envelope !== 'object' || !('data' in envelope)) {
      throw new ApiError('parse', response.status, 'Invalid response body', requestId)
    }
    return envelope.data as T
  } finally {
    clearTimeout(timer)
  }
}
