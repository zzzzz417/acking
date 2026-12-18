import { ApiError, request } from './http'

/** Identifies the client application and the redirect URI that started the login. */
export interface ClientContext {
  clientId: string
  /** Must exactly match an active redirect URI registered for the client. */
  redirectUri: string
}

/** Contains the credentials for an email and password login. */
export interface PasswordCredentials {
  email: string
  password: string
}

/** Describes the authorization result used to redirect back to the client. */
export interface AuthGrant {
  /** One-time authorization code that the client backend redeems. */
  authCode: string
  /** Redirect URI validated by the identity service. */
  redirectUri: string
}

/** Mirrors the backend LoginWithPasswordResponse JSON. */
interface AuthGrantPayload {
  auth_code: string
  redirect_uri: string
}

/** Converts a response payload and rejects with a `parse` ApiError when fields are missing. */
function toGrant(payload: AuthGrantPayload | null): AuthGrant {
  if (!payload?.auth_code || !payload.redirect_uri) {
    throw new ApiError('parse', 200, 'Missing authorization code')
  }
  return { authCode: payload.auth_code, redirectUri: payload.redirect_uri }
}

/**
 * Logs in with email and password. On success the identity service also sets the
 * HttpOnly session cookie, which {@link loginWithSession} reuses on later visits.
 *
 * The backend answers 400 for an unknown client or redirect URI, 401 for wrong
 * credentials, and 403 for a disabled user; these reject as `http` ApiErrors.
 */
export async function loginWithPassword(
  credentials: PasswordCredentials,
  client: ClientContext,
): Promise<AuthGrant> {
  const payload = await request<AuthGrantPayload | null>('/auth/login/password', {
    method: 'POST',
    body: {
      identifier: credentials.email,
      identifier_type: 'email',
      password: credentials.password,
      client_id: client.clientId,
      redirect_uri: client.redirectUri,
    },
  })
  return toGrant(payload)
}

/**
 * Requests an authorization code using the existing session cookie, without a password.
 * It rejects with a 401 `http` ApiError when there is no valid session.
 */
export async function loginWithSession(client: ClientContext): Promise<AuthGrant> {
  const payload = await request<AuthGrantPayload | null>('/auth/login/session', {
    method: 'POST',
    body: { client_id: client.clientId, redirect_uri: client.redirectUri },
  })
  return toGrant(payload)
}
