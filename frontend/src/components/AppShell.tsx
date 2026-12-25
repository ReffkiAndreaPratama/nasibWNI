'use client';

import { useEffect, useState, type ReactNode } from 'react';
import Link from 'next/link';
import { usePathname, useRouter } from 'next/navigation';
import {
  Bell, BookOpen, ClipboardList, Home, LayoutDashboard, LogOut, Megaphone, X,
  Search, Settings, Shield, User as UserIcon,
} from 'lucide-react';
import { apiGet, apiPost } from '@/lib/api';
import { initMobileShell } from '@/lib/capacitor';
import { Avatar } from './Avatar';
import type { PublicUser } from '@/lib/types';

type NavItem = { href: string; label: string; icon: typeof Home };

const PRIMARY: NavItem[] = [
  { href: '/beranda', label: 'Beranda', icon: Home },
  { href: '/bank-soal', label: 'Bank Soal', icon: BookOpen },
  { href: '/tryout', label: 'Tryout', icon: ClipboardList },
  { href: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { href: '/notifikasi', label: 'Notifikasi', icon: Bell },
  { href: '/profil', label: 'Profil', icon: UserIcon },
];

const MOBILE: NavItem[] = [
  PRIMARY[0]!, PRIMARY[1]!, PRIMARY[2]!, PRIMARY[4]!, PRIMARY[5]!,
];

export function AppShell({ role, children }: { role?: string; children: ReactNode }) {
  const pathname = usePathname();
  const router = useRouter();

  useEffect(() => {
    void initMobileShell(() => {
      if (pathname !== '/beranda') {
        router.push('/beranda');
        return true;
      }
      return false;
    });
  }, [pathname, router]);

  const [trending, setTrending] = useState<Array<{ hashtag: string; score: number }>>([]);
  const [suggestions, setSuggestions] = useState<Array<PublicUser & { _count: { followers: number } }>>([]);
  const [followed, setFollowed] = useState<Set<string>>(new Set());
  const [announcements, setAnnouncements] = useState<Array<{ id: string; title: string; body: string }>>([]);
  const [dismissed, setDismissed] = useState<Set<string>>(new Set());

  useEffect(() => {
    void apiGet<Array<{ hashtag: string; score: number }>>('/api/v1/trending')
      .then(({ data }) => setTrending(data))
      .catch(() => {});
    void apiGet<Array<PublicUser & { _count: { followers: number } }>>('/api/v1/suggestions')
      .then(({ data }) => setSuggestions(data))
      .catch(() => {});
    void apiGet<Array<{ id: string; title: string; body: string }>>('/api/v1/announcements')
      .then(({ data }) => setAnnouncements(data))
      .catch(() => {});
  }, [pathname]);

  async function follow(userId: string) {
    try {
      const { data } = await apiPost<{ following: boolean }>(`/api/v1/users/${userId}/follow`);
      setFollowed((prev) => {
        const next = new Set(prev);
        if (data.following) next.add(userId);
        else next.delete(userId);
        return next;
      });
    } catch {
      // abaikan bila dibatasi rate limit
    }
  }

  const isActive = (href: string) => pathname === href || pathname.startsWith(`${href}/`);
  const canModerate = role && ['MODERATOR', 'ADMIN', 'SUPER_ADMIN'].includes(role);

  return (
    <div className="min-h-dvh bg-paper text-ink">
      <div className="mx-auto flex max-w-[1280px]">
        {/* Sidebar desktop */}
        <aside className="sticky top-0 hidden h-dvh w-60 shrink-0 flex-col border-r border-line px-4 py-6 lg:flex">
          <Link href="/beranda" className="flex items-center gap-2.5 px-3 text-xl font-extrabold tracking-tight">
            <img src="/logo.svg" alt="" width={28} height={28} />
            <span>nasib<span className="text-brand">WNI</span></span>
          </Link>
          <p className="mt-1 px-3 text-[11px] text-ink-500">Belajar bersama, berjuang bersama</p>
          <nav className="mt-8 flex flex-col gap-1" aria-label="Navigasi utama">
            {PRIMARY.map((item) => {
              const Icon = item.icon;
              return (
                <Link
                  key={item.href}
                  href={item.href}
                  className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium transition-colors ${
                    isActive(item.href) ? 'bg-brand-soft text-brand' : 'text-ink-700 hover:bg-subtle'
                  }`}
                >
                  <Icon size={20} aria-hidden="true" />
                  {item.label}
                </Link>
              );
            })}
            <Link href="/jelajahi" className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium ${isActive('/jelajahi') ? 'bg-brand-soft text-brand' : 'text-ink-700 hover:bg-subtle'}`}>
              <Search size={20} aria-hidden="true" /> Jelajahi
            </Link>
            <Link href="/pengaturan" className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium ${isActive('/pengaturan') ? 'bg-brand-soft text-brand' : 'text-ink-700 hover:bg-subtle'}`}>
              <Settings size={20} aria-hidden="true" /> Pengaturan
            </Link>
            {canModerate && (
              <Link href="/admin" className={`flex items-center gap-3 rounded-xl px-3 py-2.5 text-sm font-medium ${isActive('/admin') ? 'bg-brand-soft text-brand' : 'text-ink-700 hover:bg-subtle'}`}>
                <Shield size={20} aria-hidden="true" /> Admin & Moderasi
              </Link>
            )}
          </nav>
          <div className="mt-auto border-t border-line pt-4">
            <button
              type="button"
              onClick={() => void apiPost('/api/v1/auth/logout').then(() => { window.location.href = '/login'; })}
              className="flex w-full items-center gap-3 rounded-xl px-3 py-2.5 text-sm text-ink-500 hover:bg-subtle hover:text-ink"
            >
              <LogOut size={18} aria-hidden="true" /> Keluar
            </button>
          </div>
        </aside>

        {/* Konten utama */}
        <main className="min-w-0 flex-1 px-4 pb-24 pt-4 sm:px-6 lg:px-8 lg:pb-12 lg:pt-6">
          <div className="mx-auto max-w-[680px]">
            {announcements.filter((a) => !dismissed.has(a.id)).map((a) => (
              <div key={a.id} className="mb-4 flex items-start gap-3 rounded-2xl border border-line bg-brand-soft p-4 text-xs">
                <Megaphone size={17} className="mt-0.5 shrink-0 text-brand" aria-hidden="true" />
                <div className="min-w-0 flex-1">
                  <p className="font-bold text-brand">{a.title}</p>
                  <p className="mt-0.5 text-ink-700">{a.body}</p>
                </div>
                <button type="button" aria-label="Tutup pengumuman" onClick={() => setDismissed((prev) => new Set(prev).add(a.id))} className="text-ink-500">
                  <X size={15} />
                </button>
              </div>
            ))}
            {children}
          </div>
        </main>

        {/* Rail kanan desktop */}
        <aside className="sticky top-0 hidden h-dvh w-[300px] shrink-0 flex-col gap-4 border-l border-line px-5 py-6 xl:flex">
          <Link href="/beranda" className="text-2xl font-extrabold tracking-tight xl:hidden">
            nasib<span className="text-brand">WNI</span>
          </Link>
          <div className="rounded-2xl border border-line bg-card p-4">
            <h2 className="text-sm font-bold">Perjuanganmu hari ini</h2>
            <p className="mt-1 text-xs text-ink-500">Cek progres latihan & target belajarmu.</p>
            <Link href="/dashboard" className="mt-3 inline-flex rounded-lg bg-brand-soft px-3 py-2 text-xs font-semibold text-brand">
              Buka Dashboard
            </Link>
          </div>
          <div className="rounded-2xl border border-line bg-card p-4">
            <h2 className="text-sm font-bold">Trending 24 jam</h2>
            {trending.length === 0 ? (
              <p className="mt-2 text-xs text-ink-500">Belum ada topik aktif.</p>
            ) : (
              <ul className="mt-2 space-y-1.5">
                {trending.map((t, index) => (
                  <li key={t.hashtag}>
                    <Link href={`/topik/${t.hashtag}`} className="flex items-baseline justify-between text-xs hover:text-brand">
                      <span><span className="mr-2 font-bold text-ink-500">{index + 1}.</span>#{t.hashtag}</span>
                      <span className="text-[10px] text-ink-500">{t.score} post</span>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </div>
          {suggestions.length > 0 && (
            <div className="rounded-2xl border border-line bg-card p-4">
              <h2 className="text-sm font-bold">Siap diikuti</h2>
              <ul className="mt-2 space-y-3">
                {suggestions.map((u) => (
                  <li key={u.id} className="flex items-center gap-2">
                    <Link href={`/profil/${u.username}`}><Avatar user={u} size={34} /></Link>
                    <div className="min-w-0 flex-1">
                      <Link href={`/profil/${u.username}`} className="block truncate text-xs font-semibold hover:underline">
                        {u.displayName}
                      </Link>
                      <p className="truncate text-[10px] text-ink-500">@{u.username} · {u._count.followers} pengikut</p>
                    </div>
                    <button type="button" onClick={() => void follow(u.id)}
                      className="rounded-lg bg-brand px-2.5 py-1 text-[11px] font-semibold text-white">
                      {followed.has(u.id) ? 'Mengikuti' : 'Ikuti'}
                    </button>
                  </li>
                ))}
              </ul>
            </div>
          )}
          <div className="rounded-2xl border border-line bg-card p-4">
            <h2 className="text-sm font-bold">Info SKD</h2>
            <p className="mt-1 text-xs leading-relaxed text-ink-500">
              Penilaian tryout mengikuti profil regulasi aktif yang dapat dikonfigurasi admin.
              Selalu cek pengumuman resmi BKN/PANRB untuk ketentuan terbaru.
            </p>
          </div>
        </aside>
      </div>

      {/* Bottom navigation mobile + safe area APK */}
      <nav
        aria-label="Navigasi bawah"
        className="fixed inset-x-0 bottom-0 z-40 border-t border-line bg-card/95 backdrop-blur lg:hidden"
        style={{ paddingBottom: 'env(safe-area-inset-bottom, 0px)' }}
      >
        <div className="mx-auto grid max-w-lg grid-cols-5">
          {MOBILE.map((item) => {
            const Icon = item.icon;
            return (
              <Link
                key={item.href}
                href={item.href}
                className={`flex min-h-[56px] flex-col items-center justify-center gap-0.5 text-[10px] font-medium ${
                  isActive(item.href) ? 'text-brand' : 'text-ink-500'
                }`}
              >
                <Icon size={21} aria-hidden="true" />
                {item.label}
              </Link>
            );
          })}
        </div>
      </nav>
    </div>
  );
}
