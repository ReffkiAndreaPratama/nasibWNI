'use client';

import { useState, type FormEvent } from 'react';
import Link from 'next/link';
import { OAuthButtons } from '@/components/OAuthButtons';

export default function RegisterPage() {
  const [status, setStatus] = useState<'idle' | 'loading' | 'done' | 'error'>('idle');
  const [message, setMessage] = useState('');

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setStatus('loading');
    setMessage('');
    const form = new FormData(event.currentTarget);
    try {
      const response = await fetch('/api/v1/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          email: form.get('email'),
          username: form.get('username'),
          displayName: form.get('displayName'),
          password: form.get('password'),
        }),
      });
      const payload = await response.json();
      if (!response.ok) {
        setStatus('error');
        setMessage(payload.error?.message ?? 'Pendaftaran gagal.');
        return;
      }
      setStatus('done');
      setMessage('Akun dibuat! Cek email untuk verifikasi, lalu masuk.');
    } catch {
      setStatus('error');
      setMessage('Koneksi bermasalah. Coba lagi.');
    }
  }

  return (
    <>
      <h1 className="text-xl font-bold">Mulai berjuang bersama</h1>
      <p className="mt-1 text-sm text-ink-500">Buat akun nasibWNI untuk latihan dan bergabung di komunitas.</p>

      {status === 'done' ? (
        <div className="mt-6 rounded-xl bg-success-soft p-4 text-sm text-success" role="status">
          {message}
          <div className="mt-3">
            <Link href="/login" className="font-semibold underline">
              Ke halaman masuk
            </Link>
          </div>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="mt-6 space-y-4">
          <div>
            <label htmlFor="displayName" className="block text-sm font-medium">Nama tampilan</label>
            <input id="displayName" name="displayName" required minLength={2} maxLength={50}
              className="mt-1 w-full rounded-[8px] border border-line bg-subtle px-3 py-2.5 text-sm" />
          </div>
          <div>
            <label htmlFor="username" className="block text-sm font-medium">Username</label>
            <input id="username" name="username" required pattern="[a-z0-9_]{3,20}"
              placeholder="calon_asn_2027"
              className="mt-1 w-full rounded-[8px] border border-line bg-subtle px-3 py-2.5 text-sm" />
          </div>
          <div>
            <label htmlFor="email" className="block text-sm font-medium">Email</label>
            <input id="email" name="email" type="email" required
              className="mt-1 w-full rounded-[8px] border border-line bg-subtle px-3 py-2.5 text-sm" />
          </div>
          <div>
            <label htmlFor="password" className="block text-sm font-medium">Password</label>
            <input id="password" name="password" type="password" required minLength={10}
              className="mt-1 w-full rounded-[8px] border border-line bg-subtle px-3 py-2.5 text-sm" />
            <p className="mt-1 text-xs text-ink-500">Minimal 10 karakter.</p>
          </div>
          {status === 'error' && (
            <p className="rounded-lg bg-brand-soft px-3 py-2 text-sm text-brand" role="alert">{message}</p>
          )}
          <button type="submit" disabled={status === 'loading'}
            className="w-full rounded-xl bg-brand px-4 py-3 text-sm font-semibold text-white hover:bg-brand-hover disabled:opacity-60">
            {status === 'loading' ? 'Membuat akun...' : 'Daftar'}
          </button>
        </form>
      )}
      <OAuthButtons />
      <p className="mt-5 text-center text-sm text-ink-500">
        Sudah punya akun?{' '}
        <Link href="/login" className="font-semibold text-brand hover:underline">Masuk</Link>
      </p>
    </>
  );
}
