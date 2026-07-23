import Link from "next/link";
import { HrListClient } from "@/components/HrListClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function HrListPage() {
  const response = await developmentRepository.getEmployees();
  const { items, summary } = response.data;

  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Контур HR</span><h1>Сотрудники</h1><p>Обезличенный набор для проверки нормальных и рискованных состояний.</p></div>
        <Link className="button button-primary" href="/hr/new">Добавить сотрудника</Link>
      </header>
      <section className="metric-strip">
        <div className="metric-card panel"><span>Всего в выборке</span><strong>{summary.total}</strong><small>синтетических карточек</small></div>
        <div className="metric-card metric-risk panel"><span>Требуют действия</span><strong>{summary.risk}</strong><small>открытых сигналов</small></div>
        <div className="metric-card panel"><span>Просрочили этап</span><strong>{summary.overdue}</strong><small>по контрольной дате</small></div>
        <div className="metric-card metric-ready panel"><span>Прошли аттестацию</span><strong>{summary.readyAfterAttestation}</strong><small>готовы к коэффициенту</small></div>
      </section>
      <HrListClient initialEmployees={items} />
    </main>
  );
}
