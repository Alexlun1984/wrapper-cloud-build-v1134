import { StageCatalogClient } from "@/components/StageCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function StageCatalogPage() {
  const response = await developmentRepository.getStages();
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Контур HR</span><h1>Этапы развития</h1><p>Версионируемый справочник этапов. Все изменения и архивирование фиксируются в журнале действий.</p></div>
      </header>
      <StageCatalogClient initialStages={response.data.items} />
    </main>
  );
}
