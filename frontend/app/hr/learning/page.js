import { LearningCourseAdminClient } from "@/components/LearningCourseAdminClient";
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
      <header className="page-header"><div><span className="eyebrow">Учебная программа</span><h1>Курсы и уроки</h1><p>Настройка порядка курсов и уроков, обязательности и связи каждого урока с учебным материалом.</p></div></header>
      <LearningCourseAdminClient initialCourses={courses.data.items} initialLessons={lessons.data.items} materials={materials.data.items}/>
    </main>
  );
}
