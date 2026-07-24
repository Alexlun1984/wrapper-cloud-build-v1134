import { AuditListClient } from "@/components/AuditListClient";
import { Icon } from "@/components/Icons";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AuditPage() {
  const response = await developmentRepository.getAuditEvents({ limit: 200 });
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Контур HR</span><h1>Журнал действий</h1><p>Неизменяемая история операций с автором, временем и объектом изменения.</p></div>
      </header>
      <section className="info-banner audit-info">
        <Icon name="shield" />
        <div><strong>Журнал предназначен для проверки фактов</strong><span>События отображаются как записаны системой. Экспорт не изменяет данные и содержит только текущую синтетическую выборку.</span></div>
      </section>
      <AuditListClient initialEvents={response.data.items} />
    </main>
  );
}
