import { RegistrationQueueClient } from "@/components/RegistrationQueueClient";
import { EmployeesTabs } from "@/components/EmployeesTabs";

export const dynamic = "force-dynamic";

export default function RegistrationQueuePage() {
  return (
    <main className="page">
      <header className="page-header"><div><span className="eyebrow">Преднаймовый контур</span><h1>Регистрации студентов</h1><p>Одобрите заявку с обязательным назначением куратора или зафиксируйте причину отказа.</p></div></header>
      <EmployeesTabs />
      <RegistrationQueueClient />
    </main>
  );
}
