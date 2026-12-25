'use client';

import { useState, type FormEvent } from 'react';
import Link from 'next/link';
import { Bookmark, Heart, MessageCircle, MoreHorizontal, Repeat2, Send, Share2 } from 'lucide-react';
import { apiDelete, apiGet, apiPatch, apiPost, formatRelativeTime, mediaUrl } from '@/lib/api';
import type { CommentItem, FeedPost } from '@/lib/types';
import { Avatar } from './Avatar';

function renderBody(body: string) {
  return body.split(/(#[a-zA-Z0-9_]{2,50})/g).map((part, index) =>
    part.startsWith('#') ? (
      <Link key={index} href={`/topik/${part.slice(1)}`} className="font-medium text-brand hover:underline">
        {part}
      </Link>
    ) : (
      <span key={index}>{part}</span>
    ),
  );
}

export function PostCard({ post, currentUserId, onChange }: {
  post: FeedPost;
  currentUserId: string;
  onChange?: () => void;
}) {
  const [liked, setLiked] = useState(post.likedByMe);
  const [likeCount, setLikeCount] = useState(post.likeCount);
  const [reposted, setReposted] = useState(false);
  const [repostCount, setRepostCount] = useState(post.repostCount ?? 0);
  const [bookmarked, setBookmarked] = useState(Boolean(post.bookmarkedByMe));
  const [showComments, setShowComments] = useState(false);
  const [comments, setComments] = useState<CommentItem[]>([]);
  const [commentBody, setCommentBody] = useState('');
  const [menuOpen, setMenuOpen] = useState(false);
  const [editing, setEditing] = useState(false);
  const [editBody, setEditBody] = useState(post.body);
  const [editingCommentId, setEditingCommentId] = useState<string | null>(null);
  const [editCommentBody, setEditCommentBody] = useState('');
  const [error, setError] = useState('');

  async function toggleLike() {
    try {
      const { data } = await apiPost<{ liked: boolean }>(`/api/v1/posts/${post.id}/like`);
      setLiked(data.liked);
      setLikeCount((n) => Math.max(0, n + (data.liked ? 1 : -1)));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal menyukai postingan.');
    }
  }

  async function toggleRepost() {
    try {
      const { data } = await apiPost<{ reposted: boolean }>(`/api/v1/posts/${post.id}/repost`);
      setReposted(data.reposted);
      setRepostCount((n) => Math.max(0, n + (data.reposted ? 1 : -1)));
      onChange?.();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal memposting ulang.');
    }
  }

  async function toggleBookmark() {
    try {
      const { data } = await apiPost<{ bookmarked: boolean }>(`/api/v1/posts/${post.id}/bookmark`);
      setBookmarked(data.bookmarked);
    } catch {
      setError('Gagal menyimpan postingan.');
    }
  }

  async function loadComments() {
    const { data } = await apiGet<CommentItem[]>(`/api/v1/posts/${post.id}/comments`);
    setComments(data);
  }

  async function submitComment(event: FormEvent) {
    event.preventDefault();
    if (!commentBody.trim()) return;
    try {
      const { data } = await apiPost<CommentItem>(`/api/v1/posts/${post.id}/comments`, { body: commentBody.trim() });
      setComments((prev) => [...prev, data]);
      setCommentBody('');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal mengirim komentar.');
    }
  }

  async function reportPost() {
    const reason = window.prompt('Alasan laporan (minimal 3 karakter):');
    if (!reason) return;
    try {
      await apiPost(`/api/v1/posts/${post.id}/report`, { reason });
      setMenuOpen(false);
      window.alert('Laporan terkirim. Tim moderasi akan meninjau.');
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal mengirim laporan.');
    }
  }

  async function saveEdit() {
    if (!editBody.trim()) return;
    try {
      const { data } = await apiPatch<{ body: string }>(`/api/v1/posts/${post.id}`, { body: editBody.trim() });
      setEditing(false);
      onChange?.();
      void data;
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal mengedit postingan.');
    }
  }

  async function saveCommentEdit(commentId: string) {
    if (!editCommentBody.trim()) return;
    try {
      await apiPatch(`/api/v1/comments/${commentId}`, { body: editCommentBody.trim() });
      setComments((prev) => prev.map((c) => (c.id === commentId ? { ...c, body: editCommentBody.trim() } : c)));
      setEditingCommentId(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal mengedit komentar.');
    }
  }

  async function deleteComment(commentId: string) {
    if (!window.confirm('Hapus komentar ini?')) return;
    try {
      await apiDelete(`/api/v1/comments/${commentId}`);
      setComments((prev) => prev.filter((c) => c.id !== commentId));
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal menghapus komentar.');
    }
  }

  async function deletePost() {
    if (!window.confirm('Hapus postingan ini?')) return;
    try {
      await apiDelete(`/api/v1/posts/${post.id}`);
      onChange?.();
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Gagal menghapus postingan.');
    }
  }

  const display = post.repostedFrom ?? post;

  return (
    <article className="border-b border-line bg-paper px-4 py-5 sm:px-2">
      {post.repostedFrom && (
        <p className="mb-2 flex items-center gap-1.5 pl-12 text-[11px] font-medium text-ink-500">
          <Repeat2 size={13} aria-hidden="true" /> Memposting ulang @{post.repostedFrom.author.username}
        </p>
      )}
      <div className="flex items-start gap-3">
        <Link href={`/profil/${post.author.username}`}>
          <Avatar user={post.author} size={40} />
        </Link>
        <div className="min-w-0 flex-1">
          <div className="flex items-center justify-between gap-2">
            <div className="min-w-0">
              <Link href={`/profil/${post.author.username}`} className="block truncate text-sm font-bold hover:underline">
                {post.author.displayName}
              </Link>
              <span className="text-xs text-ink-500">@{post.author.username} · {formatRelativeTime(post.createdAt)}</span>
            </div>
            <div className="relative">
              <button type="button" aria-label="Opsi lain" onClick={() => setMenuOpen((v) => !v)} className="rounded-full p-2 text-ink-500 hover:bg-subtle">
                <MoreHorizontal size={18} />
              </button>
              {menuOpen && (
                <div className="absolute right-0 z-20 mt-1 w-44 rounded-xl border border-line bg-card p-1 shadow-md">
                  {post.author.id === currentUserId ? (
                    <>
                      <button type="button" onClick={() => { setEditBody(post.body); setEditing(true); setMenuOpen(false); }}
                        className="w-full rounded-lg px-3 py-2 text-left text-sm hover:bg-subtle">
                        Edit postingan
                      </button>
                      <button type="button" onClick={() => void deletePost()} className="w-full rounded-lg px-3 py-2 text-left text-sm text-brand hover:bg-brand-soft">
                        Hapus postingan
                      </button>
                    </>
                  ) : null}
                  <button type="button" onClick={() => void reportPost()} className="w-full rounded-lg px-3 py-2 text-left text-sm hover:bg-subtle">
                    Laporkan postingan
                  </button>
                </div>
              )}
            </div>
          </div>

          {editing ? (
            <div className="mt-2">
              <textarea value={editBody} onChange={(e) => setEditBody(e.target.value)} maxLength={500} rows={3}
                aria-label="Edit postingan" className="w-full rounded-xl border border-line bg-subtle p-2 text-sm outline-none" />
              <div className="mt-2 flex justify-end gap-2">
                <button type="button" onClick={() => setEditing(false)} className="rounded-lg border border-line px-3 py-1 text-xs">Batal</button>
                <button type="button" onClick={() => void saveEdit()} className="rounded-lg bg-brand px-3 py-1 text-xs font-semibold text-white">Simpan</button>
              </div>
            </div>
          ) : post.body ? (
            <p className="mt-2 whitespace-pre-wrap break-words text-sm leading-relaxed">{renderBody(post.body)}</p>
          ) : null}

          {post.repostedFrom && (
            <div className="mt-2 rounded-xl border border-line bg-paper p-3">
              <div className="flex items-center gap-2 text-xs">
                <Link href={`/profil/${display.author.username}`} className="font-bold hover:underline">
                  {display.author.displayName}
                </Link>
                <span className="text-ink-500">@{display.author.username}</span>
              </div>
              <p className="mt-1 whitespace-pre-wrap break-words text-sm leading-relaxed">{renderBody(display.body)}</p>
              {display.media.length > 0 && (
                <div className={`mt-2 grid gap-1.5 overflow-hidden rounded-lg ${display.media.length === 1 ? 'grid-cols-1' : 'grid-cols-2'}`}>
                  {display.media.map((m) => (
                    <img key={m.storageKey} src={mediaUrl(m.thumbKey ?? m.storageKey)} alt="Gambar pada postingan" loading="lazy" className="max-h-72 w-full object-cover" />
                  ))}
                </div>
              )}
            </div>
          )}

          {!post.repostedFrom && post.media.length > 0 && (
            <div className={`mt-3 grid gap-1.5 overflow-hidden rounded-xl ${post.media.length === 1 ? 'grid-cols-1' : 'grid-cols-2'}`}>
              {post.media.map((m) => (
                <img key={m.storageKey} src={mediaUrl(m.thumbKey ?? m.storageKey)} alt="Gambar pada postingan" loading="lazy" className="max-h-80 w-full object-cover" />
              ))}
            </div>
          )}

          <div className="mt-3 flex items-center gap-5 text-ink-500">
            <button type="button" onClick={() => void toggleLike()} aria-label="Suka" className={`flex items-center gap-1.5 text-xs ${liked ? 'text-brand' : 'hover:text-ink'}`}>
              <Heart size={17} fill={liked ? 'currentColor' : 'none'} /> {likeCount}
            </button>
            <button type="button" onClick={() => { setShowComments((v) => !v); if (!showComments) void loadComments(); }} aria-label="Komentar" className="flex items-center gap-1.5 text-xs hover:text-ink">
              <MessageCircle size={17} /> {post.commentCount}
            </button>
            <button type="button" onClick={() => void toggleRepost()} aria-label="Posting ulang" className={`flex items-center gap-1.5 text-xs ${reposted ? 'text-success' : 'hover:text-ink'}`}>
              <Repeat2 size={17} /> {repostCount}
            </button>
            <button type="button" onClick={() => void toggleBookmark()} aria-label="Simpan" className={`flex items-center gap-1.5 text-xs ${bookmarked ? 'text-brand' : 'hover:text-ink'}`}>
              <Bookmark size={17} fill={bookmarked ? 'currentColor' : 'none'} />
            </button>
            <button
              type="button"
              aria-label="Bagikan"
              onClick={() => void navigator.clipboard?.writeText(`${window.location.origin}/beranda#${post.id}`)}
              className="flex items-center gap-1.5 text-xs hover:text-ink"
            >
              <Share2 size={17} />
            </button>
          </div>

          {error && <p className="mt-2 text-xs text-brand" role="alert">{error}</p>}

          {showComments && (
            <div className="mt-3 border-t border-line pt-3">
              <div className="space-y-2">
                {comments.length === 0 ? <p className="text-xs text-ink-500">Belum ada komentar. Jadilah yang pertama.</p> : null}
                {comments.map((c) => (
                  <div key={c.id} className="flex flex-col gap-1 text-xs">
                    <div className="flex items-start gap-2">
                      <Link href={`/profil/${c.user.username}`} className="font-semibold hover:underline">@{c.user.username}</Link>
                      {editingCommentId === c.id ? (
                        <input value={editCommentBody} onChange={(e) => setEditCommentBody(e.target.value)} maxLength={500}
                          className="min-w-0 flex-1 rounded-lg border border-line bg-subtle px-2 py-1" />
                      ) : (
                        <span className="text-ink-700">{c.body}</span>
                      )}
                    </div>
                    {c.user.id === currentUserId && (
                      <div className="ml-14 flex gap-3 text-[10px] text-ink-500">
                        {editingCommentId === c.id ? (
                          <>
                            <button type="button" onClick={() => void saveCommentEdit(c.id)} className="font-semibold text-brand">Simpan</button>
                            <button type="button" onClick={() => setEditingCommentId(null)}>Batal</button>
                          </>
                        ) : (
                          <>
                            <button type="button" onClick={() => { setEditingCommentId(c.id); setEditCommentBody(c.body); }}>Edit</button>
                            <button type="button" onClick={() => void deleteComment(c.id)} className="text-brand">Hapus</button>
                          </>
                        )}
                      </div>
                    )}
                  </div>
                ))}
              </div>
              <form onSubmit={submitComment} className="mt-3 flex gap-2">
                <input
                  value={commentBody}
                  onChange={(e) => setCommentBody(e.target.value)}
                  maxLength={500}
                  placeholder="Tulis balasan..."
                  aria-label="Tulis komentar"
                  className="min-w-0 flex-1 rounded-xl border border-line bg-subtle px-3 py-2 text-xs"
                />
                <button type="submit" aria-label="Kirim komentar" className="rounded-xl bg-brand px-3 py-2 text-white">
                  <Send size={15} />
                </button>
              </form>
            </div>
          )}
        </div>
      </div>
    </article>
  );
}
