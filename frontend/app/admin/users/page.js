import { UserAdminClient } from "@/components/UserAdminClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminUsersPage() {
  const response = await developmentRepository.getUsers();
  return <UserAdminClient initialUsers={response.data.items} />;
}
