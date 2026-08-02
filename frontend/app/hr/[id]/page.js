import Link from "next/link";
import { notFound } from "next/navigation";
import { EmployeeCardTabs } from "@/components/EmployeeCardTabs";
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

function capabilityLabel(employee) {
  const roles = [];
  if (employee.isMentor) roles.push("Наставник");
  if (employee.isCurator) roles.push("Куратор");
  return roles.length ? roles.join(" · ") : "Без доп. ролей";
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

  const reviews = employee.reviewHistory ?? [];
  const learningPercent = learningProgress.summary?.progressPercent ?? 0;
  const roles = capabilityLabel(employee);

  const overview = (
    <div className="employee-overview-tab">
    <div className="employee-overview-layout">
      <section className="employee-overview-stage">
        <div className="employee-section-heading">
          <div><span className="eyebrow">Текущий этап</span><h2>{employee.stage.title}</h2></div>
          <span className="stage-status">{employee.stage.statusLabel}</span>
        </div>
        <Progress value={employee.stage.progressPercent} label="Прогресс этапа" tone={employee.risk.isInRiskZone ? "risk" : "onTrack"} />
        <dl className="employee-overview-facts">
          <div><dt>Плановая дата</dt><dd>{formatDate(employee.stage.plannedEndDate)}</dd></div>
          <div><dt>Текущий коэффициент</dt><dd>{formatCoefficient(employee.coefficient.current)}</dd></div>
          <div><dt>Целевой</dt><dd>{formatCoefficient(employee.coefficient.target)}</dd></div>
          <div><dt>Практика</dt><dd>{employee.practice.statusLabel}{employee.practice.decisionLabel ? ` · ${employee.practice.decisionLabel}` : ""}</dd></div>
        </dl>
      </section>

      <aside className="employee-overview-signals">
        {employee.risk.isInRiskZone ? (
          <section className={`employee-signal employee-signal-risk risk-${employee.risk.severity}`}>
            <Icon name="alert" size={18} />
            <div><span className="eyebrow">Причина сигнала</span><strong>{employee.risk.reason}</strong><small>Владелец: {employee.risk.owner}</small></div>
          </section>
        ) : (
          <section className="employee-signal employee-signal-safe">
            <Icon name="check" size={18} />
            <div><span className="eyebrow">Статус</span><strong>Открытых рисков нет</strong><small>Развитие идёт по согласованному плану.</small></div>
          </section>
        )}
        <section className="employee-signal employee-signal-action">
          <Icon name="arrow" size={18} />
          <div><span className="eyebrow">Следующее действие</span><strong>{employee.nextStep.description}</strong><small>{employee.nextStep.scenario} · {employee.nextStep.owner}</small></div>
        </section>
        {employee.coefficient.eligibleAfterAttestation ? (
          <section className="employee-signal employee-signal-ready">
            <Icon name="spark" size={18} />
            <div><span className="eyebrow">Готово к изменению</span><strong>Аттестация пройдена</strong><small>HR может назначить следующий коэффициент.</small></div>
          </section>
        ) : null}
      </aside>
    </div>
    <EmployeeCommentsEditor employee={employee} />
    </div>
  );

  const profile = <EmployeeProfileEditor employee={employee} />;

  const development = (
    <div className="employee-tab-stack employee-development-tab">
      <PracticeAssignmentClient employee={employee} />
      <EmployeeProgressionClient employee={employee} />
      <EmployeeLearningCard progress={learningProgress} />
      <section className="panel employee-skills-panel">
        <div className="employee-section-heading">
          <div><span className="eyebrow">Развитие сотрудника</span><h2>Навыки</h2></div>
          <span className="employee-section-count">{employee.skills.length}</span>
        </div>
        <div className="skill-table">
          {employee.skills.map((skill, index) => (
            <div key={skill.id}>
              <span className="skill-index">{index + 1}</span>
              <strong>{skill.name}</strong>
              {skill.dueDate ? <span className="skill-due">до {skill.dueDate}</span> : null}
              <span className="skill-state">{skill.statusLabel}</span>
            </div>
          ))}
        </div>
      </section>
    </div>
  );

  const access = (
    <div className="employee-access-layout">
      <section className="panel employee-capabilities-panel">
        <div className="employee-section-heading">
          <div><span className="eyebrow">Полномочия</span><h2>Дополнительные роли</h2></div>
          <span className="employee-section-count">{roles}</span>
        </div>
        <div className="employee-capability-block">
          <div><strong>Наставничество</strong><p>Сопровождение коллег, проверка практики и дополнительная выплата.</p></div>
          <MentorToggleClient employee={employee} />
        </div>
        <div className="employee-capability-block">
          <div><strong>Кураторство</strong><p>Работа со студентами и доплата за кураторство.</p></div>
          <CuratorToggleClient employee={employee} />
        </div>
      </section>
      <EmployeeNotificationComposer employeeId={employee.id} employeeName={employee.displayName} />
    </div>
  );

  const history = (
    <section className="panel employee-history-panel">
      <div className="employee-section-heading">
        <div><span className="eyebrow">История проверок</span><h2>Проверки практики</h2></div>
        <span className="employee-section-count">{reviews.length}</span>
      </div>
      {reviews.length ? (
        <div className="attempt-list">
          {reviews.map((review) => (
            <div key={review.id}>
              <span className="attempt-marker" />
              <div>
                <strong>{review.taskTitle}</strong>
                <span>{formatDate(review.reviewedAt)} · оценка {review.score}/10{review.comment ? ` · ${review.comment}` : ""}</span>
                {review.taskId ? <Link className="inline-task-link" href={`/practice/${review.taskId}`}>Открыть задание</Link> : null}
              </div>
              <StatusPill tone={review.decision === "accepted" ? "safe" : review.decision === "not_accepted" ? "high" : "watch"}>{review.decisionLabel}</StatusPill>
            </div>
          ))}
        </div>
      ) : (
        <div className="empty-inline"><strong>Проверок пока нет</strong><span>После проверки наставником запись появится здесь.</span></div>
      )}
    </section>
  );

  return (
    <main className="page employee-card-page">
      <div className="breadcrumb"><Link href="/hr">Сотрудники</Link><Icon name="chevron" size={14} /><span>{employee.displayName}</span></div>

      <header className="panel employee-card-hero">
        <div className="employee-card-person">
          {employee.photo ? <img className="profile-avatar profile-photo" src={employee.photo} alt={`Фото: ${employee.displayName}`} /> : <span className="profile-avatar profile-photo-placeholder">{userInitials(employee.displayName)}</span>}
          <div className="employee-card-person-copy">
            <span className="eyebrow">{employee.branchTitle ?? "Филиал не указан"}</span>
            <div className="employee-card-title-row"><h1>{employee.displayName}</h1><StatusPill tone={employee.risk.severity}>{riskLabel(employee)}</StatusPill></div>
            <p>{employee.jobTitleLabel ?? employee.jobTitle} · {employee.employmentStatusLabel ?? employee.employmentStatus}</p>
            <div className="employee-card-meta"><span>Команда: <strong>{employee.teamTitle ?? "не назначена"}</strong></span><span>Наставник: <strong>{employee.assignedMaster?.displayName ?? "не назначен"}</strong></span></div>
          </div>
        </div>
        <div className="employee-card-hero-side"><span className="employee-role-chip">{roles}</span><small>Обновлено {formatDateTime(employee.updatedAt)}</small></div>
      </header>

      <section className="panel employee-summary-strip" aria-label="Краткая сводка по сотруднику">
        <div><span>Этап</span><strong>{employee.stage.title}</strong><small>{employee.stage.progressPercent}% выполнено</small></div>
        <div><span>Коэффициент</span><strong>{formatCoefficient(employee.coefficient.current)}</strong><small>цель {formatCoefficient(employee.coefficient.target)}</small></div>
        <div><span>Обучение</span><strong>{learningPercent}%</strong><small>{learningProgress.summary.completedLessons}/{learningProgress.summary.totalLessons} уроков</small></div>
        <div><span>Практика</span><strong>{employee.practice.statusLabel}</strong><small>{employee.practice.decisionLabel ?? "решение не принято"}</small></div>
        <div><span>Роли</span><strong>{roles}</strong><small>{mentorOf ? `Наставник: ${mentorOf.displayName}` : "назначения сотрудника"}</small></div>
      </section>

      <div className="employee-card-notices">
        {employee.archived ? <div className="form-notice notice-error employee-access-banner" role="status"><Icon name="alert" size={20} /><span><strong>Сотрудник удалён.</strong> Карточка в архиве; новые назначения недоступны.</span></div> : null}
        {employee.access?.blocked && !employee.archived ? <div className="form-notice notice-error employee-access-banner" role="status"><Icon name="alert" size={20} /><span><strong>Доступ сотрудника заблокирован.</strong> {employee.access.reason}</span></div> : null}
        {mentorOf ? <div className="form-notice notice-pending employee-access-banner" role="status"><Icon name="spark" size={20} /><span>Закреплён за наставником: <strong>{mentorOf.displayName}</strong></span></div> : null}
      </div>

      <EmployeeCardTabs
        overview={overview}
        profile={profile}
        development={development}
        access={access}
        history={history}
        historyCount={reviews.length}
      />
    </main>
  );
}
