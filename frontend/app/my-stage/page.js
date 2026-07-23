import Link from "next/link";
import { Icon } from "@/components/Icons";
import { Progress } from "@/components/Progress";
import { StatusPill } from "@/components/StatusPill";
import { developmentRepository } from "@/lib/api/repository";
import { formatCoefficient, formatDate, formatDateTime } from "@/lib/formatters";

export const dynamic = "force-dynamic";

export default async function MyStagePage() {
  const response = await developmentRepository.getMyDevelopment();
  const { employee, nextPracticeTask } = response.data;
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Личная траектория</span><h1>Мой этап</h1><p>Текущий прогресс и один понятный следующий шаг.</p></div>
        <StatusPill tone={employee.risk.isInRiskZone ? employee.risk.severity : "onTrack"}>{employee.risk.isInRiskZone ? employee.risk.statusLabel : "По плану"}</StatusPill>
      </header>

      <section className="stage-hero panel">
        <div className="stage-hero-main">
          <div className="stage-title-row"><div><span className="stage-kicker">Этап {employee.stage.position} из {employee.stage.total}</span><h2>{employee.stage.title}</h2></div><div className="coefficient-chip"><span>Коэффициент</span><strong>{formatCoefficient(employee.coefficient.current)}</strong></div></div>
          <Progress value={employee.stage.progressPercent} label="Прогресс этапа" />
          <div className="stage-facts">
            <div><Icon name="calendar" /><span>Контрольная дата<strong>{formatDate(employee.stage.plannedEndDate)}</strong></span></div>
            <div><Icon name="stage" /><span>Следующий коэффициент<strong>{formatCoefficient(employee.coefficient.target)}</strong></span></div>
            <div><Icon name="clock" /><span>Статус практики<strong>{employee.practice.statusLabel}{employee.practice.decisionLabel ? ` · ${employee.practice.decisionLabel}` : ""}</strong></span></div>
          </div>
        </div>
        <div className="stage-visual" aria-hidden="true"><span className="stage-ring"><strong>{employee.stage.progressPercent}</strong><small>%</small></span><div className="stage-grid-lines" /></div>
      </section>

      <div className="dashboard-grid">
        <section className="next-action panel">
          {nextPracticeTask ? <>
            <div className="section-heading"><div><span className="eyebrow">Следующий шаг</span><h2>{nextPracticeTask.title}</h2></div><span className="date-chip">до {formatDateTime(nextPracticeTask.dueAt)}</span></div>
            <p>{employee.nextStep.description}. Задание назначено в студии {employee.branchId}.</p>
            <div className="action-meta"><span><Icon name="clock" size={17} /> {nextPracticeTask.statusLabel}</span><span><Icon name="users" size={17} /> {nextPracticeTask.assignedReviewer.displayName}</span></div>
            <Link className="button button-primary" href={`/practice/${nextPracticeTask.id}`}>Открыть задание <Icon name="arrow" size={17} /></Link>
          </> : <div className="empty-inline"><strong>Следующая практика ещё не назначена</strong><span>После назначения она появится в этом блоке.</span></div>}
        </section>

        <section className="skills-panel panel">
          <div className="section-heading"><div><span className="eyebrow">Навыки этапа</span><h2>Что уже подтверждено</h2></div><span className="muted-count">1 из 3</span></div>
          <div className="skill-list">
            {employee.skills.map((skill, index) => <div className="skill-row" key={skill.id}><span className={`skill-index ${index === 0 ? "skill-done" : ""}`}>{index === 0 ? <Icon name="check" size={15} /> : index + 1}</span><span><strong>{skill.name}</strong><small>{skill.statusLabel}</small></span></div>)}
          </div>
        </section>
      </div>

      <section className="info-banner"><Icon name="spark" /><div><strong>Коэффициент меняется только после аттестации</strong><span>Практику подтверждает мастер; AI и интерфейс не принимают итоговое решение автоматически.</span></div></section>
    </main>
  );
}
