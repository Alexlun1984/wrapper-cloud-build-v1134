import { RegistrationQueueClient } from "@/components/RegistrationQueueClient";

export const dynamic = "force-dynamic";

export default function ApprovalsPage() {
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Доступ к платформе</span>
          <h1>Одобрение заявок</h1>
          <p>
            Это окно видно только email из фиксированного списка апруверов.
            Одобрите заявку с назначением куратора — после этого человеку откроется тестовый доступ к сайту.
          </p>
        </div>
      </header>
      <RegistrationQueueClient />
    </main>
  );
}
