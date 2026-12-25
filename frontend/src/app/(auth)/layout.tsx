import Link from 'next/link';
import type { ReactNode } from 'react';

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <main className="grid min-h-dvh bg-paper lg:grid-cols-[0.9fr_1.1fr]">
      {/* Kolom identitas editorial (hanya desktop) */}
      <aside className="relative hidden flex-col justify-between border-r border-line bg-ink p-12 text-paper lg:flex">
        <Link href="/" className="flex items-center gap-3">
          <img src="/logo.svg" alt="" width={34} height={34} className="rounded-md" />
          <span className="text-xl font-extrabold tracking-tight">
            nasib<span className="text-brand">WNI</span>
          </span>
        </Link>
        <div>
          <span className="inline-flex items-center gap-2.5 font-mono text-[11px] uppercase tracking-[0.16em] text-brand">
            <span className="h-0.5 w-6 bg-brand" /> Satu perjuangan
          </span>
          <p className="display mt-6 max-w-md text-4xl leading-tight">
            Tidak sendiri menghadapi seleksi.
          </p>
          <p className="mt-5 max-w-sm text-sm leading-relaxed text-paper/70">
            Latihan yang terukur, tryout yang jujur, dan komunitas yang menemani setiap hari
            menjelang SKD.
          </p>
        </div>
        <p className="font-mono text-[11px] tracking-wide text-paper/45">
          TWK · TIU · TKP / BELAJAR BERSAMA
        </p>
      </aside>

      {/* Kolom form */}
      <section className="flex flex-col justify-center px-5 py-10 sm:px-12">
        <div className="mx-auto w-full max-w-[420px]">
          <Link href="/" className="mb-10 flex items-center gap-2.5 lg:hidden">
            <img src="/logo.svg" alt="" width={28} height={28} />
            <span className="text-lg font-extrabold tracking-tight">
              nasib<span className="text-brand">WNI</span>
            </span>
          </Link>
          <div className="border-t-2 border-brand pt-7">{children}</div>
        </div>
      </section>
    </main>
  );
}
