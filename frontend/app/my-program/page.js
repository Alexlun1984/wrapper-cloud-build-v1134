import { StudentProgramClient } from "@/components/StudentProgramClient";

export const dynamic = "force-dynamic";

export default function MyProgramPage() {
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Предварительная программа</span>
          <h1>Моя программа</h1>
          <p>Теория, практикум и задания от куратора — путь до решения о трудоустройстве.</p>
        </div>
      </header>
      <StudentProgramClient />
    </main>
  );
}
