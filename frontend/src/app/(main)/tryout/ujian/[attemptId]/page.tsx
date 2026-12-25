import { TryoutExamScreen } from '@/components/TryoutExamScreen';

export default async function TryoutUjianPage({ params }: { params: Promise<{ attemptId: string }> }) {
  const { attemptId } = await params;
  return <TryoutExamScreen attemptId={attemptId} />;
}
