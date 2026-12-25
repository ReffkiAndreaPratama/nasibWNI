'use client';

import type { ReactNode } from 'react';
import { AuthProvider, useAuth } from '@/components/AuthProvider';
import { AppShell } from '@/components/AppShell';

function ShellGate({ children }: { children: ReactNode }) {
  const { user, loading } = useAuth();
  if (loading) {
    return <p className="p-10 text-center text-sm text-ink-500">Memuat nasibWNI...</p>;
  }
  if (!user) return null;
  return <AppShell role={user.role}>{children}</AppShell>;
}

export default function MainLayout({ children }: { children: ReactNode }) {
  return (
    <AuthProvider>
      <ShellGate>{children}</ShellGate>
    </AuthProvider>
  );
}
