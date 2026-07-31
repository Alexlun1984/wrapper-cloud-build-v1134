import { ProfileClient } from "@/components/ProfileClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function ProfilePage() {
  let salaryByn = null;
  try {
    const response = await developmentRepository.getMyDevelopment();
    salaryByn = response.data.employee.salaryByn ?? null;
  } catch {
    salaryByn = null;
  }
  return <ProfileClient salaryByn={salaryByn} />;
}
