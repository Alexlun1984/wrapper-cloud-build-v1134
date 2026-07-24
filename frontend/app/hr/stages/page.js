import { StageCatalogClient } from "@/components/StageCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function StageCatalogPage() {
  const response = await developmentRepository.getStages();
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Настройка развития</span><h1>Этапы развития</h1><p>Создавайте и обновляйте этапы. История изменений сохраняется в журнале действий.</p></div>
      </header>
      <StageCatalogClient initialStages={response.data.items} />
    </main>
  );
}
