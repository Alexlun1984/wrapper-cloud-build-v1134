"use client";

import { useMemo, useState } from "react";
import { ErrorCode, RepositoryError, toErrorMessage } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { requestState } from "@/lib/api/requestState";
import { OperationStatus, PracticeDecision } from "@/lib/api/statuses";
import { formatDate, formatDateTime } from "@/lib/formatters";
import { Icon } from "./Icons";

export function PracticeReviewClient({ task }) {
  const [checked, setChecked] = useState(() => Object.fromEntries(task.criteria.map((criterion) => [criterion.id, criterion.passed])));
  const [comment, setComment] = useState(task.draftComment);
  const [revisionReason, setRevisionReason] = useState("");
  const [version, setVersion] = useState(task.version);
  const [hasReview, setHasReview] = useState(Boolean(task.currentReview));
  const [operation, setOperation] = useState(() => requestState.idle());
  const checkedCount = useMemo(() => Object.values(checked).filter(Boolean).length, [checked]);
  const isPending = operation.status === OperationStatus.PENDING;

  async function submit(decision) {
    if (isPending) return;
    setOperation(requestState.pending());
    try {
      const response = await developmentRepository.submitPracticeReview(task.id, {
        decision,
        criteria: task.criteria.map((criterion) => ({ id: criterion.id, passed: Boolean(checked[criterion.id]) })),
        comment,
        revisionReason: hasReview ? revisionReason : undefined,
        expectedVersion: version,
      }, task.assignedReviewer);
      setVersion(response.data.version);
      setHasReview(true);
      setRevisionReason("");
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
              <button className="evidence-card" type="button" key={`${item.label}-${index}`}>
                <span className="evidence-preview"><Icon name={item.type === "video" ? "video" : "image"} size={26} /></span>
                <span><strong>{item.label}</strong><small>{item.type === "video" ? "Видео" : "Фото"} · синтетический файл</small></span>
              </button>
            ))}
          </div>
        ) : <div className="empty-inline"><strong>Материалы ещё не загружены</strong><span>Задание назначено, но сотрудник не отправил попытку.</span></div>}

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

        <label className="comment-field">
          <span>Комментарий проверяющего</span>
          <textarea rows="4" value={comment} onChange={(event) => setComment(event.target.value)} placeholder="Обязательно, если проверка не пройдена" />
          <small>Обязателен для результата «проверка не пройдена». Данные сохраняются только в mock-репозитории.</small>
        </label>

        {hasReview && <label className="comment-field revision-field">
          <span>Причина изменения оценки</span>
          <textarea rows="2" value={revisionReason} onChange={(event) => setRevisionReason(event.target.value)} placeholder="Обязательна при повторном сохранении оценки" />
          <small>Предыдущая версия остаётся в неизменяемой истории проверки.</small>
        </label>}

        {operation.status === OperationStatus.PENDING && <div className="form-notice notice-pending" role="status"><span className="state-spinner" /><span>Сохраняем решение в mock-репозитории…</span></div>}
        {(operation.status === OperationStatus.FAILED || operation.status === OperationStatus.CONFLICT) && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.error}</span></div>}
        {operation.status === OperationStatus.COMPLETED && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.data.effectiveDecision === PracticeDecision.CONFIRMED ? "Практика подтверждена" : "Проверка не пройдена"}. Итоговая оценка: {operation.data.effectiveScore}/100. Версия {operation.data.version}.</span></div>}

        <div className="review-actions" aria-busy={isPending}>
          <button className="button button-ghost" type="button" disabled={isPending} onClick={() => submit(PracticeDecision.CHECK_FAILED)}>Проверка не пройдена</button>
          <button className="button button-primary" type="button" disabled={isPending} onClick={() => submit(PracticeDecision.CONFIRMED)}>{isPending ? "Сохранение…" : "Подтвердить"} <Icon name="check" size={17} /></button>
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
          <p>Подтверждение доступно только мастеру. Автор, время, версия критериев и изменения оценки попадают в аудит.</p>
        </section>
      </aside>
    </div>
  );
}
