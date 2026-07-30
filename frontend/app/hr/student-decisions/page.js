import { StudentDecisionsClient } from "@/components/StudentDecisionsClient";
import { EmployeesTabs } from "@/components/EmployeesTabs";

export const dynamic = "force-dynamic";

export default function StudentDecisionsPage() {
  return (
    <main className="page">
      <header className="page-header"><div><span className="eyebrow">Итог программы</span><h1>Решения по студентам</h1><p>Куратор рекомендует исход, HR подтверждает окончательный статус.</p></div></header>
      <EmployeesTabs />
      <StudentDecisionsClient />
    </main>
  );
}
