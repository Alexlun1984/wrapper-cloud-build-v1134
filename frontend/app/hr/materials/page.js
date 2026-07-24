import { LearningMaterialCatalogClient } from "@/components/LearningMaterialCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function LearningMaterialCatalogPage() {
  const response = await developmentRepository.getLearningMaterials();
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">База обучения</span>
          <h1>Учебные материалы</h1>
          <p>Создание, редактирование и архивирование материалов. Каждое изменение требует основания, защищено версией и фиксируется в журнале аудита.</p>
        </div>
      </header>
      <LearningMaterialCatalogClient initialMaterials={response.data.items} />
    </main>
  );
}
