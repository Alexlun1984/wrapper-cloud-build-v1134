"use client";

import { LearningTestAdminClient } from "@/components/LearningTestAdminClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";
import { FeatureDisabledNotice, useFeatureFlags } from "@/components/FeatureFlags";

export function LearningTestsAdminGate({ initialTests, courses }) {
  const flags = useFeatureFlags();
  if (!flags.learningTests) {
    return <FeatureDisabledNotice title="Учебные тесты отключены">Включите флаг learningTests в настройках сайта.</FeatureDisabledNotice>;
  }
  return (
    <main className="page">
      <LearningHubTabs />
      <header className="page-header">
        <div>
          <span className="eyebrow">Проверка знаний</span>
          <h1>Учебные тесты</h1>
          <p>Настройте вопросы, варианты ответа, проходной балл и число попыток.</p>
        </div>
      </header>
      <LearningTestAdminClient initialTests={initialTests} courses={courses} />
    </main>
  );
}
