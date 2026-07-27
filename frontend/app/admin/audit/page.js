import { AuditAdminClient } from "@/components/AuditAdminClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminAuditPage() {
  const response = await developmentRepository.getAuditEvents({ limit: 200 });
  return <AuditAdminClient initialEvents={response.data.items} />;
}
