'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Bookmark, Flag } from 'lucide-react';
import { apiGet, apiPost } from '@/lib/api';

type Answer = {
  questionId: string;
  chosenKey: string | null;
  isCorrect: boolean;
  correctKey?: string;
  explanation?: string;
  stem?: string;
  options?: Array<{ key: string; text: string }>;
  section?: string;
  topic?: string;
};
type Session = {
  id: string;
  mode: 'LANGSUNG' | 'KUIS';
  completedAt: string | null;
  totalQuestions: number;
  correctCount: number;
  answers: Answer[];
};

const KEYS = ['A', 'B', 'C', 'D', 'E'] as const;

export function LatihanScreen({ sessionId }: { sessionId: string }) {
  const [session, setSession] = useState<Session | null>(null);
  const [index, setIndex] = useState(0);
  const [feedback, setFeedback] = useState<{ isCorrect: boolean; explanation: string; correctKey: string } | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    void apiGet<Session>(`/api/v1/practice-sessions/${sessionId}`)
      .then(({ data }) => setSession(data))
      .catch((e) => setError(e instanceof Error ? e.message : 'Sesi tidak ditemukan.'))
      .finally(() => setLoading(false));
  }, [sessionId]);

  async function choose(key: (typeof KEYS)[number]) {
    if (!session || feedback) return;
    const answer = session.answers[index];
    if (!answer) return;
    try {
      const { data } = await apiPost<{ isCorrect: boolean | null; correctKey: string | null; explanation: string | null }>(
        `/api/v1/practice-sessions/${sessionId}/answers`,
        { questionId: answer.questionId, chosenKey: key },
      );
      setSession((prev) => prev ? {
        ...prev,
        answers: prev.answers.map((a, i) => (i === index ? { ...a, chosenKey: key, isCorrect: a.isCorrect } : a)),
      } : prev);
      if (data.isCorrect !== null && data.correctKey && data.explanation !== null) {
        setFeedback({ isCorrect: data.isCorrect, correctKey: data.correctKey, explanation: data.explanation });
      } else {
        setIndex((i) => Math.min(i + 1, session.answers.length - 1));
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal menyimpan jawaban.');
    }
  }

  async function finish() {
    try {
      const { data } = await apiPost<Session>(`/api/v1/practice-sessions/${sessionId}/finish`);
      setSession(data);
      setFeedback(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal menyelesaikan sesi.');
    }
  }

  if (loading) return <p className="py-10 text-center text-sm text-ink-500">Memuat soal...</p>;
  if (!session) return <p className="py-10 text-center text-sm text-brand">{error || 'Sesi tidak ditemukan.'}</p>;

  if (session.completedAt) {
    return (
      <div className="space-y-4">
        <header>
          <h1 className="text-xl font-extrabold">Hasil Latihan</h1>
          <p className="text-xs text-ink-500">{session.correctCount} benar dari {session.totalQuestions} soal</p>
        </header>
        <div className="rounded-2xl border border-line bg-card p-5 text-center">
          <p className="text-4xl font-extrabold text-brand tabular-nums">
            {Math.round((session.correctCount / Math.max(1, session.totalQuestions)) * 100)}%
          </p>
          <p className="mt-1 text-xs text-ink-500">Akurasi sesi ini</p>
        </div>
        {session.answers.map((a, i) => (
          <article key={a.questionId} className="rounded-2xl border border-line bg-card p-4 text-sm">
            <p className="text-xs font-semibold text-ink-500">Soal {i + 1} · {a.section} · {a.topic}</p>
            <p className="mt-1 font-medium">{a.stem}</p>
            <p className={`mt-2 text-xs font-semibold ${a.isCorrect ? 'text-success' : 'text-brand'}`}>
              Jawabanmu: {a.chosenKey ?? '-'} · Kunci: {a.correctKey}
            </p>
            <p className="mt-2 rounded-xl bg-subtle p-3 text-xs leading-relaxed text-ink-700">{a.explanation}</p>
          </article>
        ))}
        <Link href="/bank-soal" className="block rounded-xl bg-brand py-3 text-center text-sm font-semibold text-white">
          Latihan Lagi
        </Link>
      </div>
    );
  }

  const answer = session.answers[index];
  const options = answer?.options ?? [];

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between">
        <h1 className="text-lg font-extrabold">Latihan · {index + 1}/{session.answers.length}</h1>
        <button type="button" onClick={() => void finish()} className="rounded-xl border border-line bg-card px-3 py-2 text-xs font-semibold text-brand">
          Selesai & Lihat Hasil
        </button>
      </div>
      <div className="h-1.5 overflow-hidden rounded-full bg-subtle">
        <div className="h-full bg-brand transition-all" style={{ width: `${((index + 1) / session.answers.length) * 100}%` }} />
      </div>
      {error && <p className="rounded-lg bg-brand-soft px-3 py-2 text-xs text-brand" role="alert">{error}</p>}
      {answer && (
        <article className="rounded-2xl border border-line bg-card p-5">
          <p className="text-xs text-ink-500">{answer.section} · {answer.topic}</p>
          <p className="mt-2 whitespace-pre-wrap text-sm leading-relaxed">{answer.stem}</p>
          <div className="mt-3 flex flex-wrap gap-2 text-[11px]">
            <button type="button" onClick={() => void apiPost(`/api/v1/questions/${answer.questionId}/mark`)}
              className="inline-flex items-center gap-1 rounded-lg border border-line px-2.5 py-1 hover:bg-subtle">
              <Flag size={13} aria-hidden="true" /> Tandai untuk ditinjau
            </button>
            <button type="button" onClick={() => void apiPost(`/api/v1/questions/${answer.questionId}/bookmark`)}
              className="inline-flex items-center gap-1 rounded-lg border border-line px-2.5 py-1 hover:bg-subtle">
              <Bookmark size={13} aria-hidden="true" /> Simpan favorit
            </button>
            <button type="button" onClick={() => {
              const detail = window.prompt('Laporkan kesalahan soal (opsional):');
              if (detail !== null) void apiPost(`/api/v1/questions/${answer.questionId}/report`, { reason: 'SOAL_AMBIGU', detail });
            }} className="ml-auto text-ink-500 hover:text-brand">Laporkan soal</button>
          </div>
          <div className="mt-4 space-y-2">
            {options.map((opt) => {
              const selected = answer.chosenKey === opt.key;
              const revealed = feedback !== null || answer.chosenKey !== null;
              const isCorrectOption = opt.key === feedback?.correctKey || (feedback === null && opt.key === answer.correctKey);
              return (
                <button
                  key={opt.key}
                  type="button"
                  onClick={() => void choose(opt.key as (typeof KEYS)[number])}
                  disabled={feedback !== null || (session.mode === 'KUIS' && revealed)}
                  className={`flex w-full items-start gap-3 rounded-xl border p-3 text-left text-sm transition-colors ${
                    feedback && isCorrectOption ? 'border-success bg-success-soft' :
                    selected && feedback && !feedback.isCorrect ? 'border-brand bg-brand-soft' :
                    selected ? 'border-brand bg-brand-soft' : 'border-line hover:bg-subtle'
                  }`}
                >
                  <span className="font-bold">{opt.key}.</span>
                  <span>{opt.text}</span>
                </button>
              );
            })}
          </div>
          {feedback && (
            <div className={`mt-4 rounded-xl p-3 text-xs leading-relaxed ${feedback.isCorrect ? 'bg-success-soft text-success' : 'bg-subtle text-ink-700'}`}>
              <p className="font-bold">{feedback.isCorrect ? 'Benar!' : `Belum tepat — kunci ${feedback.correctKey}`}</p>
              <p className="mt-1">{feedback.explanation}</p>
              <button type="button" onClick={() => { setFeedback(null); setIndex((i) => Math.min(i + 1, session.answers.length - 1)); }}
                className="mt-3 rounded-lg bg-brand px-3 py-1.5 text-xs font-semibold text-white">
                {index === session.answers.length - 1 ? 'Lihat Hasil' : 'Soal Berikutnya'}
              </button>
            </div>
          )}
        </article>
      )}
    </div>
  );
}
