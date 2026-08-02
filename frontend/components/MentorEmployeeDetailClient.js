"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { toErrorMessage } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { formatCoefficient } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { EmployeeProgressionClient } from "./EmployeeProgressionClient";
import { Icon } from "./Icons";
import { PracticeAssignmentClient } from "./PracticeAssignmentClient";
import { Progress } from "./Progress";

export function MentorEmployeeDetailClient({ employeeId }) {
  const { user, isReady } = useAuth();
  const [state, setState] = useState({ loading: true, employee: null, error: "" });
  const allowed = user?.role === "master"
    || (user?.role === "employee" && user.isMentor && user.menteeIds?.includes(employeeId));

  useEffect(() => {
    if (!isReady || !allowed) return;
    let active = true;
    developmentRepository.getEmployee(employeeId)
      .then((response) => {
        if (active) setState({ loading: false, employee: response.data, error: "" });
      })
      .catch((error) => {
        if (active) setState({ loading: false, employee: null, error: toErrorMessage(error) });
      });
    return () => { active = false; };
  }, [allowed, employeeId, isReady]);

  if (!isReady || (allowed && state.loading)) {
    return <main className="page"><div className="empty-inline panel"><strong>Загружаем карточку сотрудника…</strong></div></main>;
  }
  if (!allowed) {
    return <main className="page"><div className="empty-inline panel"><strong>Нет доступа к сотруднику</strong><span>Карточка доступна только назначенному наставнику.</span><Link className="button button-secondary" href="/team">Вернуться к команде</Link></div></main>;
  }
  if (state.error || !state.employee) {
    return <main className="page"><div className="empty-inline panel"><strong>Не удалось загрузить карточку</strong><span>{state.error}</span><Link className="button button-secondary" href="/team">Вернуться к команде</Link></div></main>;
  }

  const employee = state.employee;
  return (
    <main className="page">
      <div className="breadcrumb"><Link href="/team">Моя команда</Link><Icon name="chevron" size={14} /><span>{employee.displayName}</span></div>
      <header className="profile-header panel">
        <div className="profile-identity">
          <span className="profile-avatar">{employee.displayName.split(" ").map((part) => part[0]).slice(0, 2).join("")}</span>
          <div>
            <span className="eyebrow">Сотрудник наставника</span>
            <h1>{employee.displayName}</h1>
            <p>{employee.jobTitleLabel ?? employee.jobTitle} · {employee.branchTitle}</p>
          </div>
        </div>
      </header>

      <section className="panel profile-stage">
        <div className="section-heading"><div><span className="eyebrow">Текущий этап</span><h2>{employee.stage.title}</h2></div><span className="stage-status">{employee.stage.statusLabel}</span></div>
        <Progress value={employee.stage.progressPercent} label="Прогресс этапа" tone={employee.risk.isInRiskZone ? "risk" : "onTrack"} />
        <div className="profile-facts">
          <div><span>Коэффициент</span><strong>{formatCoefficient(employee.coefficient.current)}</strong></div>
          <div><span>Практика</span><strong>{employee.practice.statusLabel}</strong></div>
          <div><span>Следующий шаг</span><strong>{employee.nextStep.description}</strong></div>
        </div>
      </section>

      <PracticeAssignmentClient employee={employee} />
      <EmployeeProgressionClient employee={employee} />
    </main>
  );
}
