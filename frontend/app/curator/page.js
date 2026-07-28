import { CuratorQueueClient } from "@/components/CuratorQueueClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

const CURATOR_ID = "CURATOR-01";

export default async function CuratorPage() {
  const studentsResponse = await developmentRepository.getStudents({ curatorId: CURATOR_ID });
  const students = studentsResponse.data.items;
  const taskResponses = await Promise.all(
    students.map((student) => developmentRepository.getStudentTasks(student.id, "curator")),
  );
  const initialStudents = students.map((student, index) => ({
    ...student,
    tasks: taskResponses[index].data.items,
  }));

  return (
    <main className="page curator-page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Предварительная программа</span>
          <h1>Мои студенты</h1>
          <p>Поток практикума: назначайте задания и проверяйте доказательства выполнения.</p>
        </div>
        <span className="learning-source-badge">{initialStudents.length} студентов</span>
      </header>
      <CuratorQueueClient initialStudents={initialStudents} />
    </main>
  );
}
