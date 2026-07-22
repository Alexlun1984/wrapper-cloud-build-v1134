import Link from "next/link";
import { Icon } from "@/components/Icons";
import { Progress } from "@/components/Progress";
import { StatusPill } from "@/components/StatusPill";
import { currentEmployee } from "@/lib/fixtures";

export default function MyStagePage() {
  const employee = currentEmployee;
  return (
    <main className="page">
      <header className="page-header">
        <div><span className="eyebrow">Личная траектория</span><h1>Мой этап</h1><p>Текущий прогресс и один понятный следующий шаг.</p></div>
        <StatusPill tone="onTrack">По плану</StatusPill>
      </header>

      <section className="stage-hero panel">
        <div className="stage-hero-main">
          <div className="stage-title-row"><div><span className="stage-kicker">Этап 2 из 5</span><h2>{employee.stage}</h2></div><div className="coefficient-chip"><span>Коэффициент</span><strong>{employee.coefficient}</strong></div></div>
          <Progress value={employee.progress} label="Прогресс этапа" />
          <div className="stage-facts">
            <div><Icon name="calendar" /><span>Контрольная дата<strong>{employee.plannedEnd}</strong></span></div>
            <div><Icon name="stage" /><span>Следующий коэффициент<strong>{employee.targetCoefficient}</strong></span></div>
            <div><Icon name="clock" /><span>Статус практики<strong>Запланирована</strong></span></div>
          </div>
        </div>
        <div className="stage-visual" aria-hidden="true"><span className="stage-ring"><strong>{employee.progress}</strong><small>%</small></span><div className="stage-grid-lines" /></div>
      </section>

      <div className="dashboard-grid">
        <section className="next-action panel">
          <div className="section-heading"><div><span className="eyebrow">Следующий шаг</span><h2>Практика «целый капот»</h2></div><span className="date-chip">23 июля</span></div>
          <p>Выполнить учебную оклейку под наблюдением мастера. Работа уже добавлена в производственный план студии MSQ-01.</p>
          <div className="action-meta"><span><Icon name="clock" size={17} /> 10:00–13:00</span><span><Icon name="users" size={17} /> Мастер-02</span></div>
          <Link className="button button-primary" href="/practice/PT-2026-002">Открыть задание <Icon name="arrow" size={17} /></Link>
        </section>

        <section className="skills-panel panel">
          <div className="section-heading"><div><span className="eyebrow">Навыки этапа</span><h2>Что уже подтверждено</h2></div><span className="muted-count">1 из 3</span></div>
          <div className="skill-list">
            {employee.skills.map((skill, index) => <div className="skill-row" key={skill.name}><span className={`skill-index ${index === 0 ? "skill-done" : ""}`}>{index === 0 ? <Icon name="check" size={15} /> : index + 1}</span><span><strong>{skill.name}</strong><small>{skill.state}</small></span></div>)}
          </div>
        </section>
      </div>

      <section className="info-banner"><Icon name="spark" /><div><strong>Рекомендация носит справочный характер</strong><span>Коэффициент изменяется только после человеческого решения и фиксации результата.</span></div></section>
    </main>
  );
}
