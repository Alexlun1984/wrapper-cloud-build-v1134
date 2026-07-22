import { HrListClient } from "@/components/HrListClient";
import { employees } from "@/lib/fixtures";

export default function HrListPage() {
  const riskCount = employees.filter((employee) => employee.risk !== "safe").length;
  const readyCount = employees.filter((employee) => employee.readiness).length;
  const overdueCount = employees.filter((employee) => employee.stageStatus === "Просрочен").length;

  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Контур HR</span><h1>Сотрудники</h1><p>Обезличенный набор для проверки нормальных и рискованных состояний.</p></div>
      </header>
      <section className="metric-strip">
        <div className="metric-card panel"><span>Всего в выборке</span><strong>{employees.length}</strong><small>синтетических карточек</small></div>
        <div className="metric-card metric-risk panel"><span>Требуют действия</span><strong>{riskCount}</strong><small>открытых сигналов</small></div>
        <div className="metric-card panel"><span>Просрочили этап</span><strong>{overdueCount}</strong><small>по контрольной дате</small></div>
        <div className="metric-card metric-ready panel"><span>Готовы к решению</span><strong>{readyCount}</strong><small>не равно повышению</small></div>
      </section>
      <HrListClient employees={employees} />
    </main>
  );
}
