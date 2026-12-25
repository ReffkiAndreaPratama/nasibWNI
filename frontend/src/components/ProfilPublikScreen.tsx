'use client';

import { useEffect, useState } from 'react';
import { apiGet, apiPost, formatRelativeTime } from '@/lib/api';
import type { FeedPost, PublicUser } from '@/lib/types';
import { Avatar } from './Avatar';
import { useAuth } from './AuthProvider';
import { PostCard } from './PostCard';

type PublicProfile = PublicUser & {
  bio: string | null; createdAt: string;
  _count: { posts: number; followers: number; following: number };
  viewer: { following: boolean; blocked: boolean; muted: boolean; isSelf: boolean };
  posts: FeedPost[];
};

export function ProfilPublikScreen({ username }: { username: string }) {
  const { user } = useAuth();
  const currentUserId = user?.id ?? '';
  const [profile, setProfile] = useState<PublicProfile | null>(null);
  const [error, setError] = useState('');

  async function load() {
    try {
      const { data } = await apiGet<PublicProfile>(`/api/v1/users/by-username/${encodeURIComponent(username)}`);
      setProfile(data);
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Pengguna tidak ditemukan.');
    }
  }

  useEffect(() => { void load(); }, [username]);

  if (!profile) return <p className="py-10 text-center text-sm text-ink-500">{error || 'Memuat profil...'}</p>;

  return (
    <div className="space-y-4">
      <div className="rounded-2xl border border-line bg-card p-5">
        <div className="flex items-start gap-4">
          <Avatar user={profile} size={64} />
          <div className="min-w-0 flex-1">
            <h1 className="text-lg font-extrabold">{profile.displayName}</h1>
            <p className="text-xs text-ink-500">@{profile.username} · Bergabung {formatRelativeTime(profile.createdAt)}</p>
            {profile.bio && <p className="mt-2 text-sm text-ink-700">{profile.bio}</p>}
            <div className="mt-3 flex gap-4 text-xs">
              <span><strong>{profile._count.posts}</strong> postingan</span>
              <span><strong>{profile._count.followers}</strong> pengikut</span>
              <span><strong>{profile._count.following}</strong> mengikuti</span>
            </div>
          </div>
        </div>
        {!profile.viewer.isSelf && (
          <div className="mt-4 flex flex-wrap gap-2 border-t border-line pt-3">
            <button type="button" onClick={() => void apiPost(`/api/v1/users/${profile.id}/follow`).then(load)}
              className={`rounded-xl px-4 py-2 text-xs font-semibold ${profile.viewer.following ? 'border border-line bg-subtle' : 'bg-brand text-white'}`}>
              {profile.viewer.following ? 'Mengikuti' : 'Ikuti'}
            </button>
            <button type="button" onClick={() => void apiPost(`/api/v1/users/${profile.id}/mute`).then(load)}
              className="rounded-xl border border-line px-4 py-2 text-xs">
              {profile.viewer.muted ? 'Batalkan Bisukan' : 'Bisukan'}
            </button>
            <button type="button" onClick={() => void apiPost(`/api/v1/users/${profile.id}/block`).then(load)}
              className="rounded-xl border border-line px-4 py-2 text-xs text-brand">
              {profile.viewer.blocked ? 'Batalkan Blokir' : 'Blokir'}
            </button>
          </div>
        )}
      </div>
      {profile.posts.map((post) => (
        <PostCard key={post.id} post={post} currentUserId={currentUserId} onChange={() => void load()} />
      ))}
    </div>
  );
}
