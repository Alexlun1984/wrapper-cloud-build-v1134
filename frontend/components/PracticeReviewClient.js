"use client";

import { useMemo, useState } from "react";
import { ErrorCode, RepositoryError, toErrorMessage } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { requestState } from "@/lib/api/requestState";
import { OperationStatus, PracticeDecision, businessRules, statusLabels } from "@/lib/api/statuses";
import { formatDate, formatDateTime } from "@/lib/formatters";
import { userInitials } from "@/lib/auth/demoAuth";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

function evidenceUrl(path) {
  if (!path) return "";
  const apiBase = (process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1").replace(/\/$/, "");
  return `${apiBase}${path.replace(/^\/api\/v1/, "")}`;
}

function formatFileCount(count) {
  const ending = count % 10 === 1 && count % 100 !== 11
    ? "файл"
    : [2, 3, 4].includes(count % 10) && ![12, 13, 14].includes(count % 100)
      ? "файла"
      : "файлов";
  return `${count} ${ending}`;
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
        <div className="section-heading"><div><span className="eyebrow">Работа сотрудника</span><h2>Фотографии результата</h2></div><span className="muted-count">{formatFileCount(task.evidence.length)}</span></div>
        {task.evidence.length > 0 ? (
          <div className="evidence-grid">
            {task.evidence.map((item, index) => (
              <a className="evidence-card" href={evidenceUrl(item.url) || undefined} target={item.url ? "_blank" : undefined} rel={item.url ? "noreferrer" : undefined} key={`${item.label}-${index}`}>
                <span className="evidence-preview">
                  {item.url ? <img src={evidenceUrl(item.url)} alt={item.label || `Фото ${index + 1}`} /> : <Icon name={item.type === "video" ? "video" : "image"} size={26} />}
                </span>
                <span><strong>{item.label}</strong><small>{item.type === "video" ? "Видео" : "Фото"}{item.sizeBytes ? ` · ${(item.sizeBytes / (1024 * 1024)).toFixed(1)} МБ` : ""}</small></span>
              </a>
            ))}
          </div>
        ) : <div className="empty-inline"><strong>Материалы ещё не загружены</strong><span>Задание назначено, но сотрудник не отправил попытку.</span></div>}
        {task.draftComment && <div className="employee-submission-comment"><span className="eyebrow">Комментарий сотрудника</span><p>{task.draftComment}</p></div>}

        <div className="divider" />
        <div className="section-heading"><div><span className="eyebrow">Проверка работы</span><h2>Критерии оценки</h2></div><span className="criteria-score">{checkedCount}/{task.criteria.length}</span></div>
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
          <span>Оценка</span>
          <span className="score-input-wrap"><input type="number" min="0" max="10" step="1" disabled={isFinal || isReadOnly} value={score} onChange={(event) => setScore(event.target.value)} /><strong>/ 10</strong></span>
          <small>Укажите целое число от 0 до 10.</small>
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
              <small>{finalReview.reviewerName} · {formatDateTime(finalReview.updatedAt)}</small>
            </span>
          </div>
        )}
        {developmentRepository.isReadOnly && <div className="form-notice notice-pending" role="status"><Icon name="alert" size={19} /><span>Сейчас оценку нельзя сохранить. Попробуйте позже.</span></div>}
        {!canReview && !isFinal && <div className="form-notice notice-error" role="alert"><Icon name="shield" size={19} /><span>Оценить работу может только назначенный проверяющий {task.assignedReviewer.displayName}.</span></div>}
        {operation.status === OperationStatus.PENDING && <div className="form-notice notice-pending" role="status"><span className="state-spinner" /><span>Сохраняем результат…</span></div>}
        {(operation.status === OperationStatus.FAILED || operation.status === OperationStatus.CONFLICT) && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.error}</span></div>}

        {!isFinal && (
          <div className="review-actions review-decision-actions" aria-busy={isPending}>
            <button className="button button-ghost" type="button" disabled={isPending || isReadOnly} onClick={() => submit(PracticeDecision.NOT_ACCEPTED)}>Не принято</button>
            <button className="button button-secondary" type="button" disabled={isPending || isReadOnly} onClick={() => submit(PracticeDecision.ACCEPTED_WITH_COMMENTS)}>Принято с замечаниями</button>
            <button className="button button-primary" type="button" disabled={isPending || isReadOnly} onClick={() => submit(PracticeDecision.ACCEPTED)}>{isPending ? "Сохраняем…" : "Принято"} <Icon name="check" size={17} /></button>
          </div>
        )}
        {isFinal && <p className="immutable-review-note">Результат сохранён. Изменить его нельзя.</p>}
      </section>

      <aside className="review-aside">
        <section className="panel compact-panel">
          <span className="eyebrow">Задание</span>
          <dl className="detail-list">
            <div><dt>Комплект</dt><dd>{task.kitCode}</dd></div>
            <div><dt>Попытка</dt><dd>№ {task.attemptNumber}</dd></div>
            <div><dt>Назначено</dt><dd>{formatDate(task.assignedAt)}</dd></div>
            <div><dt>Срок</dt><dd>{formatDateTime(task.dueAt)}</dd></div>
          </dl>
        </section>
        <section className="panel compact-panel reviewer-card">
          <span className="eyebrow">Наставник</span>
          <div className="reviewer"><span className="employee-avatar">{userInitials(task.assignedReviewer.displayName)}</span><div><strong>{task.assignedReviewer.displayName}</strong><span>Комплект: {task.kitCode}</span></div></div>
          <p>Практику оценивает назначенный наставник. Проверьте работу внимательно: после сохранения результат нельзя изменить.</p>
        </section>
      </aside>
    </div>
  );
}
