import { LearningMaterialCatalogClient } from "@/components/LearningMaterialCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AdminCatalogPage() {
  const materials = await developmentRepository.getLearningMaterials({ includeArchived: false });
  return (
    <main className="page">
      <LearningMaterialCatalogClient
        initialMaterials={materials.data.items}
        eyebrow="Администрирование"
        title="Материалы"
        description="Управляйте учебным каталогом: находите, проверяйте и публикуйте материалы."
        showPublish
        detailBasePath="/admin/catalog"
      />
    </main>
  );
}
