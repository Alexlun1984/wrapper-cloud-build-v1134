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
          <span className="eyebrow">Организационная структура</span>
          <h1>Команды</h1>
          <p>Справочник команд: мастер, состав и назначение сотрудников прямо в карточке команды.</p>
        </div>
      </header>
      <TeamCatalogClient initialTeams={teams.data.items} initialEmployees={employees.data.items} />
    </main>
  );
}
