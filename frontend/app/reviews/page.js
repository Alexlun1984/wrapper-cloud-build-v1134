import { MasterBoardClient } from "@/components/MasterBoardClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function ReviewsPage() {
  const response = await developmentRepository.getPracticalTasks({ reviewerId: "MASTER-02" });
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Практика команды</span><h1>Задания на проверку</h1><p>Сначала откройте работы, которые ждут вашего решения.</p></div>
      </header>
      <MasterBoardClient initialTasks={response.data.items} summary={response.data.summary} title="Задания" />
    </main>
  );
}
