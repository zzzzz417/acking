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

/** Contains the credentials for an email verification-code login. */
export interface CodeLoginCredentials {
  email: string
  verifyCode: string
}

/** Contains the fields required to register a new email account. */
export interface RegisterPayload {
  email: string
  verifyCode: string
  userName: string
  password: string
}

/** Contains the fields required to reset an account password with a verification code. */
export interface ResetPasswordPayload {
  email: string
  verifyCode: string
  newPassword: string
}

/** Email verification code scenes supported by the identity service. */
export type VerifyCodeScene = 'register' | 'login' | 'password'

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
 * Requests an email verification code for registration, login, or password reset.
 * For `login` and `password`, the backend returns 200 even when the email is not
 * registered to prevent account enumeration.
 */
export async function sendEmailVerifyCode(scene: VerifyCodeScene, email: string): Promise<void> {
  await request<null>(`/auth/sendCode/email/${scene}`, {
    method: 'POST',
    body: {
      identifier: email,
      identifier_type: 'email',
    },
  })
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
 * Logs in with an email address and a one-time verification code.
 * On success the identity service sets the HttpOnly session cookie and returns the grant.
 */
export async function loginWithCode(
  credentials: CodeLoginCredentials,
  client: ClientContext,
): Promise<AuthGrant> {
  const payload = await request<AuthGrantPayload | null>('/auth/login/code', {
    method: 'POST',
    body: {
      identifier: credentials.email,
      identifier_type: 'email',
      verify_code: credentials.verifyCode,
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

/**
 * Registers a new user account after verifying the email verification code.
 * Rejects with 401 for an invalid code and 409 when the email is already registered.
 */
export async function registerAccount(payload: RegisterPayload): Promise<void> {
  await request<null>('/auth/register', {
    method: 'POST',
    body: {
      identifier: payload.email,
      identifier_type: 'email',
      verify_code: payload.verifyCode,
      user_name: payload.userName,
      password: payload.password,
    },
  })
}

/**
 * Resets an account password using a verification code and revokes existing sessions.
 */
export async function resetPassword(payload: ResetPasswordPayload): Promise<void> {
  await request<null>('/auth/password/reset', {
    method: 'POST',
    body: {
      identifier: payload.email,
      identifier_type: 'email',
      verify_code: payload.verifyCode,
      new_password: payload.newPassword,
    },
  })
}
