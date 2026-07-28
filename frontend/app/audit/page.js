import { AuditListClient } from "@/components/AuditListClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function AuditPage() {
  const response = await developmentRepository.getAuditEvents({ limit: 200 });
  return (
    <main className="page audit-page">
      <header className="page-header audit-page-header">
        <div>
          <span className="eyebrow">История изменений</span>
          <h1>Аудит</h1>
          <p>Действия пользователей и системные изменения — от новых к старым.</p>
        </div>
      </header>
      <AuditListClient initialEvents={response.data.items} />
    </main>
  );
}