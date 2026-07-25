import { TeamCatalogClient } from "@/components/TeamCatalogClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function TeamCatalogPage() {
  const [teams, employees] = await Promise.all([
    developmentRepository.getTeams(),
    developmentRepository.getEmployees({ scope: "all" }),
  ]);
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Состав команды</span>
          <h1>Команды</h1>
          <p>Назначайте мастеров и распределяйте сотрудников по командам.</p>
        </div>
      </header>
      <TeamCatalogClient initialTeams={teams.data.items} initialEmployees={employees.data.items} />
    </main>
  );
}
