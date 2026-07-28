import { LearningCourseAdminClient } from "@/components/LearningCourseAdminClient";
import { LearningHubTabs } from "@/components/LearningHubTabs";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function LearningAdminPage() {
  const [courses, lessons, materials] = await Promise.all([
    developmentRepository.getLearningCourses(),
    developmentRepository.getLearningLessons(),
    developmentRepository.getLearningMaterials(),
  ]);
  return (
    <main className="page">
      <LearningHubTabs />
      <header className="page-header"><div><span className="eyebrow">Учебная программа</span><h1>Курсы и уроки</h1><p>Расположите курсы и уроки в нужном порядке и выберите материалы для обучения.</p></div></header>
      <LearningCourseAdminClient initialCourses={courses.data.items} initialLessons={lessons.data.items} materials={materials.data.items}/>
    </main>
  );
}
