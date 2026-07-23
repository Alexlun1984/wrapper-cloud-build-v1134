"use client";

import { useMemo, useState } from "react";
import { ErrorCode, RepositoryError, toErrorMessage } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { requestState } from "@/lib/api/requestState";
import { OperationStatus, PracticeDecision } from "@/lib/api/statuses";
import { formatDate, formatDateTime } from "@/lib/formatters";
import { Icon } from "./Icons";

function evidenceUrl(path) {
  if (!path) return "";
  const apiBase = (process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1").replace(/\/$/, "");
  return `${apiBase}${path.replace(/^\/api\/v1/, "")}`;
}

export function PracticeReviewClient({ task }) {
  const [checked, setChecked] = useState(() => Object.fromEntries(task.criteria.map((criterion) => [criterion.id, criterion.passed])));
  const [score, setScore] = useState(() => task.currentReview?.score ?? Math.round((task.criteria.filter((criterion) => criterion.passed).length / task.criteria.length) * 100));
  const [comment, setComment] = useState(task.draftComment);
  const [revisionReason, setRevisionReason] = useState("");
  const [cancellationReason, setCancellationReason] = useState("");
  const [showCancellation, setShowCancellation] = useState(false);
  const [version, setVersion] = useState(task.version);
  const [hasReview, setHasReview] = useState(task.currentReview?.decision === PracticeDecision.CONFIRMED);
  const [lastDecision, setLastDecision] = useState(task.currentReview?.decision ?? null);
  const [operation, setOperation] = useState(() => requestState.idle());
  const checkedCount = useMemo(() => Object.values(checked).filter(Boolean).length, [checked]);
  const isPending = operation.status === OperationStatus.PENDING;
  const isReadOnly = developmentRepository.isReadOnly;
  const usesDevelopmentBearerToken = developmentRepository.usesDevelopmentBearerToken;

  async function submit(decision) {
    if (isPending) return;
    setOperation(requestState.pending());
    try {
      const response = await developmentRepository.submitPracticeReview(task.id, {
        decision,
        criteria: task.criteria.map((criterion) => ({ id: criterion.id, passed: Boolean(checked[criterion.id]) })),
        score: score === "" ? Number.NaN : Number(score),
        comment,
        revisionReason: hasReview ? revisionReason : undefined,
        expectedVersion: version,
      }, task.assignedReviewer);
      setVersion(response.data.version);
      setHasReview(response.data.effectiveDecision === PracticeDecision.CONFIRMED);
      setLastDecision(response.data.effectiveDecision);
      setRevisionReason("");
      setOperation(requestState.completed(response.data));
    } catch (error) {
      const message = toErrorMessage(error);
      setOperation(error instanceof RepositoryError && error.code === ErrorCode.CONFLICT
        ? requestState.conflict(message)
        : requestState.failed(message));
    }
  }

  async function cancelConfirmation() {
    if (isPending) return;
    setOperation(requestState.pending());
    try {
      const response = await developmentRepository.cancelPracticeConfirmation(task.id, {
        reason: cancellationReason,
        expectedVersion: version,
      }, task.assignedReviewer);
      setVersion(response.data.version);
      setHasReview(false);
      setLastDecision(null);
      setShowCancellation(false);
      setCancellationReason("");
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
        <div className="section-heading"><div><span className="eyebrow">Версия {task.criteriaVersion}</span><h2>Критерии проверки</h2></div><span className="criteria-score">{checkedCount}/{task.criteria.length}</span></div>
        <div className="criteria-list">
          {task.criteria.map((criterion) => (
            <label className={`criterion-row ${checked[criterion.id] ? "criterion-checked" : ""}`} key={criterion.id}>
              <input type="checkbox" checked={checked[criterion.id]} onChange={() => setChecked((current) => ({ ...current, [criterion.id]: !current[criterion.id] }))} />
              <span className="custom-check"><Icon name="check" size={15} /></span>
              <span>{criterion.label}</span>
            </label>
          ))}
        </div>

        <label className="score-field">
          <span>Оценка мастера</span>
          <span className="score-input-wrap"><input type="number" min="0" max="100" step="1" value={score} onChange={(event) => setScore(event.target.value)} /><strong>/ 100</strong></span>
          <small>Целое число от 0 до 100. Итог при противоречии — наименьшая действующая оценка.</small>
        </label>

        <label className="comment-field">
          <span>Комментарий проверяющего</span>
          <textarea rows="4" value={comment} onChange={(event) => setComment(event.target.value)} placeholder="Обязательно, если проверка не пройдена" />
          <small>Обязателен для результата «проверка не пройдена».</small>
        </label>

        {hasReview && <label className="comment-field revision-field">
          <span>Причина изменения оценки</span>
          <textarea rows="2" value={revisionReason} onChange={(event) => setRevisionReason(event.target.value)} placeholder="Обязательна при повторном сохранении оценки" />
          <small>Предыдущая версия остаётся в неизменяемой истории проверки.</small>
        </label>}

        {showCancellation && <div className="cancellation-panel">
          <label className="comment-field">
            <span>Причина отмены подтверждения</span>
            <textarea rows="2" value={cancellationReason} onChange={(event) => setCancellationReason(event.target.value)} placeholder="Обязательная причина отмены" />
            <small>Подтверждение будет отменено, а действие останется в аудите.</small>
          </label>
          <div className="cancellation-actions"><button className="button button-secondary" type="button" disabled={isPending} onClick={() => setShowCancellation(false)}>Не отменять</button><button className="button button-ghost" type="button" disabled={isPending} onClick={cancelConfirmation}>Подтвердить отмену</button></div>
        </div>}

        {isReadOnly && <div className="form-notice notice-pending" role="status"><Icon name="alert" size={19} /><span>Текущий источник данных работает только для чтения.</span></div>}
        {usesDevelopmentBearerToken && operation.status === OperationStatus.IDLE && <div className="form-notice notice-pending" role="status"><Icon name="alert" size={19} /><span>Dev-режим API v0.8: результат сохраняется в DuckDB с аудитом, а мастер определяется по локальному Bearer-токену. Для production потребуется корпоративный SSO/IdP.</span></div>}
        {operation.status === OperationStatus.PENDING && <div className="form-notice notice-pending" role="status"><span className="state-spinner" /><span>Сохраняем решение…</span></div>}
        {(operation.status === OperationStatus.FAILED || operation.status === OperationStatus.CONFLICT) && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.error}</span></div>}
        {operation.status === OperationStatus.COMPLETED && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.data.cancelled ? `Подтверждение отменено. Версия ${operation.data.version}.` : <>{operation.data.effectiveDecision === PracticeDecision.CONFIRMED ? "Практика подтверждена" : "Проверка не пройдена"}. Итоговая оценка: {operation.data.effectiveScore}/100. {operation.data.nextAttempt ? `Создана новая попытка № ${operation.data.nextAttempt.attemptNumber} (${operation.data.nextAttempt.id}).` : ""} Версия {operation.data.version}.</>}</span></div>}

        <div className="review-actions" aria-busy={isPending}>
          {hasReview && !showCancellation && <button className="button button-ghost" type="button" disabled={isPending || isReadOnly} onClick={() => setShowCancellation(true)}>Отменить подтверждение</button>}
          <button className="button button-ghost" type="button" disabled={isPending || isReadOnly || showCancellation || lastDecision === PracticeDecision.CHECK_FAILED} onClick={() => submit(PracticeDecision.CHECK_FAILED)}>Проверка не пройдена</button>
          <button className="button button-primary" type="button" disabled={isPending || isReadOnly || showCancellation || lastDecision === PracticeDecision.CHECK_FAILED} onClick={() => submit(PracticeDecision.CONFIRMED)}>{isPending ? "Сохранение…" : "Подтвердить"} <Icon name="check" size={17} /></button>
        </div>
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
          <span className="eyebrow">Проверяющий</span>
          <div className="reviewer"><span className="employee-avatar">M2</span><div><strong>{task.assignedReviewer.displayName}</strong><span>Роль: мастер · {task.kitCode}</span></div></div>
          <p>Проверка доступна только назначенному мастеру. Оценка 0–100, автор, время, версия, изменение и отмена попадают в аудит.</p>
        </section>
      </aside>
    </div>
  );
}
