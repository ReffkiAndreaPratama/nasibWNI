export const API_BASE = process.env.NEXT_PUBLIC_API_URL ?? '';

function endpoint(path: string): string {
  return API_BASE + path;
}

export class ApiClientError extends Error {
  constructor(public readonly code: string, message: string, public readonly status: number) {
    super(message);
    this.name = 'ApiClientError';
  }
}

type Envelope<T> = { data: T; meta?: { cursor?: string | null; hasMore?: boolean } };

/** Backend Go mengembalikan banyak kolom snake_case dari SQL; normalisasi ke camelCase untuk UI. */
function toCamel(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(toCamel);
  if (value !== null && typeof value === 'object') {
    const out: Record<string, unknown> = {};
    for (const [key, val] of Object.entries(value as Record<string, unknown>)) {
      const camel = key.startsWith('_') ? key : key.replace(/_([a-z0-9])/g, (_, c: string) => c.toUpperCase());
      out[camel] = toCamel(val);
    }
    return out;
  }
  return value;
}

export async function apiRequest<T>(
  url: string,
  options: RequestInit = {},
): Promise<{ data: T; meta?: { cursor?: string | null; hasMore?: boolean } }> {
  const response = await fetch(endpoint(url), {
    ...options,
    credentials: 'include',
    headers: {
      ...(options.body ? { 'Content-Type': 'application/json' } : {}),
      ...options.headers,
    },
  });
  const payload = (await response.json().catch(() => null)) as Envelope<T> | { error?: { code: string; message: string } } | null;
  if (!response.ok) {
    const error = payload && 'error' in payload ? payload.error : undefined;
    throw new ApiClientError(error?.code ?? 'REQUEST_FAILED', error?.message ?? 'Permintaan gagal.', response.status);
  }
  return toCamel(payload) as Envelope<T>;
}

/** URL media selalu mengarah ke API (produksi: same-origin lewat Caddy, dev: localhost:8081). */
export function mediaUrl(key: string): string {
  return endpoint(`/api/v1/media/${key}`);
}

export function apiGet<T>(url: string) {
  return apiRequest<T>(url);
}

export function apiPost<T>(url: string, body?: unknown, headers?: HeadersInit) {
  return apiRequest<T>(url, {
    method: 'POST',
    ...(body !== undefined ? { body: JSON.stringify(body) } : {}),
    headers,
  });
}

export function apiPatch<T>(url: string, body: unknown) {
  return apiRequest<T>(url, { method: 'PATCH', body: JSON.stringify(body) });
}

export function apiPut<T>(url: string, body: unknown) {
  return apiRequest<T>(url, { method: 'PUT', body: JSON.stringify(body) });
}

export function apiDelete<T>(url: string) {
  return apiRequest<T>(url, { method: 'DELETE' });
}

export function formatRelativeTime(iso: string): string {
  const diff = Date.now() - Date.parse(iso);
  const minutes = Math.floor(diff / 60_000);
  if (minutes < 1) return 'baru saja';
  if (minutes < 60) return `${minutes} mnt lalu`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours} jam lalu`;
  const days = Math.floor(hours / 24);
  if (days < 30) return `${days} hari lalu`;
  return new Date(iso).toLocaleDateString('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });
}
