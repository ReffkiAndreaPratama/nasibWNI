'use client';

import { useCallback, useEffect, useState } from 'react';
import Link from 'next/link';
import { API_BASE, apiGet, apiPatch, formatRelativeTime } from '@/lib/api';
import { Avatar } from './Avatar';

type NotificationItem = {
  id: string;
  type: string;
  subjectType: string;
  subjectId: string | null;
  actor: { id: string; username: string; displayName: string; avatarKey: string | null } | null;
  readAt: string | null;
  createdAt: string;
};

const LABELS: Record<string, string> = {
  POST_LIKE: 'menyukai postinganmu',
  POST_COMMENT: 'berkomentar di postinganmu',
  COMMENT_REPLY: 'membalas komentarmu',
  USER_FOLLOW: 'mulai mengikuti kamu',
  POST_REPOST: 'memposting ulang postinganmu',
  ANNOUNCEMENT: 'pengumuman dari nasibWNI',
};

function hrefFor(n: NotificationItem): string {
  if (n.subjectType === 'USER' && n.actor) return `/profil/${n.actor.username}`;
  if (n.subjectType === 'POST') return '/beranda';
  return '/beranda';
}

export function NotifikasiScreen() {
  const [items, setItems] = useState<NotificationItem[]>([]);
  const [unread, setUnread] = useState(0);

  const load = useCallback(async () => {
    try {
      const { data } = await apiGet<{ items: NotificationItem[]; unreadCount: number }>('/api/v1/notifications');
      setItems(data.items);
      setUnread(data.unreadCount);
    } catch {
      // biarkan daftar terakhir tetap tampil
    }
  }, []);

  useEffect(() => {
    void load();
    const es = new EventSource(`${API_BASE}/api/v1/notifications/stream`, { withCredentials: true });
    es.addEventListener('notification', () => void load());
    const poll = setInterval(() => void load(), 30_000);
    return () => { es.close(); clearInterval(poll); };
  }, [load]);

  async function markAll() {
    await apiPatch('/api/v1/notifications', { all: true });
    await load();
  }

  return (
    <div className="space-y-4">
      <header className="flex items-center justify-between">
        <div>
          <h1 className="text-xl font-extrabold">Notifikasi</h1>
          <p className="text-xs text-ink-500">{unread} belum dibaca</p>
        </div>
        {unread > 0 && (
          <button type="button" onClick={() => void markAll()} className="rounded-xl border border-line bg-card px-3 py-2 text-xs font-semibold text-brand">
            Tandai semua dibaca
          </button>
        )}
      </header>
      <div className="overflow-hidden rounded-2xl border border-line bg-card">
        {items.length === 0 ? (
          <p className="p-8 text-center text-sm text-ink-500">Belum ada notifikasi.</p>
        ) : items.map((n) => (
          <Link key={n.id} href={hrefFor(n)} className={`flex items-start gap-3 border-b border-line p-4 last:border-0 ${n.readAt ? '' : 'bg-brand-soft/50'}`}>
            <Avatar user={n.actor ?? { displayName: 'nasibWNI', avatarKey: null }} size={36} />
            <div className="min-w-0 flex-1 text-xs">
              <p>
                <strong>{n.actor?.displayName ?? 'nasibWNI'}</strong> {LABELS[n.type] ?? 'berinteraksi'}
              </p>
              <p className="mt-0.5 text-ink-500">{formatRelativeTime(n.createdAt)}</p>
            </div>
            {!n.readAt && <span className="mt-1 h-2 w-2 shrink-0 rounded-full bg-brand" aria-label="Belum dibaca" />}
          </Link>
        ))}
      </div>
    </div>
  );
}
