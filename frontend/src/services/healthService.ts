import { http } from './httpClient';

export interface HealthStatus {
  status: string;
  db: 'ok' | 'down';
  version: string;
}

/** Kiểm tra tình trạng backend: GET /health */
export const healthService = {
  check(signal?: AbortSignal): Promise<HealthStatus> {
    return http.get<HealthStatus>('/health', { signal });
  },
};
