import Link from "next/link";
import { EmployeeOnboardingClient } from "@/components/EmployeeOnboardingClient";
import { Icon } from "@/components/Icons";

export default function NewEmployeePage() {
  return (
    <main className="page narrow-page">
      <div className="breadcrumb">
        <Link href="/hr">Сотрудники</Link>
        <Icon name="chevron" size={14} />
        <span>Новая карточка</span>
      </div>
      <header className="page-header">
        <div>
          <span className="eyebrow">Контур HR</span>
          <h1>Добавить сотрудника</h1>
          <p>Карточка, программа и первый этап сохраняются последовательно; каждая операция попадёт в аудит.</p>
        </div>
      </header>
      <EmployeeOnboardingClient />
    </main>
  );
}
