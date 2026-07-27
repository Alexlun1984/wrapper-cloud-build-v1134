import { AuditListClient } from "@/components/AuditListClient";
import { Icon } from "@/components/Icons";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AuditPage() {
  const response = await developmentRepository.getAuditEvents({ limit: 200 });
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">История изменений</span>
          <h1>Журнал действий</h1>
          <p>HR видит операционный журнал в рамках своих компетенций. Администратор — полный аудит платформы с фильтрами и экспортом.</p>
        </div>
      </header>
      <section className="info-banner audit-info">
        <Icon name="shield" />
        <div>
          <strong>Журнал помогает проверять историю изменений</strong>
          <span>События идут от новых к старым. Администратору доступны расширенные фильтры и серверный экспорт JSON.</span>
        </div>
      </section>
      <AuditListClient initialEvents={response.data.items} />
    </main>
  );
}
