'use client';

import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { ImagePlus, X } from 'lucide-react';
import { API_BASE, apiGet, apiPost } from '@/lib/api';
import type { FeedPost } from '@/lib/types';
import { useAuth } from './AuthProvider';
import { PostCard } from './PostCard';

export function FeedScreen() {
  const { user } = useAuth();
  const currentUserId = user?.id ?? '';
  const [tab, setTab] = useState<'for-you' | 'following'>('for-you');
  const [posts, setPosts] = useState<FeedPost[]>([]);
  const [cursor, setCursor] = useState<string | null>(null);
  const [hasMore, setHasMore] = useState(false);
  const [loading, setLoading] = useState(true);
  const [body, setBody] = useState('');
  const [files, setFiles] = useState<File[]>([]);
  const [publishing, setPublishing] = useState(false);
  const [error, setError] = useState('');

  const load = useCallback(async (nextTab: 'for-you' | 'following', nextCursor?: string | null) => {
    setLoading(true);
    try {
      const params = new URLSearchParams({ tab: nextTab });
      if (nextCursor) params.set('cursor', nextCursor);
      const { data, meta } = await apiGet<FeedPost[] | null>(`/api/v1/feed?${params}`);
      const list = Array.isArray(data) ? data : [];
      setPosts((prev) => (nextCursor ? [...prev, ...list] : list));
      setCursor(meta?.cursor ?? null);
      setHasMore(Boolean(meta?.hasMore));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal memuat feed.');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    setPosts([]);
    void load(tab);
  }, [tab, load]);

  async function publish(event: FormEvent) {
    event.preventDefault();
    if (!body.trim() || publishing) return;
    setPublishing(true);
    setError('');
    try {
      const mediaKeys: string[] = [];
      if (files.length > 0) {
        const form = new FormData();
        files.forEach((file) => form.append('files', file));
        const response = await fetch(`${API_BASE}/api/v1/uploads`, { method: 'POST', body: form, credentials: 'include' });
        const payload = await response.json();
        if (!response.ok) throw new Error(payload.error?.message ?? 'Unggah gambar gagal.');
        mediaKeys.push(...(payload.data as Array<{ storageKey: string }>).map((m) => m.storageKey));
      }
      const { data } = await apiPost<FeedPost>('/api/v1/posts', { body: body.trim(), mediaKeys });
      setPosts((prev) => [data, ...prev]);
      setBody('');
      setFiles([]);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal mempublikasikan.');
    } finally {
      setPublishing(false);
    }
  }

  return (
    <div className="space-y-4">
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-extrabold">Komunitas nasibWNI</h1>
          <p className="text-xs text-ink-500">Cerita, tips, dan semangat seperjuangan SKD.</p>
        </div>
      </header>

      <form onSubmit={publish} className="border-t-2 border-brand bg-card p-4 shadow-[0_1px_0_var(--border-default)]">
        <label htmlFor="post-body" className="sr-only">Tulis postingan</label>
        <textarea
          id="post-body"
          value={body}
          onChange={(e) => setBody(e.target.value)}
          maxLength={500}
          rows={2}
          placeholder="Apa yang sedang kamu pelajari hari ini? #SKD"
          className="w-full resize-none bg-transparent text-sm outline-none placeholder:text-ink-500"
        />
        {files.length > 0 && (
          <div className="mt-2 flex flex-wrap gap-2">
            {files.map((file, index) => (
              <div key={`${file.name}-${index}`} className="relative">
                <img src={URL.createObjectURL(file)} alt="Pratinjau" className="h-20 w-20 rounded-lg object-cover" />
                <button type="button" aria-label="Hapus gambar" onClick={() => setFiles((prev) => prev.filter((_, i) => i !== index))}
                  className="absolute -right-1 -top-1 rounded-full bg-ink p-0.5 text-white">
                  <X size={12} />
                </button>
              </div>
            ))}
          </div>
        )}
        {error && <p className="mt-2 text-xs text-brand" role="alert">{error}</p>}
        <div className="mt-2 flex items-center justify-between border-t border-line pt-2">
          <label className="flex cursor-pointer items-center gap-1.5 rounded-lg px-2 py-1 text-xs text-ink-500 hover:bg-subtle">
            <ImagePlus size={16} /> Gambar
            <input
              type="file"
              accept="image/jpeg,image/png,image/webp,image/gif"
              multiple
              className="hidden"
              onChange={(e) => setFiles((prev) => [...prev, ...Array.from(e.target.files ?? [])].slice(0, 4))}
            />
          </label>
          <div className="flex items-center gap-3">
            <span className="text-[11px] text-ink-500">{body.length}/500</span>
            <button type="submit" disabled={!body.trim() || publishing}
              className="rounded-xl bg-brand px-4 py-2 text-xs font-semibold text-white hover:bg-brand-hover disabled:opacity-50">
              {publishing ? 'Mengirim...' : 'Posting'}
            </button>
          </div>
        </div>
      </form>

      <div className="flex gap-1 rounded-xl border border-line bg-card p-1">
        {(['for-you', 'following'] as const).map((item) => (
          <button
            key={item}
            type="button"
            onClick={() => setTab(item)}
            className={`flex-1 rounded-lg py-2 text-xs font-semibold ${tab === item ? 'bg-brand-soft text-brand' : 'text-ink-500'}`}
          >
            {item === 'for-you' ? 'Untuk Kamu' : 'Mengikuti'}
          </button>
        ))}
      </div>

      <div className="space-y-3">
        {!loading && posts.length === 0 && (
          <div className="rounded-2xl border border-line bg-card p-8 text-center text-sm text-ink-500">
            {tab === 'following'
              ? 'Belum ada postingan dari akun yang kamu ikuti. Jelajahi komunitas untuk menemukan teman seperjuangan.'
              : 'Belum ada postingan. Jadilah yang pertama berbagi cerita!'}
          </div>
        )}
        {posts.map((post) => (
          <PostCard key={post.id} post={post} currentUserId={currentUserId} onChange={() => void load(tab)} />
        ))}
        {loading && <p className="py-6 text-center text-xs text-ink-500">Memuat postingan...</p>}
        {hasMore && !loading && (
          <button type="button" onClick={() => void load(tab, cursor)} className="w-full rounded-xl border border-line bg-card py-3 text-xs font-semibold text-ink-700 hover:bg-subtle">
            Muat lebih banyak
          </button>
        )}
      </div>
    </div>
  );
}
