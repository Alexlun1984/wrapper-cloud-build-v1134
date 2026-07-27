import { NewsAdminClient } from "@/components/NewsAdminClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminNewsPage() {
  const response = await developmentRepository.getNews({ includeArchived: true });
  return <NewsAdminClient initialNews={response.data.items} />;
}
