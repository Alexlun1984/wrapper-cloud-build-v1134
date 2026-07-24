import { PracticeJournalClient } from "@/components/PracticeJournalClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function ReviewsPage() {
  const response = await developmentRepository.getPracticalTasks({ reviewerId: "MASTER-02" });
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Рабочее пространство мастера</span><h1>Проверка практики</h1><p>Только задания, где текущий мастер назначен проверяющим.</p></div>
      </header>
      <PracticeJournalClient initialTasks={response.data.items} summary={response.data.summary} mode="master" title="В очереди" />
    </main>
  );
}
