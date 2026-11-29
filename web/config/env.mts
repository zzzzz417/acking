/** Returns a required environment value without surrounding whitespace or trailing slashes. */
function requiredValue(value: string | undefined, name: string): string {
  const normalized = value?.trim().replace(/\/+$/, '')
  if (!normalized) {
    throw new Error(`${name} is required. Set it in the app's .env or build environment.`)
  }
  return normalized
}

/** Parses an absolute HTTP(S) URL without credentials, query parameters, or a fragment. */
function parseHttpUrl(value: string, name: string): URL {
  let url: URL
  try {
    url = new URL(value)
  } catch {
    throw new Error(`${name} must be an absolute HTTP(S) URL.`)
  }

  if (
    !/^https?:\/\//.test(value) ||
    /[\s\\?#]/.test(value) ||
    url.username ||
    url.password
  ) {
    throw new Error(`${name} must be an HTTP(S) URL without credentials, query parameters, or a fragment.`)
  }
  return url
}

/** Validates /api or an absolute HTTP(S) URL ending in /api and removes trailing slashes. */
export function normalizeApiBaseUrl(value: string | undefined): string {
  const normalized = requiredValue(value, 'VITE_API_BASE_URL')
  if (normalized === '/api') {
    return normalized
  }

  const url = parseHttpUrl(normalized, 'VITE_API_BASE_URL')
  if (!url.pathname.endsWith('/api')) {
    throw new Error('VITE_API_BASE_URL must include the /api prefix at the end of its path.')
  }
  return url.href
}

/** Validates a development proxy origin; /api is preserved from the incoming request. */
export function normalizeProxyTarget(value: string | undefined): string {
  const normalized = requiredValue(value, 'DEV_API_PROXY_TARGET')
  const url = parseHttpUrl(normalized, 'DEV_API_PROXY_TARGET')
  if (url.pathname !== '/') {
    throw new Error('DEV_API_PROXY_TARGET must contain only an origin, without /api or another path.')
  }
  return url.origin
}
