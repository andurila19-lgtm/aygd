export const API_BASE =
  import.meta.env.PUBLIC_API_URL || 'https://api.testbyreaksy.my.id';

export function getToken(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem('aygd_token');
}

export function getUserRole(): string | null {
  if (typeof window === 'undefined') return null;
  return localStorage.getItem('aygd_role');
}

export function setAuth(token: string, role: string, email?: string) {
  localStorage.setItem('aygd_token', token);
  localStorage.setItem('aygd_role', role);
  if (email) localStorage.setItem('aygd_email', email);
}

export function clearAuth() {
  localStorage.removeItem('aygd_token');
  localStorage.removeItem('aygd_role');
  localStorage.removeItem('aygd_email');
}

export async function apiFetch<T = any>(
  path: string,
  options: RequestInit = {}
): Promise<T> {
  const token = getToken();
  const headers = new Headers(options.headers || {});

  if (token && !headers.has('Authorization')) {
    headers.set('Authorization', `Bearer ${token}`);
  }

  if (
    options.body &&
    !(options.body instanceof FormData) &&
    !headers.has('Content-Type')
  ) {
    headers.set('Content-Type', 'application/json');
  }

  const res = await fetch(`${API_BASE}${path}`, {
    ...options,
    headers,
  });

  const contentType = res.headers.get('content-type') || '';
  const data = contentType.includes('application/json')
    ? await res.json().catch(() => ({}))
    : await res.text();

  if (!res.ok) {
    const msg =
      typeof data === 'object' && data && 'error' in data
        ? String((data as any).error)
        : `Permintaan gagal (${res.status})`;
    throw new Error(msg);
  }

  return data as T;
}
