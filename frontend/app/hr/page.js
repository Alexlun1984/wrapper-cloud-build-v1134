import Link from "next/link";
import { HrListClient } from "@/components/HrListClient";
import { HrTeamsPanel } from "@/components/HrTeamsPanel";
import { EmployeesTabs } from "@/components/EmployeesTabs";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function HrListPage() {
  const [response, teamsResponse, allEmployeesResponse] = await Promise.all([
    developmentRepository.getEmployees(),
    developmentRepository.getTeams(),
    developmentRepository.getEmployees({ scope: "all" }),
  ]);
  const { items, summary } = response.data;

  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Команда и развитие</span><h1>Сотрудники</h1><p>Смотрите прогресс команды и быстро находите тех, кому нужна помощь или аттестация.</p></div>
        <div className="page-header-actions">
          <HrTeamsPanel initialTeams={teamsResponse.data.items} initialEmployees={allEmployeesResponse.data.items} />
          <Link className="button button-primary" href="/hr/new">Добавить сотрудника</Link>
        </div>
      </header>
      <EmployeesTabs />
      <section className="metric-strip">
        <div className="metric-card panel"><span>Сотрудники</span><strong>{summary.total}</strong><small>в команде</small></div>
        <div className="metric-card metric-risk panel"><span>Нужна помощь</span><strong>{summary.risk}</strong><small>требуют действия</small></div>
        <div className="metric-card panel"><span>Есть просрочка</span><strong>{summary.overdue}</strong><small>по этапу</small></div>
        <div className="metric-card metric-ready panel"><span>Аттестация пройдена</span><strong>{summary.readyAfterAttestation}</strong><small>коэффициент готов</small></div>
      </section>
      <HrListClient initialEmployees={items} />
    </main>
  );
}
