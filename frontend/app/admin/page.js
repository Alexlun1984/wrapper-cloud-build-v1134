import { AdminDashboardClient } from "@/components/AdminDashboardClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminDashboardPage() {
  const [users, materials, news, audit] = await Promise.all([
    developmentRepository.getUsers(),
    developmentRepository.getLearningMaterials({ includeArchived: false }),
    developmentRepository.getNews(),
    developmentRepository.getAuditEvents({ limit: 5, asAdmin: true }),
  ]);
  const draftMaterials = materials.data.items.filter((item) => item.reviewStatus === "draft").length;
  return (
    <AdminDashboardClient
      stats={{ users: users.data.total, draftMaterials, news: news.data.total }}
      recentAudit={audit.data.items}
    />
  );
}
