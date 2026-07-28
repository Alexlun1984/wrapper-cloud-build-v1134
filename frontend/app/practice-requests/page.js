import { PracticeRequestBoardClient } from "@/components/PracticeRequestBoardClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";

export default function PracticeRequestsPage() {
  return (
    <main className="page">
      <LearningHubTabs />
      <header className="page-header">
        <div>
          <span className="eyebrow">Практика команды</span>
          <h1>Доска запросов практики</h1>
          <p>Мастер просит HR назначить практику, когда для сотрудника нет подходящего объекта.</p>
        </div>
      </header>
      <PracticeRequestBoardClient />
    </main>
  );
}
