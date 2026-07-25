import { StageCatalogClient } from "@/components/StageCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function StageCatalogPage() {
  const response = await developmentRepository.getStages();
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Развитие команды</span><h1>Этапы развития</h1><p>Задайте порядок обучения и срок для каждого этапа.</p></div>
      </header>
      <StageCatalogClient initialStages={response.data.items} />
    </main>
  );
}
