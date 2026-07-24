import { MasterBoardClient } from "@/components/MasterBoardClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function ReviewsPage() {
  const response = await developmentRepository.getPracticalTasks({ reviewerId: "MASTER-02" });
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Рабочее пространство мастера</span><h1>Master board</h1><p>Колонки статусов практики для заданий, назначенных текущему мастеру.</p></div>
      </header>
      <MasterBoardClient initialTasks={response.data.items} summary={response.data.summary} title="Master board" />
    </main>
  );
}
