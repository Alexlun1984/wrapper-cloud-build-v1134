import { LearningTestAdminClient } from "@/components/LearningTestAdminClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function LearningTestsAdminPage() {
  const [testsResponse, coursesResponse] = await Promise.all([
    developmentRepository.getLearningTests(),
    developmentRepository.getLearningCourses(),
  ]);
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
      <LearningTestAdminClient initialTests={testsResponse.data.items} courses={coursesResponse.data.items} />
    </main>
  );
}
