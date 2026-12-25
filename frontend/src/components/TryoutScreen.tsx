'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { apiGet, apiPost, formatRelativeTime } from '@/lib/api';

type TryoutList = {
  id: string;
  title: string;
  description: string | null;
  questionCount: number;
  scoringProfile: {
    name: string; regulationRef: string; durationMinutes: number;
    twkCount: number; tiuCount: number; tkpCount: number;
    minTwk: number; minTiu: number; minTkp: number; minTotal: number; notes: string | null;
  };
  myHistory: Array<{ totalScore: number | null; passed: boolean | null; submittedAt: string | null }>;
};

export function TryoutScreen() {
  const router = useRouter();
  const [items, setItems] = useState<TryoutList[]>([]);
  const [loading, setLoading] = useState(true);
  const [starting, setStarting] = useState('');
  const [error, setError] = useState('');

  async function load() {
    try {
      const { data } = await apiGet<TryoutList[]>('/api/v1/tryouts');
      setItems(data);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal memuat daftar tryout.');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { void load(); }, []);

  async function start(tryoutId: string) {
    setStarting(tryoutId);
    setError('');
    try {
      const { data } = await apiPost<{ id: string }>('/api/v1/tryout-attempts', { tryoutId });
      router.push(`/tryout/ujian/${data.id}`);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal memulai tryout.');
    } finally {
      setStarting('');
    }
  }

  return (
    <div className="space-y-4">
      <header>
        <h1 className="text-xl font-extrabold">Tryout SKD</h1>
        <p className="text-xs text-ink-500">Simulasi CAT berbatas waktu dengan penilaian sesuai profil regulasi aktif.</p>
      </header>
      {error && <p className="rounded-lg bg-brand-soft px-3 py-2 text-xs text-brand" role="alert">{error}</p>}
      {loading && <p className="py-8 text-center text-xs text-ink-500">Memuat paket tryout...</p>}
      {!loading && items.length === 0 && (
        <div className="rounded-2xl border border-line bg-card p-8 text-center text-sm text-ink-500">
          Belum ada tryout yang dipublikasikan admin.
        </div>
      )}
      {items.map((item) => (
        <article key={item.id} className="rounded-2xl border border-line bg-card p-5">
          <div className="flex items-start justify-between gap-3">
            <div>
              <h2 className="text-base font-bold">{item.title}</h2>
              <p className="mt-0.5 text-xs text-ink-500">{item.scoringProfile.name}</p>
            </div>
            <span className="rounded-full bg-brand-soft px-2.5 py-1 text-[11px] font-semibold text-brand">
              {item.scoringProfile.durationMinutes} menit
            </span>
          </div>
          {item.description && <p className="mt-2 text-xs leading-relaxed text-ink-700">{item.description}</p>}
          <div className="mt-3 grid grid-cols-3 gap-2 text-center text-xs">
            <div className="rounded-xl bg-subtle p-2"><p className="font-bold tabular-nums">{item.scoringProfile.twkCount}</p><p className="text-[10px] text-ink-500">TWK</p></div>
            <div className="rounded-xl bg-subtle p-2"><p className="font-bold tabular-nums">{item.scoringProfile.tiuCount}</p><p className="text-[10px] text-ink-500">TIU</p></div>
            <div className="rounded-xl bg-subtle p-2"><p className="font-bold tabular-nums">{item.scoringProfile.tkpCount}</p><p className="text-[10px] text-ink-500">TKP</p></div>
          </div>
          <p className="mt-2 text-[11px] text-ink-500">
            Ambang batas: TWK {item.scoringProfile.minTwk} · TIU {item.scoringProfile.minTiu} · TKP {item.scoringProfile.minTkp} · Total {item.scoringProfile.minTotal}
          </p>
          {item.scoringProfile.notes && (
            <p className="mt-1 text-[10px] text-ink-500">{item.scoringProfile.notes}</p>
          )}
          {(item.myHistory ?? []).length > 0 && (
            <div className="mt-3 rounded-xl bg-subtle p-3 text-xs">
              <p className="font-semibold">Riwayat terakhir</p>
              {item.myHistory.slice(0, 3).map((h, i) => (
                <p key={i} className="text-ink-500">
                  Nilai {h.totalScore ?? '-'} · {h.passed ? 'Memenuhi ambang batas' : 'Belum memenuhi'} · {h.submittedAt ? formatRelativeTime(h.submittedAt) : ''}
                </p>
              ))}
            </div>
          )}
          <div className="mt-4 flex gap-2">
            <button type="button" onClick={() => void start(item.id)} disabled={starting === item.id}
              className="flex-1 rounded-xl bg-brand py-2.5 text-xs font-semibold text-white hover:bg-brand-hover disabled:opacity-60">
              {starting === item.id ? 'Menyiapkan soal...' : 'Mulai Tryout'}
            </button>
            <Link href="/dashboard" className="rounded-xl border border-line px-4 py-2.5 text-xs font-semibold text-ink-700">
              Dashboard
            </Link>
          </div>
        </article>
      ))}
    </div>
  );
}
