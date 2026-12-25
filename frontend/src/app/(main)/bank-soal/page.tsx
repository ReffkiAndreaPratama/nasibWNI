import { BankSoalScreen } from '@/components/BankSoalScreen';

export default async function BankSoalPage({
  searchParams,
}: {
  searchParams: Promise<{ kategori?: string }>;
}) {
  const { kategori } = await searchParams;
  return <BankSoalScreen initialCategory={kategori} />;
}
