import type { Metadata, Viewport } from 'next';
import { ServiceWorkerRegister } from '@/components/ServiceWorkerRegister';
import './globals.css';

export const metadata: Metadata = {
  title: {
    default: 'nasibWNI — Belajar bersama, berjuang bersama',
    template: '%s · nasibWNI',
  },
  description:
    'Bank soal latihan SKD TWK/TIU/TKP, simulasi tryout, dan komunitas peserta seleksi ASN.',
  applicationName: 'nasibWNI',
  manifest: '/manifest.webmanifest',
  icons: {
    icon: '/logo.svg',
    apple: '/icon-192.png',
  },
};

export const viewport: Viewport = {
  themeColor: '#faf8f5',
  width: 'device-width',
  initialScale: 1,
  viewportFit: 'cover',
};

// Font self-host woff2 subset ditambahkan saat aset font tersedia (DESIGN.md §7.1)
export default function RootLayout({ children }: Readonly<{ children: React.ReactNode }>) {
  return (
    <html lang="id">
      <body className="antialiased">
        <ServiceWorkerRegister />
        {children}
      </body>
    </html>
  );
}
