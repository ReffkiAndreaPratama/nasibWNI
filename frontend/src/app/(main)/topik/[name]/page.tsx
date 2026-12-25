import { TopikScreen } from '@/components/TopikScreen';

export default async function TopikPage({ params }: { params: Promise<{ name: string }> }) {
  const { name } = await params;
  return <TopikScreen name={name} />;
}
