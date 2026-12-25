'use client';

import { useEffect, useState } from 'react';
import { API_BASE, apiGet } from '@/lib/api';

const LABELS: Record<string, string> = {
  google: 'Google',
  discord: 'Discord',
  facebook: 'Facebook',
};

export function OAuthButtons() {
  const [providers, setProviders] = useState<string[]>([]);
  const [baseUrl, setBaseUrl] = useState(API_BASE);

  useEffect(() => {
    void apiGet<{ providers: string[]; baseUrl: string }>('/api/v1/auth/oauth/providers')
      .then(({ data }) => {
        setProviders(data.providers);
        setBaseUrl(API_BASE || data.baseUrl);
      })
      .catch(() => {});
  }, []);

  if (providers.length === 0) return null;

  return (
    <div className="mt-5 border-t border-line pt-4">
      <p className="mb-3 text-center text-[11px] text-ink-500">atau lanjut dengan</p>
      <div className="space-y-2">
        {providers.map((p) => (
          <a
            key={p}
            href={`${baseUrl}/api/v1/auth/oauth/${p}/start`}
            className="flex w-full items-center justify-center rounded-xl border border-line bg-card px-4 py-2.5 text-sm font-semibold text-ink hover:bg-subtle"
          >
            {LABELS[p] ?? p}
          </a>
        ))}
      </div>
    </div>
  );
}
