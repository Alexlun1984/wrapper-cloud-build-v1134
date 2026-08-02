"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { OperationStatus } from "@/lib/api/statuses";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";
import { useAuth } from "./AuthProvider";

const COMMENTS_LIMIT = 10000;
const NEW_COMMENT_LIMIT = 3000;

export function EmployeeCommentsEditor({ employee }) {
  const router = useRouter();
  const { user } = useAuth();
  const editorActor = {
    id: user?.id || "HR-01",
    role: user?.role || "hr",
    displayName: user?.displayName || "HR",
  };
  const [history, setHistory] = useState(employee.comments ?? "");
  const [newComment, setNewComment] = useState("");
  const [version, setVersion] = useState(employee.version ?? 1);
  const [operation, setOperation] = useState({ status: OperationStatus.IDLE, message: "" });
  const pending = operation.status === OperationStatus.PENDING;
  const availableLength = Math.max(0, COMMENTS_LIMIT - history.trim().length - 48);
  const inputLimit = Math.min(NEW_COMMENT_LIMIT, availableLength);
  const historyEntries = history.trim() ? history.trim().split(/\n\s*\n+/) : [];

  if (employee.archived) return null;

  async function submit(event) {
    event.preventDefault();
    const text = newComment.trim();
    if (pending || !text) return;

    const date = new Intl.DateTimeFormat("ru-RU", { day: "2-digit", month: "2-digit", year: "numeric" }).format(new Date());
    const author = editorActor.displayName === "HR" ? "HR" : editorActor.displayName;
    const entry = `${date} — ${author}: ${text}`;
    const previous = history.trim();
    const comments = previous ? `${previous}\n\n${entry}` : entry;
    if (comments.length > COMMENTS_LIMIT) {
      setOperation({ status: OperationStatus.FAILED, message: "Достигнут лимит истории комментариев. Сократите новую запись." });
      return;
    }

    setOperation({ status: OperationStatus.PENDING, message: "" });
    try {
      const response = await developmentRepository.updateEmployeeProfile(employee.id, {
        lastName: employee.lastName ?? "",
        firstName: employee.firstName ?? "",
        patronymic: employee.patronymic ?? "",
        branchId: employee.branchId ?? "MSQ-01",
        teamId: employee.teamId ?? "",
        employmentStatus: employee.employmentStatus ?? "active",
        jobTitle: employee.jobTitle ?? "wrapper",
        managerComment: employee.managerComment ?? "",
        expertAssessment: employee.expertAssessment ?? "",
        workQualities: employee.workQualities ?? "",
        plannedEndDate: employee.stage?.plannedEndDate?.slice?.(0, 10) ?? "",
        hrDevelopmentComment: employee.hrDevelopmentComment ?? "",
        comments,
        reason: "Добавлен новый комментарий HR",
        expectedVersion: version,
      }, editorActor);
      setHistory(comments);
      setNewComment("");
      setVersion(response.data.version);
      setOperation({ status: OperationStatus.COMPLETED, message: "Комментарий добавлен в историю." });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, message: toErrorMessage(error) });
    }
  }

  return (
    <section className="panel compact-panel employee-comments-panel">
      <div className="employee-comments-heading">
        <div><span className="eyebrow">Заметки HR</span><h2>История комментариев</h2></div>
        <span className="employee-comments-status">{historyEntries.length ? `${historyEntries.length} записей` : "Пока пусто"}</span>
      </div>

      <div className={`employee-comments-history ${history.trim() ? "has-comments" : "is-empty"}`} aria-label="Ранее сохранённые комментарии HR">
        {historyEntries.length ? <div className="employee-comments-history-list">{historyEntries.map((entry, index) => <article key={`${index}-${entry.slice(0, 24)}`}><span>{index + 1}</span><p>{entry}</p></article>)}</div> : <div className="empty-inline"><strong>Комментариев пока нет</strong><span>Первая запись появится здесь после сохранения.</span></div>}
      </div>

      <form className="employee-comments-add-form" onSubmit={submit}>
        <label>
          <span>Новый комментарий</span>
          <textarea required maxLength={inputLimit || 1} rows="4" value={newComment} onChange={(event) => setNewComment(event.target.value)} placeholder="Добавьте новую запись — предыдущие комментарии сохранятся без изменений" disabled={!inputLimit || pending} />
          <small>{inputLimit ? `${newComment.length} из ${inputLimit} символов` : "Лимит истории комментариев исчерпан"}</small>
        </label>
        <button className="button button-primary" type="submit" disabled={pending || !newComment.trim() || !inputLimit}>{pending ? "Добавляем…" : "Добавить комментарий"}</button>
      </form>

      {operation.status === OperationStatus.FAILED ? <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div> : null}
      {operation.status === OperationStatus.COMPLETED ? <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div> : null}
    </section>
  );
}
