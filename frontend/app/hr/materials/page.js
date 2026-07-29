import { LearningMaterialCatalogClient } from "@/components/LearningMaterialCatalogClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function LearningMaterialCatalogPage() {
  const response = await developmentRepository.getLearningMaterials();
  return (
    <main className="page">
      <LearningHubTabs />
      <LearningMaterialCatalogClient initialMaterials={response.data.items} />
    </main>
  );
}
