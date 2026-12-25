'use client';

import { useEffect, useState, type FormEvent } from 'react';
import Link from 'next/link';
import { apiPost } from '@/lib/api';
import { OAuthButtons } from '@/components/OAuthButtons';

export default function LoginPage() {
  const [status, setStatus] = useState<'idle' | 'loading' | 'error'>('idle');
  const [message, setMessage] = useState('');
  const [oauthError, setOauthError] = useState('');

  useEffect(() => {
    setOauthError(new URLSearchParams(window.location.search).get('error') ?? '');
  }, []);

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setStatus('loading');
    setMessage('');
    const form = new FormData(event.currentTarget);
    try {
      await apiPost('/api/v1/auth/login', {
        identifier: form.get('identifier'),
        password: form.get('password'),
      });
      window.location.href = '/beranda';
    } catch {
      setStatus('error');
      setMessage('Tidak dapat masuk saat ini. Coba lagi.');
    }
  }

  return (
    <>
      <h1 className="text-xl font-bold">Selamat datang kembali</h1>
      <p className="mt-1 text-sm text-ink-500">Lanjutkan perjuangan belajar SKD-mu.</p>
      <form onSubmit={handleSubmit} className="mt-6 space-y-4">
        <div>
          <label htmlFor="identifier" className="block text-sm font-medium">Email atau username</label>
          <input id="identifier" name="identifier" required
            className="mt-1 w-full rounded-[8px] border border-line bg-subtle px-3 py-2.5 text-sm" />
        </div>
        <div>
          <label htmlFor="password" className="block text-sm font-medium">Password</label>
          <input id="password" name="password" type="password" required
            className="mt-1 w-full rounded-[8px] border border-line bg-subtle px-3 py-2.5 text-sm" />
        </div>
        {status === 'error' && (
          <p className="rounded-lg bg-brand-soft px-3 py-2 text-sm text-brand" role="alert">{message}</p>
        )}
        <button type="submit" disabled={status === 'loading'}
          className="w-full rounded-xl bg-brand px-4 py-3 text-sm font-semibold text-white hover:bg-brand-hover disabled:opacity-60">
          {status === 'loading' ? 'Memeriksa...' : 'Masuk'}
        </button>
      </form>
      <OAuthButtons />
      {oauthError && (
        <p className="mt-3 rounded-lg bg-brand-soft px-3 py-2 text-xs text-brand" role="alert">
          Login OAuth gagal ({oauthError}). Coba lagi.
        </p>
      )}
      <p className="mt-5 text-center text-sm text-ink-500">
        Belum punya akun?{' '}
        <Link href="/register" className="font-semibold text-brand hover:underline">Daftar</Link>
      </p>
    </>
  );
}
