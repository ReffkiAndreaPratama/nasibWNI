'use client';

import { useEffect, useState } from 'react';
import Link from 'next/link';
import { Settings } from 'lucide-react';
import { apiGet, formatRelativeTime } from '@/lib/api';
import type { FeedPost, PublicUser } from '@/lib/types';
import { Avatar } from './Avatar';
import { PostCard } from './PostCard';

type OwnProfile = PublicUser & {
  bio: string | null;
  email: string; isVerified: boolean; createdAt: string;
  _count: { posts: number; followers: number; following: number };
};
type Post = FeedPost;

export function ProfilScreen() {
  const [me, setMe] = useState<OwnProfile | null>(null);
  const [posts, setPosts] = useState<Post[]>([]);

  useEffect(() => {
    void apiGet<OwnProfile>('/api/v1/me/profile').then(async ({ data }) => {
      setMe(data);
      const { data: userData } = await apiGet<{ posts: Post[] }>(`/api/v1/users/by-username/${data.username}`);
      setPosts(userData.posts);
    });
  }, []);

  if (!me) return <p className="py-10 text-center text-sm text-ink-500">Memuat profil...</p>;

  return (
    <div className="space-y-4">
      <div className="rounded-2xl border border-line bg-card p-5">
        <div className="flex items-start gap-4">
          <Avatar user={me} size={64} />
          <div className="min-w-0 flex-1">
            <div className="flex items-start justify-between gap-2">
              <div>
                <h1 className="text-lg font-extrabold">{me.displayName}</h1>
                <p className="text-xs text-ink-500">@{me.username} · Bergabung {formatRelativeTime(me.createdAt)}</p>
              </div>
              <Link href="/pengaturan" aria-label="Pengaturan" className="rounded-xl border border-line p-2 text-ink-500 hover:bg-subtle">
                <Settings size={17} />
              </Link>
            </div>
            {me.bio && <p className="mt-2 text-sm text-ink-700">{me.bio}</p>}
            <div className="mt-3 flex gap-4 text-xs">
              <span><strong>{me._count.posts}</strong> postingan</span>
              <span><strong>{me._count.followers}</strong> pengikut</span>
              <span><strong>{me._count.following}</strong> mengikuti</span>
            </div>
          </div>
        </div>
      </div>
      <h2 className="text-sm font-bold">Postingan saya</h2>
      {posts.length === 0 ? <p className="rounded-2xl border border-line bg-card p-8 text-center text-sm text-ink-500">Belum ada postingan.</p> :
        posts.map((p) => <PostCard key={p.id} post={p} currentUserId={me.id} onChange={() => window.location.reload()} />)}
    </div>
  );
}
