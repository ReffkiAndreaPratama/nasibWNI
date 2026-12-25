'use client';

import { useAuth } from '@/components/AuthProvider';
import { AdminScreen } from '@/components/AdminScreen';

export default function AdminPage() {
  const { user } = useAuth();
  if (!user || !['MODERATOR', 'ADMIN', 'SUPER_ADMIN'].includes(user.role)) return null;
  return <AdminScreen role={user.role} />;
}
