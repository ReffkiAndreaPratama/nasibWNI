'use client';

import { useEffect, useState, type FormEvent } from 'react';
import { API_BASE, apiGet, apiPatch } from '@/lib/api';
import { Avatar } from './Avatar';

type Profile = {
  displayName: string; bio: string | null; avatarKey: string | null;
  email: string; username: string; dailyQuestionTarget?: number;
};

/** Label manusia untuk kunci preferensi backend (urutan tampil konsisten). */
const PREF_LABELS: Record<string, string> = {
  POST_LIKE: 'Suka pada postinganmu',
  POST_COMMENT: 'Komentar pada postinganmu',
  COMMENT_REPLY: 'Balasan komentar untukmu',
  USER_FOLLOW: 'Pengikut baru',
  POST_REPOST: 'Posting ulang postinganmu',
  ANNOUNCEMENT: 'Pengumuman resmi nasibWNI',
};
const PREF_ORDER = Object.keys(PREF_LABELS);

export function PengaturanScreen() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [displayName, setDisplayName] = useState('');
  const [bio, setBio] = useState('');
  const [target, setTarget] = useState(20);
  const [status, setStatus] = useState('');
  const [uploading, setUploading] = useState(false);
  const [prefs, setPrefs] = useState<Record<string, boolean>>({});

  useEffect(() => {
    void apiGet<{ prefs: Record<string, boolean> }>('/api/v1/me/notification-prefs')
      .then(({ data }) => setPrefs(data.prefs))
      .catch(() => {});
    void Promise.all([apiGet<Profile>('/api/v1/me/profile'), apiGet<{ goal: { dailyQuestionTarget: number } }>('/api/v1/dashboard')])
      .then(([p, d]) => {
        setProfile(p.data);
        setDisplayName(p.data.displayName);
        setBio(p.data.bio ?? '');
        setTarget(d.data.goal?.dailyQuestionTarget ?? 20);
      });
  }, []);

  async function save(event: FormEvent) {
    event.preventDefault();
    setStatus('Menyimpan...');
    try {
      await apiPatch('/api/v1/me/profile', {
        displayName,
        bio: bio.trim() || null,
        dailyQuestionTarget: target,
      });
      setStatus('Perubahan tersimpan.');
    } catch (e) {
      setStatus(e instanceof Error ? e.message : 'Gagal menyimpan.');
    }
  }

  async function uploadAvatar(file: File | undefined) {
    if (!file) return;
    if (file.size > 2 * 1024 * 1024) {
      setStatus('Foto profil maksimal 2 MB.');
      return;
    }
    setUploading(true);
    setStatus('Mengunggah foto profil...');
    try {
      const form = new FormData();
      form.append('file', file);
      const response = await fetch(`${API_BASE}/api/v1/me/avatar`, { method: 'POST', body: form, credentials: 'include' });
      const payload = await response.json();
      if (!response.ok) throw new Error(payload.error?.message ?? 'Unggah gagal.');
      setProfile((prev) => prev ? { ...prev, avatarKey: payload.data.avatarKey } : prev);
      setStatus('Foto profil diperbarui.');
    } catch (e) {
      setStatus(e instanceof Error ? e.message : 'Unggah gagal.');
    } finally {
      setUploading(false);
    }
  }

  return (
    <div className="space-y-4">
      <header>
        <h1 className="text-xl font-extrabold">Pengaturan Akun</h1>
        <p className="text-xs text-ink-500">Atur identitas, foto profil & target belajarmu.</p>
      </header>
      <form onSubmit={save} className="space-y-4 rounded-2xl border border-line bg-card p-5">
        <div className="flex items-center gap-4 border-b border-line pb-4">
          {profile && <Avatar user={profile} size={64} />}
          <div>
            <p className="text-xs font-bold">Foto profil</p>
            <p className="text-[11px] text-ink-500">JPG/PNG/WebP/GIF, maksimal 2 MB.</p>
            <label className={`mt-2 inline-flex cursor-pointer rounded-lg border border-line px-3 py-1.5 text-xs font-semibold ${uploading ? 'opacity-50' : 'hover:bg-subtle'}`}>
              {uploading ? 'Mengunggah...' : 'Unggah Foto'}
              <input type="file" accept="image/jpeg,image/png,image/webp,image/gif" className="hidden"
                onChange={(e) => void uploadAvatar(e.target.files?.[0])} />
            </label>
          </div>
        </div>
        <div>
          <label htmlFor="username" className="block text-xs font-semibold">Username</label>
          <input id="username" value={profile?.username ?? ''} disabled className="mt-1 w-full rounded-xl border border-line bg-subtle px-3 py-2 text-sm text-ink-500" />
        </div>
        <div>
          <label htmlFor="email" className="block text-xs font-semibold">Email</label>
          <input id="email" value={profile?.email ?? ''} disabled className="mt-1 w-full rounded-xl border border-line bg-subtle px-3 py-2 text-sm text-ink-500" />
        </div>
        <div>
          <label htmlFor="displayName" className="block text-xs font-semibold">Nama tampilan</label>
          <input id="displayName" value={displayName} onChange={(e) => setDisplayName(e.target.value)} required maxLength={50}
            className="mt-1 w-full rounded-xl border border-line bg-subtle px-3 py-2 text-sm" />
        </div>
        <div>
          <label htmlFor="bio" className="block text-xs font-semibold">Bio</label>
          <textarea id="bio" value={bio} onChange={(e) => setBio(e.target.value)} maxLength={160} rows={2}
            className="mt-1 w-full rounded-xl border border-line bg-subtle px-3 py-2 text-sm" />
        </div>
        <div>
          <label htmlFor="target" className="block text-xs font-semibold">Target soal per hari</label>
          <input id="target" type="number" min={1} max={200} value={target} onChange={(e) => setTarget(Number(e.target.value))}
            className="mt-1 w-32 rounded-xl border border-line bg-subtle px-3 py-2 text-sm" />
        </div>
        {status && <p className="text-xs text-brand" role="status">{status}</p>}
        <button type="submit" className="rounded-xl bg-brand px-5 py-2.5 text-xs font-semibold text-white hover:bg-brand-hover">Simpan Perubahan</button>
      </form>

      {Object.keys(prefs).length > 0 && (
        <section className="rounded-2xl border border-line bg-card p-5">
          <h2 className="text-sm font-bold">Preferensi Notifikasi</h2>
          <p className="mt-1 text-xs text-ink-500">Matikan jenis notifikasi yang tidak ingin kamu terima. Perubahan langsung tersimpan.</p>
          <div className="mt-3 divide-y divide-line">
            {PREF_ORDER.filter((key) => key in prefs).map((key) => {
              const enabled = prefs[key];
              return (
              <label key={key} className="flex items-center justify-between gap-4 py-2.5 text-xs">
                <span className="font-medium text-ink-700">{PREF_LABELS[key]}</span>
                <input
                  type="checkbox"
                  checked={enabled}
                  onChange={async (e) => {
                    const next = { ...prefs, [key]: e.target.checked };
                    setPrefs(next);
                    try { await apiPatch('/api/v1/me/notification-prefs', { prefs: { [key]: e.target.checked } }); }
                    catch { setStatus('Gagal menyimpan preferensi notifikasi.'); }
                  }}
                  className="h-4 w-4 accent-[var(--brand-primary)]"
                />
              </label>
              );
            })}
          </div>
        </section>
      )}
    </div>
  );
}
