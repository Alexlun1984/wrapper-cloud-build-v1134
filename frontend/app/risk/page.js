import { HrListClient } from "@/components/HrListClient";
import { Icon } from "@/components/Icons";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function RiskPage() {
  const response = await developmentRepository.getEmployees({ scope: "risk" });
  const { items, summary } = response.data;
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Зоны внимания</span><h1>Зона риска</h1><p>Сотрудники с зафиксированными сигналами, которым требуется внимание HR.</p></div>
      </header>
      <section className="metric-strip risk-metrics">
        <div className="metric-card metric-risk panel"><span>В зоне риска</span><strong>{summary.risk}</strong><small>открытых сигналов</small></div>
        <div className="metric-card panel"><span>Просрочили этап</span><strong>{summary.overdue}</strong><small>по плановой дате</small></div>
        <div className="metric-card panel"><span>Показано сейчас</span><strong>{items.length}</strong><small>карточек сотрудников</small></div>
      </section>
      <section className="info-banner risk-info"><Icon name="alert" /><div><strong>Сигнал не является санкцией</strong><span>Интерфейс показывает зафиксированную причину. Решение и дальнейшее действие принимает ответственный сотрудник.</span></div></section>
      <HrListClient initialEmployees={items} initialFilter="risk" lockScope />
    </main>
  );
}
