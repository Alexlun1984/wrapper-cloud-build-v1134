import { StudentProgramClient } from "@/components/StudentProgramClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

const STUDENT_ID = "STUDENT-01";

export default async function MyProgramPage() {
  const [studentResponse, tasksResponse] = await Promise.all([
    developmentRepository.getStudent(STUDENT_ID, "student"),
    developmentRepository.getStudentTasks(STUDENT_ID, "student"),
  ]);
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Предварительная программа</span>
          <h1>Моя программа</h1>
          <p>Теория, практикум и задания от куратора — путь до решения о трудоустройстве.</p>
        </div>
      </header>
      <StudentProgramClient initialStudent={studentResponse.data} initialTasks={tasksResponse.data.items} />
    </main>
  );
}
