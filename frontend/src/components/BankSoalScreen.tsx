'use client';

import { useCallback, useEffect, useState } from 'react';
import { useRouter } from 'next/navigation';
import { Bookmark, Flag, Search } from 'lucide-react';
import { apiGet, apiPost } from '@/lib/api';

type Topic = { id: string; name: string; slug: string };
type Category = { id: string; code: 'TWK' | 'TIU' | 'TKP'; name: string; topics: Topic[] };
type QuestionItem = {
  id: string; stem: string; difficulty: string; correctKey: string | null;
  explanation: string | null; topic: { name: string }; category: { code: string };
};

export function BankSoalScreen({ initialCategory }: { initialCategory?: string }) {
  const router = useRouter();
  const [categories, setCategories] = useState<Category[]>([]);
  const [category, setCategory] = useState<'TWK' | 'TIU' | 'TKP' | undefined>(
    initialCategory === 'TWK' || initialCategory === 'TIU' || initialCategory === 'TKP' ? initialCategory : undefined,
  );
  const [topicId, setTopicId] = useState('');
  const [difficulty, setDifficulty] = useState('');
  const [q, setQ] = useState('');
  const [questions, setQuestions] = useState<QuestionItem[]>([]);
  const [cursor, setCursor] = useState<string | null>(null);
  const [hasMore, setHasMore] = useState(false);
  const [count, setCount] = useState<5 | 10 | 20>(10);
  const [mode, setMode] = useState<'LANGSUNG' | 'KUIS'>('LANGSUNG');
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState('');

  useEffect(() => {
    void apiGet<Category[]>('/api/v1/categories').then(({ data }) => setCategories(data));
  }, []);

  const loadQuestions = useCallback(async (nextCursor?: string | null) => {
    setLoading(true);
    try {
      const params = new URLSearchParams();
      if (category) params.set('category', category);
      if (topicId) params.set('topicId', topicId);
      if (difficulty) params.set('difficulty', difficulty);
      if (q.trim().length >= 2) params.set('q', q.trim());
      if (nextCursor) params.set('cursor', nextCursor);
      const { data, meta } = await apiGet<QuestionItem[]>(`/api/v1/questions?${params}`);
      setQuestions((prev) => (nextCursor ? [...prev, ...data] : data));
      setCursor(meta?.cursor ?? null);
      setHasMore(Boolean(meta?.hasMore));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal memuat soal.');
    } finally {
      setLoading(false);
    }
  }, [category, topicId, difficulty, q]);

  useEffect(() => {
    setQuestions([]);
    const timer = setTimeout(() => void loadQuestions(), q.trim().length >= 2 || q === '' ? 200 : 1000);
    return () => clearTimeout(timer);
  }, [loadQuestions, q]);

  async function startPractice() {
    try {
      const { data } = await apiPost<{ id: string }>('/api/v1/practice-sessions', {
        mode, count, ...(category ? { category } : {}), ...(topicId ? { topicId } : {}),
        ...(difficulty ? { difficulty } : {}),
      });
      router.push(`/latihan/${data.id}`);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal memulai latihan.');
    }
  }

  const topics = categories.find((c) => c.code === category)?.topics ?? [];

  return (
    <div className="space-y-4">
      <header>
        <h1 className="text-xl font-extrabold">Bank Soal SKD</h1>
        <p className="text-xs text-ink-500">TWK · TIU · TKP — latihan terarah dengan pembahasan.</p>
      </header>

      <div className="flex gap-1.5 overflow-x-auto pb-1">
        {(['TWK', 'TIU', 'TKP'] as const).map((code) => (
          <button key={code} type="button"
            onClick={() => { setCategory(category === code ? undefined : code); setTopicId(''); }}
            className={`shrink-0 rounded-xl border px-4 py-2 text-xs font-semibold ${category === code ? 'border-brand bg-brand-soft text-brand' : 'border-line bg-card text-ink-700'}`}>
            {code}
          </button>
        ))}
      </div>

      <div className="rounded-2xl border border-line bg-card p-4">
        <div className="grid gap-2 sm:grid-cols-3">
          <select value={topicId} onChange={(e) => setTopicId(e.target.value)} aria-label="Filter materi"
            className="rounded-xl border border-line bg-subtle px-3 py-2 text-xs">
            <option value="">Semua materi</option>
            {topics.map((t) => <option key={t.id} value={t.id}>{t.name}</option>)}
          </select>
          <select value={difficulty} onChange={(e) => setDifficulty(e.target.value)} aria-label="Filter kesulitan"
            className="rounded-xl border border-line bg-subtle px-3 py-2 text-xs">
            <option value="">Semua kesulitan</option>
            <option value="MUDAH">Mudah</option>
            <option value="SEDANG">Sedang</option>
            <option value="SULIT">Sulit</option>
          </select>
          <div className="flex items-center gap-2 rounded-xl border border-line bg-subtle px-3">
            <Search size={15} className="text-ink-500" aria-hidden="true" />
            <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Cari soal..." aria-label="Cari soal"
              className="w-full bg-transparent py-2 text-xs outline-none" />
          </div>
        </div>

        <div className="mt-3 flex flex-wrap items-center gap-2 border-t border-line pt-3">
          <select value={count} onChange={(e) => setCount(Number(e.target.value) as 5 | 10 | 20)} aria-label="Jumlah soal"
            className="rounded-lg border border-line bg-subtle px-2.5 py-1.5 text-xs">
            <option value={5}>5 soal</option><option value={10}>10 soal</option><option value={20}>20 soal</option>
          </select>
          <select value={mode} onChange={(e) => setMode(e.target.value as 'LANGSUNG' | 'KUIS')} aria-label="Mode latihan"
            className="rounded-lg border border-line bg-subtle px-2.5 py-1.5 text-xs">
            <option value="LANGSUNG">Pembahasan langsung</option>
            <option value="KUIS">Pembahasan di akhir</option>
          </select>
          <button type="button" onClick={() => void startPractice()}
            className="ml-auto rounded-xl bg-brand px-4 py-2 text-xs font-semibold text-white hover:bg-brand-hover">
            Mulai Latihan
          </button>
        </div>
      </div>

      {error && <p className="rounded-lg bg-brand-soft px-3 py-2 text-xs text-brand" role="alert">{error}</p>}

      <div className="space-y-2">
        {!loading && questions.length === 0 && (
          <div className="rounded-2xl border border-line bg-card p-8 text-center text-sm text-ink-500">
            Belum ada soal yang cocok. Coba ubah filter atau tambahkan soal di panel admin.
          </div>
        )}
        {questions.map((item, index) => (
          <article key={item.id} className="rounded-2xl border border-line bg-card p-4">
            <div className="flex items-center justify-between text-[11px] text-ink-500">
              <span>Soal #{index + 1} · {item.category.code} · {item.topic.name}</span>
              <span className="rounded-full bg-subtle px-2 py-0.5">{item.difficulty}</span>
            </div>
            <p className="mt-2 line-clamp-3 text-sm leading-relaxed">{item.stem}</p>
            <div className="mt-3 flex gap-2">
              <button type="button" onClick={() => void apiPost(`/api/v1/questions/${item.id}/bookmark`)}
                className="inline-flex items-center gap-1 rounded-lg border border-line px-2.5 py-1 text-[11px] hover:bg-subtle">
                <Bookmark size={13} /> Favorit
              </button>
              <button type="button" onClick={() => void apiPost(`/api/v1/questions/${item.id}/mark`)}
                className="inline-flex items-center gap-1 rounded-lg border border-line px-2.5 py-1 text-[11px] hover:bg-subtle">
                <Flag size={13} /> Tandai
              </button>
              <button type="button"
                onClick={() => {
                  const detail = window.prompt('Laporkan kesalahan soal (opsional):');
                  if (detail !== null) void apiPost(`/api/v1/questions/${item.id}/report`, { reason: 'SOAL_AMBIGU', detail });
                }}
                className="ml-auto text-[11px] text-ink-500 hover:text-brand">
                Laporkan soal
              </button>
            </div>
          </article>
        ))}
        {hasMore && !loading && (
          <button type="button" onClick={() => void loadQuestions(cursor)} className="w-full rounded-xl border border-line bg-card py-3 text-xs font-semibold">
            Muat lebih banyak
          </button>
        )}
      </div>
    </div>
  );
}
