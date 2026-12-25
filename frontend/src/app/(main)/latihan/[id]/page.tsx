import { LatihanScreen } from '@/components/LatihanScreen';

export default async function LatihanPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = await params;
  return <LatihanScreen sessionId={id} />;
}
