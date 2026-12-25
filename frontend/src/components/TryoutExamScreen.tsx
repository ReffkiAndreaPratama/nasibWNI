'use client';

import { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { Flag } from 'lucide-react';
import { apiGet, apiPost, apiPut, formatRelativeTime } from '@/lib/api';

type ExamAnswer = {
  questionId: string;
  section: 'TWK' | 'TIU' | 'TKP';
  stem: string;
  options: Array<{ key: string; text: string }>;
  chosenKey: string | null;
  scoreAwarded: number;
  isFlagged: boolean;
  correctKey?: string;
  explanation?: string;
};
type Attempt = {
  id: string;
  status: 'IN_PROGRESS' | 'SUBMITTED' | 'EXPIRED';
  title: string;
  expiresAt: string;
  submittedAt: string | null;
  scores: {
    twk: number | null; tiu: number | null; tkp: number | null; total: number | null;
    passed: boolean | null;
    thresholds: { name: string; minTwk: number; minTiu: number; minTkp: number; minTotal: number };
  } | null;
  answers: ExamAnswer[];
};

function formatClock(ms: number): string {
  const total = Math.max(0, Math.floor(ms / 1000));
  const h = Math.floor(total / 3600);
  const m = Math.floor((total % 3600) / 60);
  const s = total % 60;
  return `${String(h).padStart(2, '0')}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`;
}

export function TryoutExamScreen({ attemptId }: { attemptId: string }) {
  const [attempt, setAttempt] = useState<Attempt | null>(null);
  const [index, setIndex] = useState(0);
  const [remaining, setRemaining] = useState(0);
  const [showGrid, setShowGrid] = useState(false);
  const [error, setError] = useState('');
  const [submitting, setSubmitting] = useState(false);

  const load = useCallback(async () => {
    try {
      const { data } = await apiGet<Attempt>(`/api/v1/tryout-attempts/${attemptId}`);
      setAttempt(data);
      setRemaining(Date.parse(data.expiresAt) - Date.now());
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Sesi tryout tidak ditemukan.');
    }
  }, [attemptId]);

  useEffect(() => { void load(); }, [load]);

  useEffect(() => {
    if (!attempt || attempt.status !== 'IN_PROGRESS') return;
    const timer = setInterval(() => {
      const ms = Date.parse(attempt.expiresAt) - Date.now();
      setRemaining(ms);
      if (ms <= 0) void load(); // sinkronisasi status dari server
    }, 1000);
    return () => clearInterval(timer);
  }, [attempt, load]);

  async function choose(key: string) {
    if (!attempt || attempt.status !== 'IN_PROGRESS') return;
    const answer = attempt.answers[index];
    if (!answer) return;
    try {
      await apiPut(`/api/v1/tryout-attempts/${attemptId}/answers/${answer.questionId}`, { chosenKey: key });
      setAttempt((prev) => prev ? {
        ...prev,
        answers: prev.answers.map((a, i) => (i === index ? { ...a, chosenKey: key } : a)),
      } : prev);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal menyimpan jawaban.');
    }
  }

  async function toggleFlag() {
    if (!attempt || attempt.status !== 'IN_PROGRESS') return;
    const answer = attempt.answers[index];
    if (!answer) return;
    const next = !answer.isFlagged;
    try {
      await apiPut(`/api/v1/tryout-attempts/${attemptId}/answers/${answer.questionId}`, { isFlagged: next });
      setAttempt((prev) => prev ? {
        ...prev,
        answers: prev.answers.map((a, i) => (i === index ? { ...a, isFlagged: next } : a)),
      } : prev);
    } catch {
      setError('Gagal menandai soal.');
    }
  }

  async function submit() {
    if (!window.confirm('Kumpulkan jawaban sekarang? Setelah dikumpulkan jawaban tidak dapat diubah.')) return;
    setSubmitting(true);
    setError('');
    try {
      await apiPost(`/api/v1/tryout-attempts/${attemptId}/submit`, {}, {
        'Idempotency-Key': crypto.randomUUID(),
      });
      await load();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal mengumpulkan jawaban.');
    } finally {
      setSubmitting(false);
    }
  }

  if (!attempt) return <p className="py-10 text-center text-sm text-ink-500">{error || 'Memuat ujian...'}</p>;

  if (attempt.status !== 'IN_PROGRESS') {
    const s = attempt.scores;
    return (
      <div className="space-y-4">
        <header>
          <h1 className="text-xl font-extrabold">Hasil Tryout</h1>
          <p className="text-xs text-ink-500">{attempt.title} · {attempt.status === 'EXPIRED' ? 'Waktu habis' : `Dikumpulkan ${attempt.submittedAt ? formatRelativeTime(attempt.submittedAt) : ''}`}</p>
        </header>
        {s && (
          <>
            <div className={`rounded-2xl border p-5 text-center ${s.passed ? 'border-success bg-success-soft' : 'border-line bg-card'}`}>
              <p className="text-4xl font-extrabold tabular-nums text-ink">{s.total ?? 0}</p>
              <p className="mt-1 text-xs font-semibold text-ink-700">
                {s.passed ? 'Memenuhi ambang batas profil ini' : 'Belum memenuhi ambang batas profil ini'}
              </p>
              <div className="mt-4 grid grid-cols-3 gap-2 text-xs">
                {([
                  ['TWK', s.twk, s.thresholds.minTwk],
                  ['TIU', s.tiu, s.thresholds.minTiu],
                  ['TKP', s.tkp, s.thresholds.minTkp],
                ] as const).map(([label, score, min]) => (
                  <div key={label} className="rounded-xl bg-card p-2">
                    <p className="font-bold tabular-nums">{label}: {score ?? 0}</p>
                    <p className="text-[10px] text-ink-500">min {min}</p>
                  </div>
                ))}
              </div>
            </div>
            <h2 className="text-sm font-bold">Pembahasan</h2>
            {attempt.answers.map((a, i) => (
              <article key={a.questionId} className="rounded-2xl border border-line bg-card p-4 text-sm">
                <p className="text-[11px] text-ink-500">Soal {i + 1} · {a.section} · Poin {a.scoreAwarded}</p>
                <p className="mt-1 whitespace-pre-wrap">{a.stem}</p>
                <p className="mt-2 text-xs text-ink-700">Jawabanmu: <strong>{a.chosenKey ?? '-'}</strong> · Kunci: <strong>{a.correctKey}</strong></p>
                <p className="mt-2 rounded-xl bg-subtle p-3 text-xs leading-relaxed">{a.explanation}</p>
              </article>
            ))}
          </>
        )}
        <div className="flex gap-2">
          <Link href="/tryout" className="flex-1 rounded-xl bg-brand py-3 text-center text-xs font-semibold text-white">Kembali ke Tryout</Link>
          <Link href="/dashboard" className="flex-1 rounded-xl border border-line bg-card py-3 text-center text-xs font-semibold">Dashboard</Link>
        </div>
      </div>
    );
  }

  const current = attempt.answers[index];
  const urgent = remaining < 3 * 60_000;
  const warning = remaining < 10 * 60_000;

  return (
    <div className="space-y-4">
      <div className="sticky top-0 z-30 -mx-4 flex items-center justify-between border-b border-line bg-card/95 px-4 py-3 backdrop-blur sm:-mx-6 sm:px-6">
        <div className="min-w-0">
          <p className="truncate text-xs font-bold">{attempt.title}</p>
          <p className={`font-mono text-lg font-bold tabular-nums ${urgent ? 'text-brand' : warning ? 'text-warning' : 'text-ink'}`}>
            {formatClock(remaining)}
          </p>
        </div>
        <div className="flex gap-2">
          <button type="button" onClick={() => setShowGrid((v) => !v)} className="rounded-xl border border-line px-3 py-2 text-xs font-semibold">
            Nomor
          </button>
          <button type="button" onClick={() => void submit()} disabled={submitting}
            className="rounded-xl bg-brand px-3 py-2 text-xs font-semibold text-white disabled:opacity-60">
            {submitting ? 'Mengirim...' : 'Kumpulkan'}
          </button>
        </div>
      </div>

      {error && <p className="rounded-lg bg-brand-soft px-3 py-2 text-xs text-brand" role="alert">{error}</p>}

      {showGrid && (
        <div className="rounded-2xl border border-line bg-card p-4">
          <p className="mb-2 text-xs font-bold">Navigasi soal ({attempt.answers.length})</p>
          <div className="flex flex-wrap gap-1.5">
            {attempt.answers.map((a, i) => (
              <button key={a.questionId} type="button" onClick={() => { setIndex(i); setShowGrid(false); }}
                className={`h-8 w-8 rounded-lg text-xs font-semibold ${
                  i === index ? 'ring-2 ring-ink' : ''
                } ${a.isFlagged ? 'bg-warning-soft text-warning' : a.chosenKey ? 'bg-brand-soft text-brand' : 'bg-subtle text-ink-500'}`}>
                {i + 1}
              </button>
            ))}
          </div>
          <p className="mt-2 text-[10px] text-ink-500">Abu: belum dijawab · Merah: dijawab · Kuning: ragu-ragu</p>
        </div>
      )}

      {current && (
        <article className="rounded-2xl border border-line bg-card p-5">
          <div className="flex items-center justify-between">
            <p className="text-xs text-ink-500">Soal {index + 1} / {attempt.answers.length} · {current.section}</p>
            <button type="button" onClick={() => void toggleFlag()}
              className={`inline-flex items-center gap-1 rounded-lg px-2.5 py-1 text-[11px] font-semibold ${current.isFlagged ? 'bg-warning-soft text-warning' : 'text-ink-500 hover:bg-subtle'}`}>
              <Flag size={13} /> {current.isFlagged ? 'Ragu-ragu' : 'Tandai'}
            </button>
          </div>
          <p className="mt-3 whitespace-pre-wrap text-sm leading-relaxed">{current.stem}</p>
          <div className="mt-4 space-y-2">
            {current.options.map((opt) => (
              <button key={opt.key} type="button" onClick={() => void choose(opt.key)}
                className={`flex w-full items-start gap-3 rounded-xl border p-3 text-left text-sm ${
                  current.chosenKey === opt.key ? 'border-brand bg-brand-soft' : 'border-line hover:bg-subtle'
                }`}>
                <span className="font-bold">{opt.key}.</span><span>{opt.text}</span>
              </button>
            ))}
          </div>
          <div className="mt-5 flex items-center justify-between">
            <button type="button" disabled={index === 0} onClick={() => setIndex((i) => i - 1)}
              className="rounded-xl border border-line px-4 py-2 text-xs font-semibold disabled:opacity-40">Sebelumnya</button>
            <button type="button" disabled={index === attempt.answers.length - 1} onClick={() => setIndex((i) => i + 1)}
              className="rounded-xl border border-line px-4 py-2 text-xs font-semibold disabled:opacity-40">Selanjutnya</button>
          </div>
        </article>
      )}
    </div>
  );
}
