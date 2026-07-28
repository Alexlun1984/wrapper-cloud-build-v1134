import { NewsPageClient } from "@/components/NewsPageClient";
import { developmentRepository } from "@/lib/api/repository";
export const dynamic = "force-dynamic";
export default async function NewsPage() {
  const response = await developmentRepository.getNews();
  return <NewsPageClient initialNews={response.data.items} />;
}
