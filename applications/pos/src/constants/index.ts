export const CORE_API_URL =
  ((import.meta as any).env?.VITE_CORE_API_URL as string) || 'http://localhost:8080';

export const DEFAULT_REGISTER_CODE = 'POS-REG-01';
export const API_TIMEOUT_MS = 5000;
