'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Award } from 'lucide-react';
import { apiGet, formatRelativeTime } from '@/lib/api';

type Dashboard = {
  summary: {
    questionsAnswered: number; accuracy: number | null; tryoutsSubmitted: number;
    postsCreated: number; followers: number; interactionsReceived: number; todayQuestions: number; streak: number;
  };
  scoreHistory: number[];
  projectedScore: number;
  badges: Array<{ name: string; description: string }>;
  lastTryout: {
    id: string; totalScore: number | null; passed: boolean | null; submittedAt: string | null;
    tryout: { title: string };
  } | null;
  subtestStats: Array<{ section: string; total: number; correct: number; accuracy: number | null }>;
  goal: { dailyQuestionTarget: number; targetTotalScore: number | null };
  activity: Array<{ date: string; questionsAnswered: number }>;
  recommendations: Array<{ title: string; description: string; href: string }>;
};

export function DashboardScreen() {
  const [data, setData] = useState<Dashboard | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    void apiGet<Dashboard>('/api/v1/dashboard')
      .then(({ data }) => setData(data))
      .catch((e) => setError(e instanceof Error ? e.message : 'Gagal memuat dashboard.'));
  }, []);

  if (!data) return <p className="py-10 text-center text-sm text-ink-500">{error || 'Memuat dashboard...'}</p>;

  const maxActivity = Math.max(1, ...data.activity.map((a) => a.questionsAnswered));

  return (
    <div className="space-y-5">
      <header>
        <h1 className="text-xl font-extrabold">Dashboard Belajar</h1>
        <p className="text-xs text-ink-500">Pantau progres, nilai, dan semangat komunitasmu.</p>
      </header>

      <div className="grid grid-cols-2 gap-3 md:grid-cols-5">
        {([
          ['Soal dikerjakan', data.summary.questionsAnswered],
          ['Akurasi', data.summary.accuracy === null ? '-' : `${data.summary.accuracy}%`],
          ['Tryout selesai', data.summary.tryoutsSubmitted],
          ['Hari ini', data.summary.todayQuestions],
          ['Streak', `${data.summary.streak} hr`],
        ] as const).map(([label, value]) => (
          <div key={label} className="rounded-2xl border border-line bg-card p-4">
            <p className="text-[11px] text-ink-500">{label}</p>
            <p className="mt-1 text-2xl font-extrabold tabular-nums">{value}</p>
          </div>
        ))}
      </div>

      {data.lastTryout && (
        <div className="rounded-2xl border border-line bg-card p-5">
          <p className="text-xs text-ink-500">Nilai tryout terakhir · {data.lastTryout.submittedAt ? formatRelativeTime(data.lastTryout.submittedAt) : ''}</p>
          <div className="mt-1 flex items-baseline justify-between">
            <p className="text-3xl font-extrabold tabular-nums text-brand">{data.lastTryout.totalScore ?? 0}</p>
            <span className="text-xs font-semibold">{data.lastTryout.passed ? 'Memenuhi ambang batas' : 'Belum memenuhi'}</span>
          </div>
          <p className="mt-1 text-xs text-ink-700">{data.lastTryout.tryout.title}</p>
        </div>
      )}

      <section className="rounded-2xl border border-line bg-card p-5">
        <h2 className="text-sm font-bold">Statistik per Subtes</h2>
        {data.subtestStats.length === 0 ? (
          <p className="mt-3 text-xs leading-relaxed text-ink-500">
            Belum ada jawaban latihan. Kerjakan soal dari{' '}
            <Link href="/bank-soal" className="font-semibold text-brand hover:underline">Bank Soal</Link>{' '}
            agar akurasi TWK, TIU, dan TKP muncul di sini.
          </p>
        ) : (
        <div className="mt-3 space-y-3">
          {data.subtestStats.map((s) => (
            <div key={s.section}>
              <div className="flex justify-between text-xs">
                <span className="font-semibold">{s.section}</span>
                <span className="text-ink-500">{s.correct}/{s.total} benar {s.accuracy !== null ? `(${s.accuracy}%)` : ''}</span>
              </div>
              <div className="mt-1 h-2 overflow-hidden rounded-full bg-subtle">
                <div className="h-full rounded-full bg-brand" style={{ width: `${s.accuracy ?? 0}%` }} />
              </div>
            </div>
          ))}
        </div>
        )}
      </section>

      <section className="rounded-2xl border border-line bg-card p-5">
        <h2 className="text-sm font-bold">Target harian · {data.goal.dailyQuestionTarget} soal</h2>
        {data.activity.length === 0 ? (
          <p className="mt-2 text-xs text-ink-500">Mulai latihan untuk melihat grafik aktivitasmu.</p>
        ) : (
          <div className="mt-4 flex h-24 items-end gap-1">
            {data.activity.slice(0, 14).reverse().map((a) => (
              <div key={a.date} className="flex flex-1 flex-col items-center gap-1" title={`${a.date}: ${a.questionsAnswered} soal`}>
                <div className="w-full rounded-t bg-brand" style={{ height: `${Math.max(4, (a.questionsAnswered / maxActivity) * 80)}px` }} />
              </div>
            ))}
          </div>
        )}
      </section>

      <section className="rounded-2xl border border-line bg-card p-5">
        <h2 className="text-sm font-bold">Aktivitas Komunitas</h2>
        <p className="mt-1 text-xs text-ink-500">
          {data.summary.postsCreated} postingan · {data.summary.followers} pengikut · {data.summary.interactionsReceived} interaksi diterima
        </p>
      </section>

      {(data.scoreHistory.length > 0 || data.badges.length > 0) && (
        <section className="rounded-2xl border border-line bg-card p-5">
          <h2 className="text-sm font-bold">Analitik & Pencapaian</h2>
          {data.scoreHistory.length > 0 && (
            <p className="mt-2 text-xs text-ink-700">
              Riwayat skor tryout: {data.scoreHistory.join(' → ')} · Estimasi berikutnya ≈ <strong>{data.projectedScore}</strong>
              <span className="ml-1 text-ink-500">(proyeksi tren sederhana, bukan jaminan hasil)</span>
            </p>
          )}
          {data.badges.length > 0 && (
            <div className="mt-3 flex flex-wrap gap-2">
              {data.badges.map((b) => (
                <span key={b.name} title={b.description} className="rounded-full bg-brand-soft px-3 py-1 text-[11px] font-semibold text-brand">
                  <Award size={12} className="mr-1 inline" aria-hidden="true" />{b.name}
                </span>
              ))}
            </div>
          )}
        </section>
      )}

      <section className="space-y-2">
        <h2 className="text-sm font-bold">Rekomendasi untukmu</h2>
        {data.recommendations.map((r) => (
          <Link key={r.title} href={r.href} className="block rounded-2xl border border-line bg-card p-4 hover:bg-subtle">
            <p className="text-sm font-bold">{r.title}</p>
            <p className="mt-0.5 text-xs text-ink-500">{r.description}</p>
          </Link>
        ))}
      </section>
    </div>
  );
}
