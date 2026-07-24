import Link from "next/link";
import { EmployeeOnboardingClient } from "@/components/EmployeeOnboardingClient";
import { Icon } from "@/components/Icons";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function NewEmployeePage() {
  const stages = (await developmentRepository.getStages()).data.items.filter((stage) => stage.status === "active");
  return (
    <main className="page narrow-page">
      <div className="breadcrumb">
        <Link href="/hr">Сотрудники</Link>
        <Icon name="chevron" size={14} />
        <span>Новая карточка</span>
      </div>
      <header className="page-header">
        <div>
          <span className="eyebrow">Команда и развитие</span>
          <h1>Добавить сотрудника</h1>
          <p>Карточка, программа и первый этап сохраняются последовательно; каждая операция попадёт в аудит.</p>
        </div>
      </header>
      <EmployeeOnboardingClient stages={stages} />
    </main>
  );
}
