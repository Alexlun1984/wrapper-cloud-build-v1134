import { TeamListClient } from "@/components/TeamListClient";
import { PracticeRequestBoardClient } from "@/components/PracticeRequestBoardClient";
import { developmentRepository } from "@/lib/api/repository";

export const dynamic = "force-dynamic";

const MASTER_ID = "MASTER-02";

export default async function TeamPage() {
  const [employeesResponse, tasksResponse] = await Promise.all([
    developmentRepository.getEmployees(),
    developmentRepository.getPracticalTasks({ reviewerId: MASTER_ID }),
  ]);
  const assignedEmployees = employeesResponse.data.items.filter((employee) => (
    !employee.archived && employee.assignedMaster?.id === MASTER_ID
  ));
  const byId = new Map(assignedEmployees.map((employee) => [employee.id, employee]));
  for (const task of tasksResponse.data.items) {
    if (!byId.has(task.employee.id)) {
      try {
        const card = (await developmentRepository.getEmployee(task.employee.id)).data;
        if (!card.archived) byId.set(card.id, card);
      } catch {
        // Ignore missing cards while building the master workspace.
      }
    }
  }
  const employees = [...byId.values()].sort((a, b) => (
    String(a.displayName).localeCompare(String(b.displayName), "ru")
  ));
  /** @type {Record<string, (typeof tasksResponse.data.items)[number]>} */
  const tasksByEmployeeId = {};
  for (const task of tasksResponse.data.items) {
    const current = tasksByEmployeeId[task.employee.id];
    if (!current || (current.status === "closed" && task.status !== "closed")) {
      tasksByEmployeeId[task.employee.id] = task;
    }
  }

  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Команда наставника</span>
          <h1>Моя команда</h1>
          <p>Смотрите сотрудников своей команды и быстро переходите к их практике.</p>
        </div>
      </header>
      <TeamListClient initialEmployees={employees} tasksByEmployeeId={tasksByEmployeeId} />

      <header className="page-header">
        <div>
          <span className="eyebrow">Практика команды</span>
          <h2>Запросы на практику</h2>
          <p>Запрашивайте у HR объект практики, когда для сотрудника нет подходящей задачи.</p>
        </div>
      </header>
      <PracticeRequestBoardClient />
    </main>
  );
}
