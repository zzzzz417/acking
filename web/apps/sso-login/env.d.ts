/// <reference types="vite/client" />

/** Declares client-visible configuration validated before the app starts. */
interface ImportMetaEnv {
  /** API prefix, either /api or an absolute HTTP(S) URL ending in /api. */
  readonly VITE_API_BASE_URL: string
}
