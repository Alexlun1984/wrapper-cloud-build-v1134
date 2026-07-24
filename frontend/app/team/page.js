import Link from "next/link";
import { Icon } from "@/components/Icons";
import { Progress } from "@/components/Progress";
import { StatusPill } from "@/components/StatusPill";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

export default async function TeamPage() {
  const tasksResponse = await developmentRepository.getPracticalTasks({ reviewerId: "MASTER-02" });
  const employeeIds = [...new Set(tasksResponse.data.items.map((task) => task.employee.id))];
  const employeeResponses = await Promise.all(employeeIds.map((id) => developmentRepository.getEmployee(id)));
  const employees = employeeResponses.map((response) => response.data);

  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Рабочее пространство мастера</span><h1>Моя команда</h1><p>Сотрудники, по практике которых мастер назначен проверяющим.</p></div>
      </header>
      <section className="team-grid">
        {employees.map((employee) => {
          const task = tasksResponse.data.items.find((item) => item.employee.id === employee.id);
          return (
            <article className="panel team-card" key={employee.id}>
              <div className="team-card-header">
                <span className="profile-avatar">{employee.displayName.slice(-2)}</span>
                <span><h2>{employee.displayName}</h2><small>{employee.id} · {employee.branchId}</small></span>
                <StatusPill tone={employee.risk.isInRiskZone ? employee.risk.severity : "safe"}>{employee.risk.statusLabel}</StatusPill>
              </div>
              <div><span className="eyebrow">Текущий этап</span><strong>{employee.stage.title}</strong></div>
              <Progress value={employee.stage.progressPercent} label="Прогресс" />
              <p>{employee.nextStep.description}</p>
              <Link className="button button-secondary" href={`/practice/${task.id}`}>Открыть практику <Icon name="arrow" size={16} /></Link>
            </article>
          );
        })}
      </section>
    </main>
  );
}
