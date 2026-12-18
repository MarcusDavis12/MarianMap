/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Base URL of the MarianMap API, e.g. `http://localhost:8080`. */
  readonly VITE_API_URL?: string
  /** When `"true"`, the app serves bundled fixture data instead of calling the API. */
  readonly VITE_USE_MOCKS?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
