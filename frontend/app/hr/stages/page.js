import { StageCatalogClient } from "@/components/StageCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function StageCatalogPage() {
  const response = await developmentRepository.getStages();
  return (
    <main className="page stages-compact-page">
      <header className="page-header">
        <div><span className="eyebrow">Развитие команды</span><h1>Этапы развития</h1><p>Последовательность программы, сроки и статусы — в одном компактном списке.</p></div>
      </header>
      <StageCatalogClient initialStages={response.data.items} />
    </main>
  );
}
