"use client";

import { useMemo, useState } from "react";
import { ErrorCode, RepositoryError, toErrorMessage } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { requestState } from "@/lib/api/requestState";
import { OperationStatus, PracticeDecision, businessRules, statusLabels } from "@/lib/api/statuses";
import { formatDate, formatDateTime } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

function evidenceUrl(path) {
  if (!path) return "";
  const apiBase = (process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1").replace(/\/$/, "");
  return `${apiBase}${path.replace(/^\/api\/v1/, "")}`;
}

export function PracticeReviewClient({ task }) {
  const { user } = useAuth();
  const [checked, setChecked] = useState(() => Object.fromEntries(task.criteria.map((criterion) => [criterion.id, criterion.passed])));
  const [score, setScore] = useState(() => task.currentReview?.score ?? Math.round((task.criteria.filter((criterion) => criterion.passed).length / task.criteria.length) * 10));
  const [comment, setComment] = useState(task.currentReview?.comment ?? "");
  const [version, setVersion] = useState(task.version);
  const [finalReview, setFinalReview] = useState(task.currentReview);
  const [operation, setOperation] = useState(() => requestState.idle());
  const checkedCount = useMemo(() => Object.values(checked).filter(Boolean).length, [checked]);
  const isPending = operation.status === OperationStatus.PENDING;
  const canReview = user?.role === task.assignedReviewer.role && user?.id === task.assignedReviewer.id;
  const isReadOnly = developmentRepository.isReadOnly || !canReview;
  const usesDevelopmentBearerToken = developmentRepository.usesDevelopmentBearerToken;
  const isFinal = Boolean(finalReview);

  async function submit(decision) {
    if (isPending || isFinal) return;
    if (businessRules.practiceReview.commentRequiredFor.includes(decision) && !comment.trim()) {
      setOperation(requestState.failed("Для выбранного решения обязателен комментарий."));
      return;
    }

    setOperation(requestState.pending());
    try {
      const response = await developmentRepository.submitPracticeReview(task.id, {
        decision,
        criteria: task.criteria.map((criterion) => ({ id: criterion.id, passed: Boolean(checked[criterion.id]) })),
        score: score === "" ? Number.NaN : Number(score),
        comment,
        expectedVersion: version,
      }, user);
      const recordedAt = new Date().toISOString();
      setVersion(response.data.version);
      setFinalReview({
        decision: response.data.effectiveDecision,
        score: response.data.effectiveScore,
        comment: comment.trim(),
        reviewerName: task.assignedReviewer.displayName,
        reviewerRole: task.assignedReviewer.role,
        updatedAt: recordedAt,
      });
      setOperation(requestState.completed(response.data));
    } catch (error) {
      const message = toErrorMessage(error);
      setOperation(error instanceof RepositoryError && error.code === ErrorCode.CONFLICT
        ? requestState.conflict(message)
        : requestState.failed(message));
    }
  }

  return (
    <div className="review-layout">
      <section className="review-main panel">
        <div className="section-heading"><div><span className="eyebrow">Доказательства</span><h2>Материалы попытки</h2></div><span className="muted-count">{task.evidence.length} файла</span></div>
        {task.evidence.length > 0 ? (
          <div className="evidence-grid">
            {task.evidence.map((item, index) => (
              <a className="evidence-card" href={evidenceUrl(item.url) || undefined} target={item.url ? "_blank" : undefined} rel={item.url ? "noreferrer" : undefined} key={`${item.label}-${index}`}>
                <span className="evidence-preview">
                  {item.url ? <img src={evidenceUrl(item.url)} alt={item.label || `Фото ${index + 1}`} /> : <Icon name={item.type === "video" ? "video" : "image"} size={26} />}
                </span>
                <span><strong>{item.label}</strong><small>{item.type === "video" ? "Видео" : "Фото"}{item.sizeBytes ? ` · ${(item.sizeBytes / (1024 * 1024)).toFixed(1)} МБ` : " · синтетический файл"}</small></span>
              </a>
            ))}
          </div>
        ) : <div className="empty-inline"><strong>Материалы ещё не загружены</strong><span>Задание назначено, но сотрудник не отправил попытку.</span></div>}
        {task.draftComment && <div className="employee-submission-comment"><span className="eyebrow">Комментарий сотрудника</span><p>{task.draftComment}</p></div>}

        <div className="divider" />
        <div className="section-heading"><div><span className="eyebrow">Версия {task.criteriaVersion}</span><h2>Критерии оценки</h2></div><span className="criteria-score">{checkedCount}/{task.criteria.length}</span></div>
        <div className="criteria-list">
          {task.criteria.map((criterion) => (
            <label className={`criterion-row ${checked[criterion.id] ? "criterion-checked" : ""}`} key={criterion.id}>
              <input type="checkbox" disabled={isFinal || isReadOnly} checked={checked[criterion.id]} onChange={() => setChecked((current) => ({ ...current, [criterion.id]: !current[criterion.id] }))} />
              <span className="custom-check"><Icon name="check" size={15} /></span>
              <span>{criterion.label}{criterion.required ? " *" : ""}</span>
            </label>
          ))}
        </div>

        <label className="score-field">
          <span>Оценка проверяющего</span>
          <span className="score-input-wrap"><input type="number" min="0" max="10" step="1" disabled={isFinal || isReadOnly} value={score} onChange={(event) => setScore(event.target.value)} /><strong>/ 10</strong></span>
          <small>Целое число от 0 до 10. Оценка и решение фиксируются отдельно.</small>
        </label>

        <label className="comment-field">
          <span>Комментарий проверяющего</span>
          <textarea rows="4" disabled={isFinal || isReadOnly} value={comment} onChange={(event) => setComment(event.target.value)} placeholder="Обязательно для решений «Принято с замечаниями» и «Не принято»" />
          <small>Для решения «Принято» комментарий необязателен.</small>
        </label>

        {finalReview && (
          <div className="form-notice notice-success final-review-summary" role="status">
            <Icon name="check" size={19} />
            <span>
              <strong>{statusLabels.practiceDecision[finalReview.decision]}</strong> · {finalReview.score}/10.
              {finalReview.comment ? ` ${finalReview.comment}` : ""}
              <small>{finalReview.reviewerName || task.assignedReviewer.displayName} · {formatDateTime(finalReview.updatedAt)} · версия {version}</small>
            </span>
          </div>
        )}
        {developmentRepository.isReadOnly && <div className="form-notice notice-pending" role="status"><Icon name="alert" size={19} /><span>Текущий источник данных работает только для чтения.</span></div>}
        {!canReview && !isFinal && <div className="form-notice notice-error" role="alert"><Icon name="shield" size={19} /><span>Оценить работу может только назначенный проверяющий {task.assignedReviewer.displayName}.</span></div>}
        {usesDevelopmentBearerToken && operation.status === OperationStatus.IDLE && !isFinal && <div className="form-notice notice-pending" role="status"><Icon name="alert" size={19} /><span>Dev-режим API: финальный результат сохраняется в DuckDB вместе с автором, ролью, временем, версией и аудитом. Для production потребуется корпоративный SSO/IdP.</span></div>}
        {operation.status === OperationStatus.PENDING && <div className="form-notice notice-pending" role="status"><span className="state-spinner" /><span>Сохраняем финальное решение…</span></div>}
        {(operation.status === OperationStatus.FAILED || operation.status === OperationStatus.CONFLICT) && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.error}</span></div>}

        {!isFinal && (
          <div className="review-actions review-decision-actions" aria-busy={isPending}>
            <button className="button button-ghost" type="button" disabled={isPending || isReadOnly} onClick={() => submit(PracticeDecision.NOT_ACCEPTED)}>Не принято</button>
            <button className="button button-secondary" type="button" disabled={isPending || isReadOnly} onClick={() => submit(PracticeDecision.ACCEPTED_WITH_COMMENTS)}>Принято с замечаниями</button>
            <button className="button button-primary" type="button" disabled={isPending || isReadOnly} onClick={() => submit(PracticeDecision.ACCEPTED)}>{isPending ? "Сохранение…" : "Принято"} <Icon name="check" size={17} /></button>
          </div>
        )}
        {isFinal && <p className="immutable-review-note">Результат финальный и недоступен для редактирования или отмены.</p>}
      </section>

      <aside className="review-aside">
        <section className="panel compact-panel">
          <span className="eyebrow">Задание</span>
          <dl className="detail-list">
            <div><dt>Комплект</dt><dd>{task.kitCode}</dd></div>
            <div><dt>Попытка</dt><dd>№ {task.attemptNumber}</dd></div>
            <div><dt>Назначено</dt><dd>{formatDate(task.assignedAt)}</dd></div>
            <div><dt>Срок</dt><dd>{formatDateTime(task.dueAt)}</dd></div>
            <div><dt>Версия</dt><dd>{version}</dd></div>
          </dl>
        </section>
        <section className="panel compact-panel reviewer-card">
          <span className="eyebrow">Назначенный проверяющий</span>
          <div className="reviewer"><span className="employee-avatar">ПР</span><div><strong>{task.assignedReviewer.displayName}</strong><span>Роль: {task.assignedReviewer.role} · {task.kitCode}</span></div></div>
          <p>Оценить практику может только назначенный проверяющий. После сохранения задание закрывается, а финальное решение остаётся неизменяемым.</p>
        </section>
      </aside>
    </div>
  );
}
