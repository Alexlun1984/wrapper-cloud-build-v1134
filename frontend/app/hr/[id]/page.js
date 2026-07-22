import Link from "next/link";
import { notFound } from "next/navigation";
import { DemoAction } from "@/components/DemoAction";
import { Icon } from "@/components/Icons";
import { Progress } from "@/components/Progress";
import { StatusPill } from "@/components/StatusPill";
import { employees, getEmployee } from "@/lib/fixtures";

export function generateStaticParams() {
  return employees.map((employee) => ({ id: employee.id }));
}

function toneForRisk(risk) {
  return risk === "safe" ? "safe" : risk;
}

function riskLabel(risk) {
  return { high: "Высокий риск", medium: "Средний риск", watch: "Наблюдение", safe: "Без риска" }[risk];
}

export default async function EmployeeCardPage({ params }) {
  const { id } = await params;
  const employee = getEmployee(id);
  if (!employee) notFound();

  return (
    <main className="page">
      <div className="breadcrumb"><Link href="/hr">Сотрудники</Link><Icon name="chevron" size={14} /><span>{employee.name}</span></div>
      <header className="profile-header panel">
        <div className="profile-identity"><span className="profile-avatar">{employee.name.slice(-2)}</span><div><span className="eyebrow">{employee.id} · {employee.studio}</span><h1>{employee.name}</h1><p>{employee.personStatus} · {employee.role}</p></div></div>
        <div className="profile-status"><StatusPill tone={toneForRisk(employee.risk)}>{riskLabel(employee.risk)}</StatusPill><span>Обновлено 21.07.2026, 14:30</span></div>
      </header>

      <div className="profile-grid">
        <div className="profile-main">
          <section className="panel profile-stage">
            <div className="section-heading"><div><span className="eyebrow">Текущий этап</span><h2>{employee.stage}</h2></div><span className="stage-status">{employee.stageStatus}</span></div>
            <Progress value={employee.progress} label="Прогресс этапа" />
            <div className="profile-facts"><div><span>Плановая дата</span><strong>{employee.plannedEnd}</strong></div><div><span>Текущий коэффициент</span><strong>{employee.coefficient}</strong></div><div><span>Целевой</span><strong>{employee.targetCoefficient}</strong></div><div><span>Практика</span><strong>{employee.practice}</strong></div></div>
          </section>

          <section className="panel">
            <div className="section-heading"><div><span className="eyebrow">Матрица развития</span><h2>Навыки</h2></div><span className="muted-count">{employee.skills.length} позиции</span></div>
            <div className="skill-table">
              {employee.skills.map((skill, index) => <div key={skill.name}><span className="skill-index">{index + 1}</span><strong>{skill.name}</strong><span className="skill-state">{skill.state}</span></div>)}
            </div>
          </section>

          <section className="panel">
            <div className="section-heading"><div><span className="eyebrow">Неизменяемая история</span><h2>Проверки</h2></div><span className="muted-count">{employee.attempts.length}</span></div>
            {employee.attempts.length ? <div className="attempt-list">{employee.attempts.map((attempt, index) => <div key={`${attempt.date}-${index}`}><span className="attempt-marker" /><div><strong>{attempt.task}</strong><span>{attempt.date} · {attempt.reviewer}</span></div><StatusPill tone={attempt.result === "Подтверждено" ? "safe" : "watch"}>{attempt.result}</StatusPill></div>)}</div> : <div className="empty-inline"><strong>Проверок пока нет</strong><span>История появится после первой отправленной попытки.</span></div>}
          </section>
        </div>

        <aside className="profile-aside">
          {employee.risk !== "safe" ? <section className={`risk-card risk-${employee.risk}`}><div className="risk-card-icon"><Icon name="alert" /></div><span className="eyebrow">Причина сигнала</span><h2>{employee.riskReason}</h2><dl><div><dt>Владелец</dt><dd>{employee.owner}</dd></div><div><dt>Срок реакции</dt><dd>22.07.2026</dd></div></dl></section> : <section className="panel compact-panel no-risk-card"><Icon name="check" /><h2>Открытых рисков нет</h2><p>Карточка развивается по согласованному плану.</p></section>}
          <section className="panel compact-panel action-card"><span className="eyebrow">Следующее действие</span><h2>{employee.nextStep}</h2><p>Сценарий: {employee.scenario}. Ответственный — {employee.owner}.</p><DemoAction label={employee.readiness ? "Передать на решение" : "Выполнить демо-действие"} /></section>
          {employee.readiness && <section className="ready-note"><Icon name="spark" /><div><strong>Условия перехода выполнены</strong><span>Это готовность к решению, а не автоматическое повышение.</span></div></section>}
        </aside>
      </div>
    </main>
  );
}
