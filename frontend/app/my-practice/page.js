import { PracticeJournalClient } from "@/components/PracticeJournalClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function MyPracticePage() {
  const response = await developmentRepository.getPracticalTasks({ employeeId: "EMP-TEST-002" });
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Профессиональное развитие</span><h1>Моя практика</h1><p>Весь путь практики — от назначения до итогов проверки.</p></div>
      </header>
      <PracticeJournalClient initialTasks={response.data.items} summary={response.data.summary} mode="employee" title="Показано" />
    </main>
  );
}
