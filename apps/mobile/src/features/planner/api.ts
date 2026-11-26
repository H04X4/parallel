import type { AuthResult, Tokens } from '@parallel/types';
import { Platform } from 'react-native';

const base = process.env.EXPO_PUBLIC_API_URL ??
  (Platform.OS === 'web' ? '' : 'http://127.0.0.1:8080');
const storageKey = 'parallel.guest.v1';
let tokens: Tokens | null = null;
let sessionRequest: Promise<Tokens> | null = null;

export class APIError extends Error {
  constructor(message: string, readonly status: number) {
    super(message);
  }
}

export async function request<T>(
  path: string,
  options: RequestInit = {},
  access?: string,
): Promise<T> {
  const headers = new Headers(options.headers);
  if (options.body) headers.set('Content-Type', 'application/json');
  if (access) headers.set('Authorization', `Bearer ${access}`);
  let response: Response;
  try {
    response = await fetch(`${base}/api/v1${path}`, {
      ...options,
      headers,
      signal: options.signal ?? AbortSignal.timeout(33_000),
    });
  } catch (error) {
    if (options.signal?.aborted) throw error;
    throw new APIError('Нет связи с приложением. Проверьте подключение и повторите попытку.', 0);
  }
  const payload = await response.json().catch(() => null);
  if (!response.ok || !payload?.data) {
    throw new APIError(payload?.error?.message ?? 'Сервис временно недоступен.', response.status);
  }
  return payload.data as T;
}

function getStored(): Tokens | null {
  if (tokens) return tokens;
  try {
    return JSON.parse(globalThis.sessionStorage?.getItem(storageKey) ?? 'null') as Tokens | null;
  } catch {
    return null;
  }
}

function store(value: Tokens) {
  tokens = value;
  try {
    globalThis.sessionStorage?.setItem(storageKey, JSON.stringify(value));
  } catch {
    // In restricted browsing modes, keep the session in memory.
  }
}

function ensureSession(force: boolean) {
  if (sessionRequest) return sessionRequest;
  const existing = getStored();
  if (!force && existing && Date.parse(existing.expires_at) > Date.now() + 15_000) {
    return Promise.resolve(existing);
  }
  sessionRequest = (async () => {
    if (existing) {
      try {
        const refreshed = await request<{ tokens: Tokens }>('/auth/refresh', {
          method: 'POST',
          body: JSON.stringify({ refresh_token: existing.refresh_token }),
        });
        store(refreshed.tokens);
        return refreshed.tokens;
      } catch (error) {
        if (!(error instanceof APIError) || ![400, 401, 404].includes(error.status)) throw error;
      }
    }
    const guest = await request<AuthResult>('/auth/guest', { method: 'POST' });
    store(guest.tokens);
    return guest.tokens;
  })().finally(() => { sessionRequest = null; });
  return sessionRequest;
}

export async function privateRequest<T>(path: string, options?: RequestInit): Promise<T> {
  const session = await ensureSession(false);
  try {
    return await request<T>(path, options, session.access_token);
  } catch (error) {
    if (!(error instanceof APIError) || error.status !== 401) throw error;
    const refreshed = await ensureSession(true);
    return request<T>(path, options, refreshed.access_token);
  }
}
