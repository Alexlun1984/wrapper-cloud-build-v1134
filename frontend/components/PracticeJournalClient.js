"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { PracticeStatus, statusLabels } from "@/lib/api/statuses";
import { formatDate, formatDateTime } from "@/lib/formatters";
import { Icon } from "./Icons";
import { StatusPill } from "./StatusPill";

const statusFilters = [
  { value: "all", label: "Все" },
  { value: PracticeStatus.ASSIGNED, label: "Назначены" },
  { value: PracticeStatus.AWAITING_REVIEW, label: "На проверке" },
  { value: PracticeStatus.CLOSED, label: "Закрыты" },
];

function taskTone(task) {
  if (task.status === PracticeStatus.CLOSED) {
    if (task.currentReview?.decision === "not_accepted") return "high";
    if (task.currentReview?.decision === "accepted_with_comments") return "watch";
    return "safe";
  }
  if (task.status === PracticeStatus.AWAITING_REVIEW) return "ready";
  return "onTrack";
}

function actionLabel(task, mode) {
  if (mode === "master") {
    if (task.status === PracticeStatus.AWAITING_REVIEW) return "Проверить работу";
    if (task.status === PracticeStatus.CLOSED) return "Открыть результат";
    return "Посмотреть задание";
  }
  if ([PracticeStatus.ASSIGNED, PracticeStatus.IN_PROGRESS].includes(task.status)) return "Выполнить задание";
  if (task.status === PracticeStatus.AWAITING_REVIEW) return "Посмотреть отправку";
  return "Посмотреть результат";
}

export function PracticeJournalClient({ initialTasks, summary, mode = "employee", title = "Журнал практики" }) {
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState("all");
  const visible = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return initialTasks.filter((task) => {
      const matchesStatus = status === "all" || task.status === status;
      const searchable = [task.id, task.title, task.kitCode, task.employee?.displayName].join(" ").toLowerCase();
      return matchesStatus && (!normalized || searchable.includes(normalized));
    });
  }, [initialTasks, query, status]);

  return (
    <>
      <section className="practice-summary">
        <div className="panel"><span>Всего заданий</span><strong>{summary.total}</strong></div>
        <div className="panel"><span>В работе</span><strong>{summary.open}</strong></div>
        <div className="panel"><span>Ожидают проверки</span><strong>{summary.awaitingReview}</strong></div>
        <div className="panel"><span>Закрыто</span><strong>{summary.closed}</strong></div>
      </section>

      <section className="list-toolbar panel practice-toolbar">
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Поиск в журнале</span>
          <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Задание, комплект или сотрудник" />
        </label>
        <div className="segment-control" aria-label="Статус задания">
          {statusFilters.map((filter) => (
            <button key={filter.value} className={status === filter.value ? "segment-active" : ""} type="button" onClick={() => setStatus(filter.value)}>{filter.label}</button>
          ))}
        </div>
        <span className="result-count">{title}: <strong>{visible.length}</strong></span>
      </section>

      {visible.length > 0 ? (
        <section className="practice-journal-list">
          {visible.map((task) => (
            <article className="practice-journal-card panel" key={task.id}>
              <div className="practice-journal-header">
                <div>
                  <span className="eyebrow">{task.id} · попытка {task.attemptNumber}</span>
                  <h2>{task.kitCode}: {task.title}</h2>
                  {mode === "master" && <p>{task.employee.displayName} · {task.employee.id}</p>}
                </div>
                <StatusPill tone={taskTone(task)}>{task.statusLabel ?? statusLabels.practice[task.status]}</StatusPill>
              </div>

              <div className="practice-journal-facts">
                <div><span>Назначено</span><strong>{formatDate(task.assignedAt)}</strong></div>
                <div><span>Срок</span><strong>{formatDateTime(task.dueAt)}</strong></div>
                <div><span>Проверяющий</span><strong>{task.assignedReviewer.displayName}</strong></div>
                <div><span>Материалы</span><strong>{task.evidence.length} из 5</strong></div>
              </div>

              {task.currentReview ? (
                <div className="journal-review-result">
                  <span><strong>{statusLabels.practiceDecision[task.currentReview.decision]}</strong><small>Финальное решение</small></span>
                  <span><strong>{task.currentReview.score}/10</strong><small>Оценка</small></span>
                  <span><strong>{task.currentReview.reviewerName}</strong><small>{formatDateTime(task.currentReview.updatedAt)}</small></span>
                </div>
              ) : task.draftComment ? (
                <p className="journal-comment"><strong>Комментарий сотрудника:</strong> {task.draftComment}</p>
              ) : null}

              {task.evidence.length > 0 && (
                <div className="journal-evidence">
                  {task.evidence.slice(0, 5).map((item, index) => (
                    <span key={item.id ?? `${task.id}-${index}`} title={item.label}>
                      <Icon name={item.type === "video" ? "video" : "image"} size={16} />
                      {item.label}
                    </span>
                  ))}
                </div>
              )}

              <div className="practice-journal-footer">
                <span>Версия критериев: {task.criteriaVersion}</span>
                <Link className="button button-secondary" href={`/practice/${task.id}`}>{actionLabel(task, mode)} <Icon name="arrow" size={16} /></Link>
              </div>
            </article>
          ))}
        </section>
      ) : (
        <section className="empty-inline panel"><Icon name="search" size={24} /><strong>Задания не найдены</strong><span>Измените запрос или фильтр статуса.</span></section>
      )}
    </>
  );
}
