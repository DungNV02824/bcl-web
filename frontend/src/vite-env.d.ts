/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** Tên ứng dụng hiển thị trên giao diện. */
  readonly VITE_APP_NAME: string;
  /** Base URL của API, mặc định `/api/v1`. */
  readonly VITE_API_BASE_URL: string;
  /** Môi trường chạy ứng dụng. */
  readonly VITE_APP_ENV: 'development' | 'staging' | 'production';
}

interface ImportMeta {
  readonly env: ImportMetaEnv;
}

/** Phiên bản FE (từ package.json), được inject bởi `define` trong vite.config.ts. */
declare const __APP_VERSION__: string;
