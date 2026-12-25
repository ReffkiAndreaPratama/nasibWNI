'use client';

import { createContext, useContext, useEffect, useState, type ReactNode } from 'react';
import { useRouter } from 'next/navigation';
import { apiGet } from '@/lib/api';

export type AuthUser = {
  id: string;
  email: string;
  username: string;
  display_name: string;
  avatar_key: string | null;
  role: string;
  is_verified: boolean;
};

type AuthState = { user: AuthUser | null; loading: boolean; refresh: () => Promise<void> };
const AuthContext = createContext<AuthState>({ user: null, loading: true, refresh: async () => {} });

export function useAuth() {
  return useContext(AuthContext);
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const router = useRouter();
  const [user, setUser] = useState<AuthUser | null>(null);
  const [loading, setLoading] = useState(true);

  async function refresh() {
    try {
      const { data } = await apiGet<AuthUser>('/api/v1/auth/me');
      setUser(data);
    } catch {
      setUser(null);
      router.replace('/login');
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => { void refresh(); }, [router]);

  return <AuthContext.Provider value={{ user, loading, refresh }}>{children}</AuthContext.Provider>;
}
