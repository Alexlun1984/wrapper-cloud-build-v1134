"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { formatDateTime } from "@/lib/formatters";
import { deriveLmsNextStep } from "@/lib/lmsNextStep";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

export function LmsNextStepPanel({ nextPracticeTask }) {
  const { user } = useAuth();
  const [nextStep, setNextStep] = useState(null);

  useEffect(() => {
    let active = true;
    if (user?.role !== "employee") return undefined;
    developmentRepository.getMyLearningProgress(user.id)
      .then((response) => {
        if (active) setNextStep(deriveLmsNextStep(response.data, nextPracticeTask));
      });
    return () => { active = false; };
  }, [nextPracticeTask, user]);

  if (!nextStep) {
    return (
      <section className="next-action panel">
        <span className="state-spinner" /> Определяем следующий шаг…
      </section>
    );
  }

  return (
    <section className="next-action panel">
      <div className="section-heading">
        <div><span className="eyebrow">{nextStep.eyebrow}</span><h2>{nextStep.title}</h2></div>
        {nextStep.dueAt && <span className="date-chip">до {formatDateTime(nextStep.dueAt)}</span>}
      </div>
      <p>{nextStep.description}</p>
      <div className="action-meta">
        {nextStep.type === "lesson" && <span><Icon name="book" size={17} /> Обязательный урок</span>}
        {(nextStep.type === "test" || nextStep.type === "test_review") && <span><Icon name="check" size={17} /> Проверка знаний</span>}
        {nextStep.type === "practice" && <><span><Icon name="clock" size={17} /> {nextStep.statusLabel}</span><span><Icon name="users" size={17} /> Назначенный наставник</span></>}
        {nextStep.type === "practice_pending" && <span><Icon name="clock" size={17} /> Назначает наставник</span>}
      </div>
      {nextStep.href
        ? <Link className="button button-primary" href={nextStep.href}>{nextStep.actionLabel} <Icon name="arrow" size={17} /></Link>
        : <span className="button button-secondary button-disabled" aria-disabled="true">{nextStep.disabledLabel}</span>}
    </section>
  );
}
