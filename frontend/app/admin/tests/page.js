import { LearningTestAdminClient } from "@/components/LearningTestAdminClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function LearningTestsAdminPage() {
  const [testsResponse, coursesResponse] = await Promise.all([
    developmentRepository.getLearningTests(),
    developmentRepository.getLearningCourses(),
  ]);
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Контур администратора</span>
          <h1>Учебные тесты</h1>
          <p>Вопросы, варианты ответа, проходной балл и лимит попыток. Каждое изменение версионируется и попадает в аудит.</p>
        </div>
      </header>
      <LearningTestAdminClient initialTests={testsResponse.data.items} courses={coursesResponse.data.items} />
    </main>
  );
}
