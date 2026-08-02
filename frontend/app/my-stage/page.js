import { Icon } from "@/components/Icons";
import { LmsNextStepPanel } from "@/components/LmsNextStepPanel";
import { Progress } from "@/components/Progress";
import { StageEarnings } from "@/components/StageEarnings";
import { StatusPill } from "@/components/StatusPill";
import { developmentRepository } from "@/lib/api/repository";
import { formatCoefficient, formatDate } from "@/lib/formatters";

export const dynamic = "force-dynamic";

export default async function MyStagePage() {
  const response = await developmentRepository.getMyDevelopment();
  const { employee, nextPracticeTask } = response.data;
  const completedSkills = employee.skills.filter((skill) =>
    /выполн|подтвержд|освоен/i.test(skill.statusLabel),
  ).length;
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Профессиональное развитие</span><h1>Мой прогресс</h1></div>
        <div className="page-header-status">
          <span className="page-header-name">{employee.displayName}</span>
          {employee.risk.isInRiskZone && <StatusPill tone={employee.risk.severity}>{employee.risk.statusLabel}</StatusPill>}
        </div>
      </header>

      <section className="stage-hero panel">
        <div className="stage-hero-main">
          <div className="stage-title-row"><div><span className="stage-kicker">Этап {employee.stage.position} из {employee.stage.total}</span><h2>{employee.stage.title}</h2></div><div className="coefficient-chip"><span>Коэффициент</span><strong>{formatCoefficient(employee.coefficient.current)}</strong></div></div>
          <Progress value={employee.stage.progressPercent} label="Прогресс этапа" tone={employee.risk.isInRiskZone ? "risk" : "onTrack"} />
          <div className="stage-facts">
            <div><Icon name="calendar" /><span>Контрольная дата<strong>{formatDate(employee.stage.plannedEndDate)}</strong></span></div>
            <div><Icon name="stage" /><span>Следующий коэффициент<strong>{formatCoefficient(employee.coefficient.target)}</strong></span></div>
            <div><Icon name="clock" /><span>Статус практики<strong>{employee.practice.statusLabel}{employee.practice.decisionLabel ? ` · ${employee.practice.decisionLabel}` : ""}</strong></span></div>
          </div>
        </div>
        <div className={`stage-visual ${employee.risk.isInRiskZone ? "stage-visual-risk" : "stage-visual-ontrack"}`}>
          <div className="stage-visual-progress" aria-hidden="true">
            <span className="stage-ring"><strong>{employee.stage.progressPercent}</strong><small>%</small></span>
          </div>
          <StageEarnings
            amount={employee.salaryByn}
            isMentor={employee.isMentor}
            mentorSupplementByn={employee.mentorSupplementByn}
            isCurator={employee.isCurator}
            curatorSupplementByn={employee.curatorSupplementByn}
          />
          <div className="stage-grid-lines" aria-hidden="true" />
        </div>
      </section>

      <div className="dashboard-grid">
        <LmsNextStepPanel nextPracticeTask={nextPracticeTask} />

        <section className="skills-panel panel">
          <div className="section-heading"><div><span className="eyebrow">Навыки этапа</span><h2>Что уже освоено</h2></div><span className="muted-count">{completedSkills} из {employee.skills.length}</span></div>
          <div className="skill-list">
            {employee.skills.map((skill, index) => <div className="skill-row" key={skill.id}><span className={`skill-index ${index === 0 ? "skill-done" : ""}`}>{index === 0 ? <Icon name="check" size={15} /> : index + 1}</span><span><strong>{skill.name}</strong><small>{skill.statusLabel}{skill.dueDate ? ` · до ${skill.dueDate}` : ""}</small></span></div>)}
          </div>
        </section>
      </div>

      <section className="info-banner"><Icon name="spark" /><div><strong>Коэффициент изменится после аттестации</strong><span>Сначала завершите практику и получите подтверждение наставника.</span></div></section>
    </main>
  );
}
