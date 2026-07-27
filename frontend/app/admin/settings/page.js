import { SettingsAdminClient } from "@/components/SettingsAdminClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminSettingsPage() {
  const response = await developmentRepository.getSettings();
  return <SettingsAdminClient initialSettings={response.data} />;
}
