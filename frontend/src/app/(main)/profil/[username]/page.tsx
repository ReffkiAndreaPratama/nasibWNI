import { ProfilPublikScreen } from '@/components/ProfilPublikScreen';

export default async function ProfilPublikPage({ params }: { params: Promise<{ username: string }> }) {
  const { username } = await params;
  return <ProfilPublikScreen username={username} />;
}
