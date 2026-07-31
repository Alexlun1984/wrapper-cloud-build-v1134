"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { OperationStatus } from "@/lib/api/statuses";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";
import { useAuth } from "./AuthProvider";

export function EmployeeCommentsEditor({ employee }) {
  const router = useRouter();
  const { user } = useAuth();
  const editorActor = {
    id: user?.id || "HR-01",
    role: user?.role || "hr",
    displayName: user?.displayName || "HR",
  };
  const [comments, setComments] = useState(employee.comments ?? "");
  const [reason, setReason] = useState("");
  const [version, setVersion] = useState(employee.version ?? 1);
  const [operation, setOperation] = useState({ status: OperationStatus.IDLE, message: "" });
  const pending = operation.status === OperationStatus.PENDING;

  if (employee.archived) return null;

  async function submit(event) {
    event.preventDefault();
    if (pending) return;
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
        comments: comments.trim(),
        reason: reason.trim(),
        expectedVersion: version,
      }, editorActor);
      setVersion(response.data.version);
      setReason("");
      setOperation({ status: OperationStatus.COMPLETED, message: "Комментарии сохранены." });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, message: toErrorMessage(error) });
    }
  }

  return (
    <section className="panel compact-panel employee-comments-panel">
      <div className="section-heading">
        <div><span className="eyebrow">Заметки HR</span><h2>Комментарии</h2></div>
      </div>
      <form onSubmit={submit}>
        <textarea
          maxLength="10000"
          rows="5"
          value={comments}
          onChange={(event) => setComments(event.target.value)}
          placeholder="Записи о встречах, договорённости, наблюдения"
        />
        <label className="progression-comment">
          <span>Причина изменения</span>
          <textarea required minLength="10" maxLength="1000" rows="2" value={reason} onChange={(event) => setReason(event.target.value)} placeholder="Коротко объясните, что изменилось" />
        </label>
        <button className="button button-primary" type="submit" disabled={pending}>{pending ? "Сохраняем…" : "Сохранить комментарии"}</button>
      </form>
      {operation.status === OperationStatus.FAILED && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div>}
      {operation.status === OperationStatus.COMPLETED && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>}
    </section>
  );
}
