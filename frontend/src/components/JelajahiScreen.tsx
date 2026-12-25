'use client';

import { useEffect, useState, type FormEvent } from 'react';
import Link from 'next/link';
import { Search } from 'lucide-react';
import { apiGet } from '@/lib/api';
import type { FeedPost, PublicUser } from '@/lib/types';

type Hashtag = { id: string; name: string; slug: string };
type Results = { posts: FeedPost[]; users: PublicUser[]; hashtags: Hashtag[] };

export function JelajahiScreen() {
  const [q, setQ] = useState('');
  const [results, setResults] = useState<Results | null>(null);
  const [trending, setTrending] = useState<Array<{ hashtag: string; score: number }>>([]);

  useEffect(() => {
    void apiGet<Array<{ hashtag: string; score: number }>>('/api/v1/trending')
      .then(({ data }) => setTrending(data))
      .catch(() => {});
  }, []);

  async function search(event: FormEvent) {
    event.preventDefault();
    const { data } = await apiGet<Results>(`/api/v1/search?q=${encodeURIComponent(q.trim())}`);
    setResults(data);
  }

  return (
    <div className="space-y-4">
      <header>
        <h1 className="text-xl font-extrabold">Jelajahi</h1>
        <p className="text-xs text-ink-500">Temukan postingan, topik, dan teman seperjuangan.</p>
      </header>
      <form onSubmit={search} className="flex items-center gap-2 rounded-xl border border-line bg-card px-3">
        <Search size={17} className="text-ink-500" aria-hidden="true" />
        <input value={q} onChange={(e) => setQ(e.target.value)} placeholder="Cari kata kunci, #topik, atau @username"
          aria-label="Pencarian" className="w-full bg-transparent py-3 text-sm outline-none" />
        <button type="submit" className="rounded-lg bg-brand px-3 py-1.5 text-xs font-semibold text-white">Cari</button>
      </form>

      {trending.length > 0 && (
        <section className="rounded-2xl border border-line bg-card p-4">
          <h2 className="text-xs font-bold">Trending 24 jam</h2>
          <div className="mt-2 flex flex-wrap gap-2">
            {trending.map((t, index) => (
              <Link key={t.hashtag} href={`/topik/${t.hashtag}`} className="rounded-full bg-brand-soft px-3 py-1 text-xs font-semibold text-brand">
                {index + 1}. #{t.hashtag} <span className="font-normal text-ink-500">· {t.score}</span>
              </Link>
            ))}
          </div>
        </section>
      )}

      {results && (
        <div className="space-y-4">
          <section className="rounded-2xl border border-line bg-card p-4">
            <h2 className="text-xs font-bold">Topik</h2>
            <div className="mt-2 flex flex-wrap gap-2">
              {results.hashtags.length === 0 && <p className="text-xs text-ink-500">Tidak ada topik cocok.</p>}
              {results.hashtags.map((h) => (
                <Link key={h.id} href={`/topik/${h.name}`} className="rounded-full bg-brand-soft px-3 py-1 text-xs font-semibold text-brand">
                  #{h.name}
                </Link>
              ))}
            </div>
          </section>
          <section className="rounded-2xl border border-line bg-card p-4">
            <h2 className="text-xs font-bold">Pengguna</h2>
            {results.users.length === 0 && <p className="mt-2 text-xs text-ink-500">Tidak ada pengguna cocok.</p>}
            {results.users.map((u) => (
              <Link key={u.id} href={`/profil/${u.username}`} className="flex items-center gap-3 border-b border-line py-2.5 last:border-0">
                <span className="flex h-9 w-9 items-center justify-center rounded-full bg-brand-soft text-xs font-bold text-brand">
                  {u.displayName.slice(0, 1).toUpperCase()}
                </span>
                <div>
                  <p className="text-xs font-bold">{u.displayName}</p>
                  <p className="text-[11px] text-ink-500">@{u.username}</p>
                </div>
              </Link>
            ))}
          </section>
          <section>
            <h2 className="mb-2 text-xs font-bold">Postingan</h2>
            {results.posts.length === 0 && <p className="rounded-2xl border border-line bg-card p-4 text-xs text-ink-500">Tidak ada postingan cocok.</p>}
            {results.posts.map((p) => (
              <Link key={p.id} href="/beranda" className="block rounded-2xl border border-line bg-card p-4 text-xs">
                <p className="font-semibold">@{p.author.username}</p>
                <p className="mt-1 line-clamp-2 text-ink-700">{p.body}</p>
              </Link>
            ))}
          </section>
        </div>
      )}
    </div>
  );
}
