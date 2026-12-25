'use client';

import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { Pencil, Sparkles, X } from 'lucide-react';
import { apiDelete, apiGet, apiPatch, apiPost } from '@/lib/api';

type Stats = {
  users: number; questions: number; posts: number; tryouts: number;
  openReports: number; openFlags: number; completedTryouts: number;
};
type Report = {
  id: string; targetType: string; targetId: string; reason: string; detail: string | null;
  status: string; createdAt: string; reporter: { username: string };
};
type Question = {
  id: string; stem: string; status: string; correctKey: string;
  category: { code: string }; topic: { name: string };
};
type ScoringProfile = {
  id: string; name: string; regulationRef: string; durationMinutes: number;
  minTwk: number; minTiu: number; minTkp: number; minTotal: number; isActive: boolean;
};
type Announcement = { id: string; title: string; body: string; createdAt: string };
type Cat = { id: string; code: string; name: string; description: string | null; position: number; _count: { topics: number; questions: number } };
type Topic = { id: string; categoryId: string; name: string; slug: string; position: number };
type AdminUser = {
  id: string; username: string; email: string; role: string; isSuspended: boolean;
};

const TABS = ['Ringkasan', 'Laporan', 'Lapor Soal', 'Soal', 'Kategori & Materi', 'Tryout', 'Penilaian', 'Pengumuman', 'Pengguna', 'Audit Log'] as const;
type Tab = (typeof TABS)[number];

export function AdminScreen({ role }: { role: string }) {
  const [tab, setTab] = useState<Tab>('Ringkasan');
  const [stats, setStats] = useState<Stats | null>(null);
  const [reports, setReports] = useState<Report[]>([]);
  const [questions, setQuestions] = useState<Question[]>([]);
  const [profiles, setProfiles] = useState<ScoringProfile[]>([]);
  const [announcements, setAnnouncements] = useState<Announcement[]>([]);
  const [users, setUsers] = useState<AdminUser[]>([]);
  const [cats, setCats] = useState<Cat[]>([]);
  const [topicList, setTopicList] = useState<Topic[]>([]);
  const [tryoutRows, setTryoutRows] = useState<Array<{ id: string; title: string; status: string; scoringProfile?: { name: string }; _count?: { questions: number } }>>([]);
  const [flags, setFlags] = useState<Array<{ id: string; questionId: string; reason: string; detail: string | null; username: string; stem: string; status: string }>>([]);
  const [auditRows, setAuditRows] = useState<Array<{ id: string; action: string; targetType: string; actor: string; createdAt: string }>>([]);
  const [message, setMessage] = useState('');

  const loadTab = useCallback(async (active: Tab) => {
    try {
      if (active === 'Ringkasan') setStats((await apiGet<Stats>('/api/v1/admin/stats')).data);
      if (active === 'Laporan') setReports((await apiGet<{ reports: Report[] }>('/api/v1/admin/reports')).data.reports);
      if (active === 'Soal') setQuestions((await apiGet<Question[]>('/api/v1/admin/questions')).data);
      if (active === 'Penilaian') setProfiles((await apiGet<ScoringProfile[]>('/api/v1/admin/scoring-profiles')).data);
      if (active === 'Pengumuman') setAnnouncements((await apiGet<Announcement[]>('/api/v1/admin/announcements')).data);
      if (active === 'Lapor Soal') setFlags((await apiGet<typeof flags>('/api/v1/admin/question-flags')).data);
      if (active === 'Audit Log') setAuditRows((await apiGet<typeof auditRows>('/api/v1/admin/audit-logs')).data);
      if (active === 'Tryout') setTryoutRows((await apiGet<typeof tryoutRows>('/api/v1/admin/tryouts')).data);
      if (active === 'Pengguna') setUsers((await apiGet<AdminUser[]>('/api/v1/admin/users')).data);
      if (active === 'Kategori & Materi') {
        const data = (await apiGet<{ categories: Cat[]; topics: Topic[] }>('/api/v1/admin/categories')).data;
        setCats(data.categories);
        setTopicList(data.topics);
      }
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'Gagal memuat data admin.');
    }
  }, []);

  useEffect(() => {
    void apiGet<Stats>('/api/v1/admin/stats').then(({ data }) => setStats(data)).catch(() => {});
  }, []);
  useEffect(() => { void loadTab(tab); }, [tab, loadTab]);

  async function act(reportId: string, action: 'DISMISS' | 'HIDE' | 'RESTORE') {
    const reason = window.prompt('Alasan tindakan moderasi:');
    if (!reason) return;
    try {
      await apiPatch('/api/v1/admin/reports', { reportId, action, reason });
      setMessage('Laporan ditindaklanjuti.');
      await loadTab('Laporan');
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'Gagal menindaklanjuti laporan.');
    }
  }

  async function publishAnnouncement(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = new FormData(event.currentTarget);
    try {
      await apiPost('/api/v1/admin/announcements', {
        title: String(form.get('title') ?? ''),
        body: String(form.get('body') ?? ''),
      });
      event.currentTarget.reset();
      setMessage('Pengumuman diterbitkan.');
      await loadTab('Pengumuman');
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'Gagal menerbitkan pengumuman.');
    }
  }

  async function activateProfile(id: string) {
    try {
      await apiPatch('/api/v1/admin/scoring-profiles', { id, isActive: true });
      setMessage('Profil penilaian aktif diperbarui.');
      await loadTab('Penilaian');
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'Gagal mengaktifkan profil.');
    }
  }

  async function editQuestion(q: Question) {
    const stem = window.prompt('Edit teks soal:', q.stem);
    if (!stem) return;
    const status = window.prompt('Status (DRAFT / REVIEW / PUBLISHED / ARCHIVED):', q.status);
    if (!status) return;
    try {
      await apiPatch(`/api/v1/admin/questions/${q.id}`, { stem, status: status.toUpperCase() });
      setMessage('Soal diperbarui.');
      await loadTab('Soal');
    } catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal mengedit soal.'); }
  }

  async function deleteQuestion(q: Question) {
    if (!window.confirm('Hapus soal ini?')) return;
    try {
      await apiDelete(`/api/v1/admin/questions/${q.id}`);
      setMessage('Soal dihapus.');
      await loadTab('Soal');
    } catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal menghapus soal.'); }
  }

  async function deleteUser(u: AdminUser) {
    if (!window.confirm(`Hapus (soft delete) akun @${u.username}?`)) return;
    try {
      await apiDelete(`/api/v1/admin/users/${u.id}`);
      setMessage('Akun dihapus.');
      await loadTab('Pengguna');
    } catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal menghapus akun.'); }
  }

  async function toggleSuspend(user: AdminUser) {
    try {
      await apiPatch('/api/v1/admin/users', { userId: user.id, isSuspended: !user.isSuspended });
      await loadTab('Pengguna');
    } catch (e) {
      setMessage(e instanceof Error ? e.message : 'Gagal memperbarui pengguna.');
    }
  }

  return (
    <div className="space-y-4">
      <header>
        <h1 className="text-xl font-extrabold">Admin & Moderasi</h1>
        <p className="text-xs text-ink-500">Role aktif: {role}</p>
      </header>

      <div className="flex gap-1.5 overflow-x-auto pb-1">
        {TABS.map((item) => (
          <button key={item} type="button" onClick={() => setTab(item)}
            className={`shrink-0 rounded-xl px-3 py-2 text-xs font-semibold ${tab === item ? 'bg-brand text-white' : 'border border-line bg-card text-ink-700'}`}>
            {item}
          </button>
        ))}
      </div>
      {message && <p className="rounded-lg bg-brand-soft px-3 py-2 text-xs text-brand" role="status">{message}</p>}

      {tab === 'Ringkasan' && stats && (
        <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
          {([
            ['Pengguna', stats.users], ['Soal', stats.questions], ['Postingan', stats.posts],
            ['Tryout', stats.tryouts], ['Laporan terbuka', stats.openReports],
            ['Lapor soal', stats.openFlags], ['Tryout selesai', stats.completedTryouts],
          ] as const).map(([label, value]) => (
            <div key={label} className="rounded-2xl border border-line bg-card p-4">
              <p className="text-[11px] text-ink-500">{label}</p>
              <p className="mt-1 text-2xl font-extrabold tabular-nums">{value}</p>
            </div>
          ))}
        </div>
      )}

      {tab === 'Laporan' && (
        <div className="space-y-2">
          {reports.length === 0 && <p className="rounded-2xl border border-line bg-card p-6 text-center text-xs text-ink-500">Tidak ada laporan terbuka.</p>}
          {reports.map((r) => (
            <div key={r.id} className="rounded-2xl border border-line bg-card p-4 text-xs">
              <p className="font-bold">{r.targetType} · {r.reason} <span className="font-normal text-ink-500">(oleh @{r.reporter.username})</span></p>
              {r.detail && <p className="mt-1 text-ink-700">{r.detail}</p>}
              <div className="mt-3 flex gap-2">
                <button type="button" onClick={() => void act(r.id, 'HIDE')} className="rounded-lg bg-brand px-3 py-1.5 font-semibold text-white">Sembunyikan</button>
                <button type="button" onClick={() => void act(r.id, 'DISMISS')} className="rounded-lg border border-line px-3 py-1.5">Tolak</button>
              </div>
            </div>
          ))}
        </div>
      )}

      {tab === 'Lapor Soal' && (
        <div className="space-y-2">
          {flags.length === 0 && <p className="rounded-2xl border border-line bg-card p-6 text-center text-xs text-ink-500">Tidak ada laporan soal terbuka.</p>}
          {flags.map((f) => (
            <div key={f.id} className="rounded-2xl border border-line bg-card p-4 text-xs">
              <p className="font-bold">{f.reason} <span className="font-normal text-ink-500">(oleh @{f.username})</span></p>
              <p className="mt-1 line-clamp-2 text-ink-700">{f.stem}</p>
              {f.detail && <p className="mt-1 text-ink-500">Catatan: {f.detail}</p>}
              <div className="mt-3 flex gap-3">
                <button type="button" onClick={async () => {
                  if (!window.confirm('Tandai laporan ditindaklanjuti & arsipkan soal?')) return;
                  try { await apiPatch(`/api/v1/admin/question-flags/${f.id}`, { status: 'ACTIONED', archiveQuestion: true }); await loadTab('Lapor Soal'); }
                  catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal memproses.'); }
                }} className="font-semibold text-brand">Tindaklanjuti & Arsipkan</button>
                <button type="button" onClick={async () => {
                  await apiPatch(`/api/v1/admin/question-flags/${f.id}`, { status: 'DISMISSED' });
                  await loadTab('Lapor Soal');
                }} className="text-ink-500">Tolak Laporan</button>
              </div>
            </div>
          ))}
        </div>
      )}

      {tab === 'Audit Log' && (
        <div className="space-y-1.5">
          {auditRows.length === 0 && <p className="rounded-2xl border border-line bg-card p-6 text-center text-xs text-ink-500">Belum ada aktivitas admin.</p>}
          {auditRows.map((l) => (
            <div key={l.id} className="rounded-xl border border-line bg-card px-4 py-2.5 text-xs">
              <span className="font-bold">{l.action}</span> · {l.targetType} · @{l.actor}
              <span className="ml-2 text-ink-500">{new Date(l.createdAt).toLocaleString('id-ID')}</span>
            </div>
          ))}
        </div>
      )}

      {tab === 'Soal' && (
        <div className="space-y-2">
          <button type="button" onClick={async () => {
            try {
              const { data } = await apiPost<{ generated: number; inserted: number }>('/api/v1/admin/questions/generate', { count: 20 });
              setMessage(`Generator TIU: ${data.inserted} soal orisinal baru ditambahkan.`);
              await loadTab('Soal');
            } catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal generate soal.'); }
          }} className="rounded-xl border border-line bg-card px-4 py-2.5 text-xs font-semibold text-brand">
            <Sparkles size={14} className="mr-1.5 inline" aria-hidden="true" /> Generate 20 Soal TIU Orisinal
          </button>
          <p className="text-xs text-ink-500">Tambah soal baru via form di bawah (atau `POST /api/v1/admin/questions`); edit & hapus tersedia pada tiap soal.</p>
          <form onSubmit={async (event) => {
            event.preventDefault();
            const f = new FormData(event.currentTarget);
            try {
              await apiPost('/api/v1/admin/questions', {
                categoryCode: String(f.get('categoryCode')), topicId: String(f.get('topicId')),
                difficulty: String(f.get('difficulty')), stem: String(f.get('stem')),
                options: ['A','B','C','D','E'].map((key) => ({ key, text: String(f.get('opt' + key)) })),
                correctKey: String(f.get('correctKey')), explanation: String(f.get('explanation')),
                status: String(f.get('status')),
              });
              event.currentTarget.reset();
              setMessage('Soal baru ditambahkan.');
              await loadTab('Soal');
            } catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal menambah soal.'); }
          }} className="space-y-2 rounded-2xl border border-line bg-card p-4 text-xs">
            <p className="font-bold">Tambah Soal Baru</p>
            <div className="grid gap-2 sm:grid-cols-3">
              <select name="categoryCode" className="rounded-lg border border-line bg-subtle px-2 py-2"><option>TWK</option><option>TIU</option><option>TKP</option></select>
              <select name="topicId" className="rounded-lg border border-line bg-subtle px-2 py-2">
                {topicList.length === 0 ? <option value="">Muat ulang tab Kategori & Materi dulu</option> :
                  topicList.map((t) => <option key={t.id} value={t.id}>{cats.find((c) => c.id === t.categoryId)?.code} · {t.name}</option>)}
              </select>
              <select name="difficulty" className="rounded-lg border border-line bg-subtle px-2 py-2"><option>MUDAH</option><option>SEDANG</option><option>SULIT</option></select>
            </div>
            <textarea name="stem" required minLength={10} rows={2} placeholder="Teks pertanyaan..." className="w-full rounded-lg border border-line bg-subtle px-2 py-2" />
            <div className="grid gap-2 sm:grid-cols-5">
              {['A','B','C','D','E'].map((k) => <input key={k} name={'opt'+k} required placeholder={'Opsi '+k} className="rounded-lg border border-line bg-subtle px-2 py-2" />)}
            </div>
            <div className="grid gap-2 sm:grid-cols-3">
              <select name="correctKey" className="rounded-lg border border-line bg-subtle px-2 py-2"><option>A</option><option>B</option><option>C</option><option>D</option><option>E</option></select>
              <select name="status" className="rounded-lg border border-line bg-subtle px-2 py-2"><option>PUBLISHED</option><option>REVIEW</option><option>DRAFT</option></select>
              <button type="submit" className="rounded-lg bg-brand px-3 py-2 font-semibold text-white">Simpan Soal</button>
            </div>
            <textarea name="explanation" required minLength={5} rows={2} placeholder="Pembahasan..." className="w-full rounded-lg border border-line bg-subtle px-2 py-2" />
          </form>
          {questions.slice(0, 30).map((q) => (
            <div key={q.id} className="rounded-2xl border border-line bg-card p-4 text-xs">
              <p className="text-[11px] text-ink-500">{q.category.code} · {q.topic.name} · {q.status} · Kunci {q.correctKey}</p>
              <p className="mt-1 line-clamp-2">{q.stem}</p>
              <div className="mt-2 flex gap-3">
                <button type="button" onClick={() => void editQuestion(q)} className="font-semibold text-brand">Edit</button>
                <button type="button" onClick={() => void deleteQuestion(q)} className="text-ink-500">Hapus</button>
              </div>
            </div>
          ))}
        </div>
      )}

      {tab === 'Kategori & Materi' && (
        <div className="space-y-4">
          <form onSubmit={async (event) => {
            event.preventDefault();
            const f = new FormData(event.currentTarget);
            try {
              await apiPost('/api/v1/admin/categories', {
                code: String(f.get('code')), name: String(f.get('name')),
                description: String(f.get('description') ?? ''), position: Number(f.get('position') ?? 0),
              });
              event.currentTarget.reset();
              setMessage('Kategori disimpan.');
              await loadTab('Kategori & Materi');
            } catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal menyimpan kategori.'); }
          }} className="space-y-2 rounded-2xl border border-line bg-card p-4 text-xs">
            <p className="font-bold">Kategori (TWK / TIU / TKP)</p>
            <div className="grid gap-2 sm:grid-cols-4">
              <select name="code" className="rounded-lg border border-line bg-subtle px-2 py-2"><option>TWK</option><option>TIU</option><option>TKP</option></select>
              <input name="name" required placeholder="Nama kategori" className="rounded-lg border border-line bg-subtle px-2 py-2" />
              <input name="description" placeholder="Deskripsi" className="rounded-lg border border-line bg-subtle px-2 py-2" />
              <button type="submit" className="rounded-lg bg-brand px-3 py-2 font-semibold text-white">Simpan</button>
            </div>
          </form>
          {cats.map((c) => (
            <div key={c.id} className="rounded-2xl border border-line bg-card p-4 text-xs">
              <div className="flex items-center justify-between">
                <p className="font-bold">{c.code} · {c.name} <span className="font-normal text-ink-500">({c._count.topics} materi, {c._count.questions} soal)</span></p>
                <div className="flex gap-3">
                  <button type="button" onClick={async () => {
                    const name = window.prompt('Edit nama kategori:', c.name);
                    if (!name) return;
                    await apiPatch(`/api/v1/admin/categories/${c.id}`, { name });
                    await loadTab('Kategori & Materi');
                  }} className="font-semibold text-brand">Edit</button>
                  <button type="button" onClick={async () => {
                    if (!window.confirm('Hapus kategori ini?')) return;
                    try { await apiDelete(`/api/v1/admin/categories/${c.id}`); await loadTab('Kategori & Materi'); }
                    catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal menghapus.'); }
                  }} className="text-ink-500">Hapus</button>
                </div>
              </div>
              <form onSubmit={async (event) => {
                event.preventDefault();
                const f = new FormData(event.currentTarget);
                try {
                  await apiPost('/api/v1/admin/topics', {
                    categoryId: c.id, name: String(f.get('name')), position: Number(f.get('position') ?? 0),
                  });
                  event.currentTarget.reset();
                  await loadTab('Kategori & Materi');
                } catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal menambah materi.'); }
              }} className="mt-2 flex gap-2">
                <input name="name" required placeholder="Materi baru..." className="min-w-0 flex-1 rounded-lg border border-line bg-subtle px-2 py-1.5" />
                <input name="position" type="number" defaultValue={0} className="w-16 rounded-lg border border-line bg-subtle px-2 py-1.5" />
                <button type="submit" className="rounded-lg border border-line px-3 py-1.5 font-semibold">+ Materi</button>
              </form>
              <ul className="mt-2 flex flex-wrap gap-1.5">
                {topicList.filter((t) => t.categoryId === c.id).map((t) => (
                  <li key={t.id} className="flex items-center gap-1 rounded-full bg-subtle px-2.5 py-1">
                    <span>{t.name}</span>
                    <button type="button" aria-label={`Edit ${t.name}`} onClick={async () => {
                      const name = window.prompt('Edit nama materi:', t.name);
                      if (!name) return;
                      await apiPatch(`/api/v1/admin/topics/${t.id}`, { name });
                      await loadTab('Kategori & Materi');
                    }} className="text-brand"><Pencil size={11} /></button>
                    <button type="button" aria-label={`Hapus ${t.name}`} onClick={async () => {
                      if (!window.confirm(`Hapus materi ${t.name}?`)) return;
                      try { await apiDelete(`/api/v1/admin/topics/${t.id}`); await loadTab('Kategori & Materi'); }
                      catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal menghapus materi.'); }
                    }} className="text-ink-500"><X size={11} /></button>
                  </li>
                ))}
              </ul>
            </div>
          ))}
        </div>
      )}

      {tab === 'Tryout' && (
        <div className="space-y-2">
          {Array.isArray(tryoutRows) && tryoutRows.map((t) => (
            <div key={t.id} className="flex items-center justify-between rounded-2xl border border-line bg-card p-4 text-xs">
              <div>
                <p className="font-bold">{t.title}</p>
                <p className="text-ink-500">{t.status} · {t.scoringProfile?.name} · {t._count?.questions ?? 0} soal</p>
              </div>
              <div className="flex gap-3">
                <button type="button" onClick={async () => {
                  const title = window.prompt('Edit judul tryout:', t.title);
                  if (!title) return;
                  await apiPatch(`/api/v1/admin/tryouts/${t.id}`, { title });
                  await loadTab('Tryout');
                }} className="font-semibold text-brand">Edit</button>
                <button type="button" onClick={async () => {
                  if (!window.confirm('Arsipkan tryout ini?')) return;
                  await apiDelete(`/api/v1/admin/tryouts/${t.id}`);
                  await loadTab('Tryout');
                }} className="text-ink-500">Arsipkan</button>
              </div>
            </div>
          ))}
        </div>
      )}

      {tab === 'Penilaian' && (
        <div className="space-y-4">
          <form onSubmit={async (event) => {
            event.preventDefault();
            const f = new FormData(event.currentTarget);
            try {
              await apiPost('/api/v1/admin/scoring-profiles', {
                name: String(f.get('name')), regulationRef: String(f.get('regulationRef')),
                durationMinutes: Number(f.get('durationMinutes')),
                twkCount: 30, tiuCount: 35, tkpCount: 45,
                twkPointsPerCorrect: 5, tiuPointsPerCorrect: 5,
                tkpWeights: { A: 1, B: 2, C: 3, D: 4, E: 5 },
                minTwk: Number(f.get('minTwk')), minTiu: Number(f.get('minTiu')),
                minTkp: Number(f.get('minTkp')), minTotal: Number(f.get('minTotal')),
                effectiveFrom: new Date().toISOString().slice(0, 10), isActive: false,
                notes: String(f.get('notes') ?? ''),
              });
              event.currentTarget.reset();
              setMessage('Profil penilaian dibuat.');
              await loadTab('Penilaian');
            } catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal membuat profil.'); }
          }} className="space-y-2 rounded-2xl border border-line bg-card p-4 text-xs">
            <p className="font-bold">Buat Profil Penilaian Baru</p>
            <input name="name" required placeholder="Nama profil" className="w-full rounded-lg border border-line bg-subtle px-2 py-2" />
            <input name="regulationRef" required placeholder="Referensi regulasi (KepmenPANRB...)" className="w-full rounded-lg border border-line bg-subtle px-2 py-2" />
            <div className="grid grid-cols-2 gap-2 sm:grid-cols-5">
              <input name="durationMinutes" type="number" defaultValue={100} placeholder="Menit" className="rounded-lg border border-line bg-subtle px-2 py-2" />
              <input name="minTwk" type="number" defaultValue={65} placeholder="Min TWK" className="rounded-lg border border-line bg-subtle px-2 py-2" />
              <input name="minTiu" type="number" defaultValue={80} placeholder="Min TIU" className="rounded-lg border border-line bg-subtle px-2 py-2" />
              <input name="minTkp" type="number" defaultValue={166} placeholder="Min TKP" className="rounded-lg border border-line bg-subtle px-2 py-2" />
              <input name="minTotal" type="number" defaultValue={311} placeholder="Min Total" className="rounded-lg border border-line bg-subtle px-2 py-2" />
            </div>
            <button type="submit" className="rounded-lg bg-brand px-3 py-2 font-semibold text-white">Simpan Profil</button>
          </form>
          {profiles.map((p) => (
            <div key={p.id} className="rounded-2xl border border-line bg-card p-4 text-xs">
              <div className="flex justify-between gap-2">
                <p className="font-bold">{p.name}</p>
                {p.isActive ? <span className="rounded-full bg-success-soft px-2 py-0.5 text-success">Aktif</span> : null}
              </div>
              <p className="mt-1 text-ink-500">{p.regulationRef} · {p.durationMinutes} menit · min {p.minTwk}/{p.minTiu}/{p.minTkp} (total {p.minTotal})</p>
              <div className="mt-2 flex gap-3">
                {!p.isActive && (
                  <button type="button" onClick={() => void activateProfile(p.id)} className="rounded-lg bg-brand px-3 py-1.5 font-semibold text-white">
                    Aktifkan
                  </button>
                )}
                <button type="button" onClick={async () => {
                  if (!window.confirm(`Hapus profil "${p.name}"?`)) return;
                  try { await apiDelete(`/api/v1/admin/scoring-profiles/${p.id}`); await loadTab('Penilaian'); }
                  catch (e) { setMessage(e instanceof Error ? e.message : 'Gagal menghapus profil.'); }
                }} className="text-ink-500">Hapus</button>
              </div>
            </div>
          ))}
        </div>
      )}

      {tab === 'Pengumuman' && (
        <div className="space-y-4">
          <form onSubmit={publishAnnouncement} className="space-y-2 rounded-2xl border border-line bg-card p-4">
            <input name="title" required minLength={3} placeholder="Judul pengumuman" className="w-full rounded-xl border border-line bg-subtle px-3 py-2 text-xs" />
            <textarea name="body" required minLength={3} rows={3} placeholder="Isi pengumuman" className="w-full rounded-xl border border-line bg-subtle px-3 py-2 text-xs" />
            <button type="submit" className="rounded-xl bg-brand px-4 py-2 text-xs font-semibold text-white">Terbitkan</button>
          </form>
          {announcements.map((a) => (
            <div key={a.id} className="rounded-2xl border border-line bg-card p-4 text-xs">
              <div className="flex justify-between gap-2">
                <p className="font-bold">{a.title}</p>
                <div className="flex gap-3">
                  <button type="button" onClick={async () => {
                    const title = window.prompt('Edit judul:', a.title);
                    if (!title) return;
                    await apiPatch(`/api/v1/admin/announcements/${a.id}`, { title });
                    await loadTab('Pengumuman');
                  }} className="font-semibold text-brand">Edit</button>
                  <button type="button" onClick={async () => {
                    if (!window.confirm('Hapus pengumuman ini?')) return;
                    await apiDelete(`/api/v1/admin/announcements/${a.id}`);
                    await loadTab('Pengumuman');
                  }} className="text-ink-500">Hapus</button>
                </div>
              </div>
              <p className="mt-1 text-ink-700">{a.body}</p>
            </div>
          ))}
        </div>
      )}

      {tab === 'Pengguna' && (
        <div className="space-y-2">
          {users.map((u) => (
            <div key={u.id} className="flex items-center justify-between rounded-2xl border border-line bg-card p-4 text-xs">
              <div>
                <p className="font-bold">@{u.username} <span className="font-normal text-ink-500">· {u.role}</span></p>
                <p className="text-ink-500">{u.email} {u.isSuspended ? '· DITANGGUHKAN' : ''}</p>
              </div>
              {role === 'SUPER_ADMIN' || role === 'ADMIN' ? (
                <div className="flex gap-2">
                  <button type="button" onClick={() => void toggleSuspend(u)} className="rounded-lg border border-line px-3 py-1.5 font-semibold text-brand">
                    {u.isSuspended ? 'Aktifkan' : 'Tangguhkan'}
                  </button>
                  <button type="button" onClick={() => void deleteUser(u)} className="rounded-lg border border-line px-3 py-1.5 text-ink-500">
                    Hapus
                  </button>
                </div>
              ) : null}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
