import { ProfileClient } from "@/components/ProfileClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function ProfilePage() {
  let employee = null;
  try {
    const response = await developmentRepository.getMyDevelopment();
    employee = response.data.employee;
  } catch {
    employee = null;
  }
  return <ProfileClient employee={employee} />;
}
