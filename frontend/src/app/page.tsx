import Link from 'next/link';
import { ArrowUpRight } from 'lucide-react';

export default function LandingPage() {
  return (
    <main className="min-h-dvh bg-paper">
      <div className="mx-auto max-w-[1120px] px-6 sm:px-10">
        <header className="flex items-center justify-between border-b border-line py-6">
          <Link href="/" className="flex items-center gap-2.5">
            <img src="/logo.svg" alt="" width={30} height={30} />
            <span className="text-lg font-extrabold tracking-tight">
              nasib<span className="text-brand">WNI</span>
            </span>
          </Link>
          <nav className="flex items-center gap-6 text-sm">
            <Link href="/login" className="font-medium text-ink-700 hover:text-ink">Masuk</Link>
            <Link href="/register" className="inline-flex items-center gap-1.5 rounded-[6px] bg-brand px-4 py-2.5 font-semibold text-white transition-colors hover:bg-brand-hover">
              Daftar <ArrowUpRight size={15} aria-hidden="true" />
            </Link>
          </nav>
        </header>

        <section className="grid gap-12 py-16 sm:py-24 lg:grid-cols-[1.35fr_0.65fr] lg:items-end">
          <div>
            <p className="kicker">Persiapan SKD · TWK / TIU / TKP</p>
            <h1 className="display mt-6 max-w-3xl text-[clamp(2.5rem,6vw,4.5rem)]">
              Belajar bersama,<br />
              berjuang bersama,<br />
              <span className="text-brand">menghadapi nasib seleksi bersama.</span>
            </h1>
            <p className="mt-8 max-w-xl text-base leading-relaxed text-ink-700">
              Bank soal, simulasi tryout, dan komunitas dalam satu tempat. Bukan janji pasti lulus —
              melainkan ruang untuk tetap bertahan, berdiskusi, dan saling menyemangati sampai hari ujian.
            </p>
            <div className="mt-9 flex flex-wrap items-center gap-3">
              <Link href="/register" className="inline-flex items-center gap-2 rounded-[6px] bg-brand px-5 py-3 text-sm font-semibold text-white hover:bg-brand-hover">
                Mulai Berjuang <ArrowUpRight size={16} aria-hidden="true" />
              </Link>
              <Link href="/bank-soal" className="inline-flex items-center rounded-[6px] border border-ink/20 px-5 py-3 text-sm font-semibold text-ink hover:border-ink">
                Jelajahi Bank Soal
              </Link>
            </div>
          </div>
          <aside className="border-l-2 border-brand pl-6">
            <p className="font-mono text-[11px] uppercase tracking-widest text-ink-500">Prinsip kami</p>
            <p className="mt-3 text-lg font-semibold leading-snug">
              Ilmu diukur dari latihan, semangat dijaga oleh komunitas.
            </p>
            <p className="mt-4 font-mono text-xs text-ink-500">Gratis untuk memulai · Tanpa iklan kelas</p>
          </aside>
        </section>

        <section className="grid border-t border-line md:grid-cols-2" aria-label="Dua pilar nasibWNI">
          <article className="border-b border-line py-12 md:border-b-0 md:border-r md:pr-12">
            <p className="font-mono text-xs font-semibold text-brand">01 / AKADEMIK</p>
            <h2 className="display mt-4 text-3xl">Bank Soal &amp; Tryout</h2>
            <p className="mt-4 max-w-md text-sm leading-relaxed text-ink-700">
              Latihan TWK, TIU, dan TKP dengan filter materi, pembahasan, penanda soal, dan
              simulasi ujian berbatas waktu yang penilaiannya mengikuti regulasi terbaru.
            </p>
            <Link href="/bank-soal" className="mt-6 inline-flex items-center gap-1 text-sm font-semibold text-brand hover:underline">
              Lihat bank soal <ArrowUpRight size={15} aria-hidden="true" />
            </Link>
          </article>
          <article className="py-12 md:pl-12">
            <p className="font-mono text-xs font-semibold text-brand">02 / KOMUNITAS</p>
            <h2 className="display mt-4 text-3xl">Ruang Seperjuangan</h2>
            <p className="mt-4 max-w-md text-sm leading-relaxed text-ink-700">
              Feed cerita, tips, dan tanya-jawab bersama sesama peserta SKD. Saling mengingatkan
              saat semangat turun, berbagi strategi menjelang ujian.
            </p>
            <Link href="/beranda" className="mt-6 inline-flex items-center gap-1 text-sm font-semibold text-brand hover:underline">
              Masuk ke komunitas <ArrowUpRight size={15} aria-hidden="true" />
            </Link>
          </article>
        </section>

        <footer className="flex flex-wrap items-center justify-between gap-4 border-t border-line py-8 font-mono text-[11px] text-ink-500">
          <span>nasibWNI · Belajar bersama, berjuang bersama</span>
          <span>Web &amp; Android · Satu perjuangan</span>
        </footer>
      </div>
    </main>
  );
}
