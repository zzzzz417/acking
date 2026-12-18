import { normalizeApiBaseUrl } from '../../../config/env.mts'

/** Contains validated client configuration injected by Vite at build time. */
export const config = Object.freeze({
  /** API prefix without a trailing slash, for use by the request layer. */
  apiBaseUrl: normalizeApiBaseUrl(import.meta.env.VITE_API_BASE_URL),
})
