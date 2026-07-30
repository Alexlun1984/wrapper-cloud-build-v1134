import { MyTeamClient } from "@/components/MyTeamClient";
import { PracticeRequestBoardClient } from "@/components/PracticeRequestBoardClient";

export const dynamic = "force-dynamic";

export default function TeamPage() {
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Команда наставника</span>
          <h1>Моя команда</h1>
          <p>Смотрите сотрудников своей команды и быстро переходите к их практике.</p>
        </div>
      </header>
      <MyTeamClient />

      <header className="page-header">
        <div>
          <span className="eyebrow">Практика команды</span>
          <h2>Запросы на практику</h2>
          <p>Запрашивайте у HR объект практики, когда для сотрудника нет подходящей задачи.</p>
        </div>
      </header>
      <PracticeRequestBoardClient />
    </main>
  );
}
