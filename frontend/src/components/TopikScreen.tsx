'use client';

import { useEffect, useState } from 'react';
import { apiGet, formatRelativeTime } from '@/lib/api';
import type { FeedPost } from '@/lib/types';

export function TopikScreen({ name }: { name: string }) {
  const [posts, setPosts] = useState<FeedPost[] | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    void apiGet<{ hashtag: string; posts: FeedPost[] }>(`/api/v1/hashtags/${encodeURIComponent(name)}`)
      .then(({ data }) => setPosts(data.posts))
      .catch((e) => setError(e instanceof Error ? e.message : 'Topik tidak ditemukan.'));
  }, [name]);

  return (
    <div className="space-y-4">
      <header>
        <h1 className="text-xl font-extrabold">#{name}</h1>
        <p className="text-xs text-ink-500">Diskusi & postingan bertema ini.</p>
      </header>
      {error && <p className="rounded-lg bg-brand-soft px-3 py-2 text-xs text-brand">{error}</p>}
      {!posts && !error && <p className="py-8 text-center text-xs text-ink-500">Memuat topik...</p>}
      {posts?.length === 0 && <p className="rounded-2xl border border-line bg-card p-8 text-center text-sm text-ink-500">Belum ada postingan di topik ini.</p>}
      {posts?.map((p) => (
        <article key={p.id} className="rounded-2xl border border-line bg-card p-4">
          <p className="text-xs font-bold">@{p.author.username} · {formatRelativeTime(p.createdAt)}</p>
          <p className="mt-2 whitespace-pre-wrap text-sm">{p.body}</p>
          <p className="mt-2 text-[11px] text-ink-500">{p.likeCount} suka · {p.commentCount} komentar</p>
        </article>
      ))}
    </div>
  );
}
