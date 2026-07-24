"use client";

import Link from "next/link";
import { useMemo } from "react";
import { PracticeStatus, statusLabels } from "@/lib/api/statuses";
import { formatDate, formatDateTime } from "@/lib/formatters";
import { groupPracticeTasksByStatus } from "@/lib/practiceBoard";
import { Icon } from "./Icons";
import { StatusPill } from "./StatusPill";

function taskTone(task) {
  if (task.status === PracticeStatus.CLOSED) {
    if (task.currentReview?.decision === "not_accepted") return "high";
    if (task.currentReview?.decision === "accepted_with_comments") return "watch";
    return "safe";
  }
  if (task.status === PracticeStatus.AWAITING_REVIEW) return "ready";
  return "onTrack";
}

function columnLabel(task) {
  return task.statusLabel ?? statusLabels.practice[task.status];
}

export function MasterBoardClient({ initialTasks = [], summary = {}, title = "Master board" }) {
  const columns = useMemo(() => groupPracticeTasksByStatus(initialTasks), [initialTasks]);

  return (
    <>
      <section className="practice-summary">
        <div className="panel"><span>Всего заданий</span><strong>{summary.total ?? initialTasks.length}</strong></div>
        <div className="panel"><span>В работе</span><strong>{summary.open ?? 0}</strong></div>
        <div className="panel"><span>Ожидают проверки</span><strong>{summary.awaitingReview ?? 0}</strong></div>
        <div className="panel"><span>Закрыто</span><strong>{summary.closed ?? 0}</strong></div>
      </section>

      <section className="master-board-grid">
        {columns.map((column) => (
          <div className="master-board-column panel" key={column.key}>
            <div className="master-board-column-header">
              <div>
                <span className="eyebrow">Колонка</span>
                <h2>{column.label}</h2>
              </div>
              <span className="muted-count">{column.items.length}</span>
            </div>

            <div className="master-board-column-list">
              {column.items.length > 0 ? (
                column.items.map((task) => (
                  <article className="master-board-card" key={task.id}>
                    <div className="master-board-card-top">
                      <div>
                        <span className="eyebrow">{task.id}</span>
                        <h3>{task.kitCode}: {task.title}</h3>
                      </div>
                      <StatusPill tone={taskTone(task)}>{columnLabel(task)}</StatusPill>
                    </div>

                    <p className="master-board-employee">{task.employee.displayName} · {task.employee.id}</p>

                    <div className="master-board-facts">
                      <div><span>Назначено</span><strong>{formatDate(task.assignedAt)}</strong></div>
                      <div><span>Срок</span><strong>{formatDateTime(task.dueAt)}</strong></div>
                      <div><span>Проверяющий</span><strong>{task.assignedReviewer.displayName}</strong></div>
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

                    <div className="practice-journal-footer">
                      <span>Версия критериев: {task.criteriaVersion}</span>
                      <Link className="button button-secondary" href={`/practice/${task.id}`}>Открыть задачу <Icon name="arrow" size={16} /></Link>
                    </div>
                  </article>
                ))
              ) : (
                <div className="empty-inline"><Icon name="search" size={24} /><strong>Здесь пока пусто</strong><span>Когда появятся задачи этого статуса, они отобразятся здесь.</span></div>
              )}
            </div>
          </div>
        ))}
      </section>
    </>
  );
}
