import { CORE_API_URL } from '../constants';

export interface ApiEnvelope<T = unknown> {
  success: boolean;
  message: string;
  data: T;
  meta: Record<string, unknown> | null;
  error: { code: string; message: string; details?: unknown } | null;
  requestId: string;
}

export interface ApiResult<T = unknown> {
  ok: boolean;
  status: number;
  body: ApiEnvelope<T>;
}

export async function apiRequest<T>(
  path: string,
  init: RequestInit = {},
  timeoutMs = 5000
): Promise<ApiResult<T>> {
  const url = path.startsWith('http') ? path : `${CORE_API_URL}${path}`;
  const signal = init.signal ?? (typeof AbortSignal !== 'undefined' && 'timeout' in AbortSignal ? AbortSignal.timeout(timeoutMs) : undefined);
  const res = await fetch(url, {
    ...init,
    signal,
    headers: {
      'Content-Type': 'application/json',
      ...(init.headers || {}),
    },
  });
  const body = (await res.json()) as ApiEnvelope<T>;
  return { ok: res.ok, status: res.status, body };
}

export async function apiFetch<T>(
  path: string,
  init: RequestInit = {},
  timeoutMs = 5000
): Promise<ApiEnvelope<T>> {
  const { body } = await apiRequest<T>(path, init, timeoutMs);
  return body;
}

export { CORE_API_URL };
