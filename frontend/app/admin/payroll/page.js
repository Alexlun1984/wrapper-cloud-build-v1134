import { PayrollAdminClient } from "@/components/PayrollAdminClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function PayrollPage() {
  const response = await developmentRepository.getEmployees({ includeArchived: false });
  return <PayrollAdminClient employees={response.data.items} />;
}