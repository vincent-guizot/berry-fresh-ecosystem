import { CORE_API_URL } from '../constants';

export interface ApiEnvelope<T = unknown> {
  success: boolean;
  message: string;
  data: T;
  meta: Record<string, unknown> | null;
  error: { code: string; message: string; details?: unknown } | null;
  requestId: string;
}

export async function apiFetch<T>(path: string, init?: RequestInit): Promise<ApiEnvelope<T>> {
  const url = path.startsWith('http') ? path : `${CORE_API_URL}${path}`;
  const res = await fetch(url, {
    ...init,
    headers: {
      'Content-Type': 'application/json',
      ...(init?.headers || {}),
    },
  });
  return res.json();
}

export { CORE_API_URL };
