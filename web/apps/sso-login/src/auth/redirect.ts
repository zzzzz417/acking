import type { AuthGrant, ClientContext } from '@/api/auth'

/** Holds the client parameters that a client application appends when it opens the login page. */
export interface LoginParams extends ClientContext {
  /** Opaque value returned unchanged to the client for CSRF protection; may be absent. */
  state?: string
}

/** Query parameter names that carry the grant back to the client redirect URI. */
const AUTH_CODE_PARAM = 'auth_code'
const STATE_PARAM = 'state'

/** Returns the URL when value is an absolute http(s) URL, otherwise undefined. */
function parseHttpUrl(value: string): URL | undefined {
  try {
    const url = new URL(value)
    return url.protocol === 'http:' || url.protocol === 'https:' ? url : undefined
  } catch {
    return undefined
  }
}

/**
 * Reads `client_id`, `redirect_uri`, and the optional `state` from a query string.
 * Missing or invalid values are preserved as-is so the login page can still render
 * and let the identity service validate them on submit.
 */
export function readLoginParams(search: string): LoginParams {
  const query = new URLSearchParams(search)
  return {
    clientId: query.get('client_id')?.trim() ?? '',
    redirectUri: query.get('redirect_uri')?.trim() ?? '',
    state: query.get('state') ?? undefined,
  }
}

/**
 * Builds the client callback URL from a grant. Only the redirect URI echoed by the
 * identity service is used, never the raw query value, so the browser cannot be sent
 * to an unregistered address. Existing query parameters on the URI are preserved.
 */
export function buildClientRedirect(grant: AuthGrant, state?: string): string {
  const url = parseHttpUrl(grant.redirectUri)
  if (!url) {
    throw new Error('Identity service returned an invalid redirect URI')
  }
  url.searchParams.set(AUTH_CODE_PARAM, grant.authCode)
  if (state !== undefined) {
    url.searchParams.set(STATE_PARAM, state)
  }
  return url.href
}
