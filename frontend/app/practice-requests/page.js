"use client";

import { PracticeRequestBoardClient } from "@/components/PracticeRequestBoardClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";
import { FeatureDisabledNotice, useFeatureFlags } from "@/components/FeatureFlags";

export default function PracticeRequestsPage() {
  const flags = useFeatureFlags();
  if (!flags.practiceRequestsBoard) {
    return <FeatureDisabledNotice title="Доска запросов отключена">Включите флаг practiceRequestsBoard в настройках сайта.</FeatureDisabledNotice>;
  }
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
