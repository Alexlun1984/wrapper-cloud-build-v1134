import Link from "next/link";
import { notFound } from "next/navigation";
import { EmployeeCommentsEditor } from "@/components/EmployeeCommentsEditor";
import { EmployeeLearningCard } from "@/components/EmployeeLearningCard";
import { EmployeeNotificationComposer } from "@/components/EmployeeNotificationComposer";
import { EmployeeProgressionClient } from "@/components/EmployeeProgressionClient";
import { EmployeeProfileEditor } from "@/components/EmployeeProfileEditor";
import { MentorToggleClient } from "@/components/MentorToggleClient";
import { CuratorToggleClient } from "@/components/CuratorToggleClient";
import { PracticeAssignmentClient } from "@/components/PracticeAssignmentClient";
import { Icon } from "@/components/Icons";
import { Progress } from "@/components/Progress";
import { StatusPill } from "@/components/StatusPill";
import { ErrorCode, RepositoryError } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { formatCoefficient, formatDate, formatDateTime } from "@/lib/formatters";
import { userInitials } from "@/lib/auth/demoAuth";

export const dynamic = "force-dynamic";

export function generateStaticParams() {
  return developmentRepository.listEmployeeIds().map((id) => ({ id }));
}

function riskLabel(employee) {
  return { high: "Высокий риск", medium: "Средний риск", watch: "Наблюдение", safe: "Без риска" }[employee.risk.severity] ?? employee.risk.statusLabel;
}

export default async function EmployeeCardPage({ params }) {
  const { id } = await params;
  let employee;
  let learningProgress;
  try {
    const [employeeResponse, learningResponse] = await Promise.all([
      developmentRepository.getEmployee(id),
      developmentRepository.getEmployeeLearningProgress(id),
    ]);
    employee = employeeResponse.data;
    learningProgress = learningResponse.data;
  } catch (error) {
    if (error instanceof RepositoryError && error.code === ErrorCode.NOT_FOUND) notFound();
    throw error;
  }

  let mentorOf = null;
  try {
    const allEmployees = (await developmentRepository.getEmployees()).data.items;
    mentorOf = allEmployees.find((item) => item.menteeIds?.includes(employee.id)) ?? null;
  } catch {
    mentorOf = null;
  }

  return (
    <main className="page">
      <div className="breadcrumb"><Link href="/hr">Сотрудники</Link><Icon name="chevron" size={14} /><span>{employee.displayName}</span></div>
      <header className="profile-header panel">
        <div className="profile-identity">{employee.photo ? <img className="profile-avatar profile-photo" src={employee.photo} alt={`Фото: ${employee.displayName}`} /> : <span className="profile-avatar profile-photo-placeholder">{userInitials(employee.displayName)}</span>}<div><span className="eyebrow">{employee.branchTitle ?? "Филиал не указан"}</span><h1>{employee.displayName}</h1><p>{employee.employmentStatusLabel ?? employee.employmentStatus} · {employee.jobTitleLabel ?? employee.jobTitle}</p><p className="profile-team-line">Команда: {employee.teamTitle ?? "не назначена"} · Наставник: {employee.assignedMaster?.displayName ?? "не назначен"}</p></div></div>
        <div className="profile-status"><StatusPill tone={employee.risk.severity}>{riskLabel(employee)}</StatusPill><span>Обновлено {formatDateTime(employee.updatedAt)}</span></div>
      </header>

      {employee.archived && <div className="form-notice notice-error employee-access-banner" role="status"><Icon name="alert" size={20} /><span><strong>Сотрудник удалён.</strong> Карточка в архиве; новые назначения недоступны.</span></div>}
      {employee.access?.blocked && !employee.archived && <div className="form-notice notice-error employee-access-banner" role="status"><Icon name="alert" size={20} /><span><strong>Доступ сотрудника заблокирован.</strong> {employee.access.reason}</span></div>}
      {mentorOf && <div className="form-notice notice-pending employee-access-banner" role="status"><Icon name="spark" size={20} /><span>Закреплён за наставником: <strong>{mentorOf.displayName}</strong></span></div>}

      <details className="panel card-collapse">
        <summary className="card-collapse-summary">
          <div><span className="eyebrow">Полномочия и связь</span><strong>Наставничество, кураторство, уведомление</strong></div>
          <span className="card-collapse-summary-meta">{employee.isMentor ? "Наставник" : employee.isCurator ? "Куратор" : "Не назначено"}</span>
        </summary>
        <div className="card-collapse-body">
        <div className="employee-card-tools">
          <section className="panel compact-panel">
            <span className="eyebrow">Наставничество</span>
            <p className="material-aside-copy">Дополнительные полномочия сотрудника для сопровождения коллег.</p>
            <MentorToggleClient employee={employee} />
            <div className="employee-capability-divider" />
            <span className="eyebrow">Кураторство</span>
            <p className="material-aside-copy">После назначения сотруднику станет доступна вкладка «Мои студенты» и доплата за кураторство.</p>
            <CuratorToggleClient employee={employee} />
          </section>
          <EmployeeNotificationComposer employeeId={employee.id} employeeName={employee.displayName} />
        </div>
        </div>
      </details>

      <EmployeeProfileEditor employee={employee} />

      <EmployeeCommentsEditor employee={employee} />

      <div className="profile-grid">
        <div className="profile-main">
          <section className="panel profile-stage">
            <div className="section-heading">
              <div><span className="eyebrow">Текущий этап</span><h2>{employee.stage.title}</h2></div>
              <div className="profile-stage-status-group">
                <span className="stage-status">{employee.stage.statusLabel}</span>
              </div>
            </div>
            <Progress value={employee.stage.progressPercent} label="Прогресс этапа" tone={employee.risk.isInRiskZone ? "risk" : "onTrack"} />
            <div className="profile-facts"><div><span>Плановая дата</span><strong>{formatDate(employee.stage.plannedEndDate)}</strong></div><div><span>Текущий коэффициент</span><strong>{formatCoefficient(employee.coefficient.current)}</strong></div><div><span>Целевой</span><strong>{formatCoefficient(employee.coefficient.target)}</strong></div><div><span>Практика</span><strong>{employee.practice.statusLabel}{employee.practice.decisionLabel ? ` · ${employee.practice.decisionLabel}` : ""}</strong></div></div>
          </section>

          <PracticeAssignmentClient employee={employee} />

          <EmployeeProgressionClient employee={employee} />

          <EmployeeLearningCard progress={learningProgress} />

          <details className="panel card-collapse">
            <summary className="card-collapse-summary"><div><span className="eyebrow">Развитие сотрудника</span><strong>Навыки</strong></div><span className="card-collapse-summary-meta">{employee.skills.length}</span></summary>
            <div className="card-collapse-body">
            <div className="skill-table">
              {employee.skills.map((skill, index) => <div key={skill.id}><span className="skill-index">{index + 1}</span><strong>{skill.name}</strong>{skill.dueDate && <span className="skill-due">до {skill.dueDate}</span>}<span className="skill-state">{skill.statusLabel}</span></div>)}
            </div>
            </div>
          </details>

          <details className="panel card-collapse">
            <summary className="card-collapse-summary"><div><span className="eyebrow">История проверок</span><strong>Проверки практики</strong></div><span className="card-collapse-summary-meta">{(employee.reviewHistory ?? []).length}</span></summary>
            <div className="card-collapse-body">
            {(employee.reviewHistory ?? []).length ? (
              <div className="attempt-list">
                {employee.reviewHistory.map((review) => (
                  <div key={review.id}>
                    <span className="attempt-marker" />
                    <div>
                      <strong>{review.taskTitle}</strong>
                      <span>
                        {formatDate(review.reviewedAt)} · оценка {review.score}/10
                        {review.comment ? ` · ${review.comment}` : ""}
                      </span>
                      {review.taskId ? <Link className="inline-task-link" href={`/practice/${review.taskId}`}>Открыть задание</Link> : null}
                    </div>
                    <StatusPill tone={review.decision === "accepted" ? "safe" : review.decision === "not_accepted" ? "high" : "watch"}>
                      {review.decisionLabel}
                    </StatusPill>
                  </div>
                ))}
              </div>
            ) : (
              <div className="empty-inline"><strong>Проверок пока нет</strong><span>После проверки наставником запись появится здесь.</span></div>
            )}
            </div>
          </details>
        </div>

        <aside className="profile-aside">
          {employee.risk.isInRiskZone ? <section className={`risk-card risk-${employee.risk.severity}`}><div className="risk-card-icon"><Icon name="alert" /></div><span className="eyebrow">Причина сигнала</span><h2>{employee.risk.reason}</h2><dl><div><dt>Владелец</dt><dd>{employee.risk.owner}</dd></div></dl></section> : <section className="panel compact-panel no-risk-card"><Icon name="check" /><h2>Открытых рисков нет</h2><p>Карточка развивается по согласованному плану.</p></section>}
          <section className="panel compact-panel action-card"><span className="eyebrow">Следующее действие</span><h2>{employee.nextStep.description}</h2><p>Контекст: {employee.nextStep.scenario}. Ответственный: {employee.nextStep.owner}.</p></section>
          {employee.coefficient.eligibleAfterAttestation && <section className="ready-note"><Icon name="spark" /><div><strong>Аттестация пройдена</strong><span>Теперь HR может назначить следующий коэффициент.</span></div></section>}
        </aside>
      </div>
    </main>
  );
}
