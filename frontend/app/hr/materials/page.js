import { LearningMaterialCatalogClient } from "@/components/LearningMaterialCatalogClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function LearningMaterialCatalogPage() {
  const response = await developmentRepository.getLearningMaterials();
  return (
    <main className="page">
      <LearningHubTabs />
      <header className="page-header">
        <div>
          <span className="eyebrow">База обучения</span>
          <h1>Учебные материалы</h1>
          <p>Добавляйте материалы, обновляйте содержание и убирайте устаревшее в архив.</p>
        </div>
      </header>
      <LearningMaterialCatalogClient initialMaterials={response.data.items} />
    </main>
  );
}
