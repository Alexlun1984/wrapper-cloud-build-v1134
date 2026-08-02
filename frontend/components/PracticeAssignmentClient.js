"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { toErrorMessage } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { OperationStatus, PracticeStatus } from "@/lib/api/statuses";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const defaultCriteria = [
  { id: "surface", label: "Поверхность подготовлена по технологии", required: true },
  { id: "quality", label: "Нет складок, пузырей и повреждений", required: true },
  { id: "edges", label: "Кромки и подвороты выполнены аккуратно", required: true },
];

export function PracticeAssignmentClient({ employee }) {
  const router = useRouter();
  const { user, isReady } = useAuth();
  const [title, setTitle] = useState("Оклейка элемента автомобиля");
  const [kitCode, setKitCode] = useState("K2.1");
  const [dueAt, setDueAt] = useState("");
  const [criteriaVersion, setCriteriaVersion] = useState("K2.1-v1");
  const [operation, setOperation] = useState({ status: OperationStatus.IDLE, message: "", taskId: "" });
  const isPending = operation.status === OperationStatus.PENDING;
  const hasOpenPractice = [PracticeStatus.ASSIGNED, PracticeStatus.IN_PROGRESS, PracticeStatus.AWAITING_REVIEW].includes(employee.practice.status);
  const accessBlocked = Boolean(employee.access?.blocked || employee.practice.operationsBlocked);
  const canAssign = user?.role === "master"
    || (user?.role === "employee" && user.isMentor && user.menteeIds?.includes(employee.id));

  async function assign(event) {
    event.preventDefault();
    if (isPending || hasOpenPractice) return;
    setOperation({ status: OperationStatus.PENDING, message: "", taskId: "" });
    try {
      const response = await developmentRepository.assignPracticalTask(employee.id, {
        title: title.trim(),
        kitCode: kitCode.trim(),
        dueAt: new Date(dueAt).toISOString(),
        criteriaVersion: criteriaVersion.trim(),
        criteria: defaultCriteria,
        expectedVersion: employee.version ?? 1,
      }, user);
      setOperation({
        status: OperationStatus.COMPLETED,
        message: "Практическое задание назначено сотруднику.",
        taskId: response.data.entityId,
      });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, message: toErrorMessage(error), taskId: "" });
    }
  }

  if (!isReady || !canAssign) return null;

  return (
    <section className="panel practice-assignment">
      <div className="section-heading">
        <div><span className="eyebrow">Новое задание</span><h2>Практическое задание</h2></div>
        <span className="muted-count">{defaultCriteria.length} критерия</span>
      </div>
      {accessBlocked ? (
        <div className="empty-inline">
          <strong>Практика заблокирована HR</strong>
          <span>{employee.access?.reason || "Измените кадровый статус сотрудника, чтобы продолжить."}</span>
        </div>
      ) : hasOpenPractice ? (
        <div className="empty-inline">
          <strong>{employee.practice.statusLabel}</strong>
          <span>Новое задание станет доступно после закрытия текущей попытки.</span>
        </div>
      ) : (
        <form className="assignment-form" onSubmit={assign}>
          <div className="progression-fields">
            <label><span>Название</span><input required value={title} onChange={(event) => setTitle(event.target.value)} /></label>
            <label><span>Комплект</span><input required value={kitCode} onChange={(event) => setKitCode(event.target.value)} /></label>
            <label><span>Срок выполнения</span><input required type="datetime-local" value={dueAt} onChange={(event) => setDueAt(event.target.value)} /></label>
          </div>
          <div className="assignment-criteria">
            {defaultCriteria.map((criterion) => <span key={criterion.id}><Icon name="check" size={14} />{criterion.label}</span>)}
          </div>
          <button className="button button-secondary" type="submit" disabled={isPending}>
            {isPending ? "Назначаем…" : "Назначить практику"}
          </button>
        </form>
      )}
      {operation.status === OperationStatus.FAILED && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div>}
      {operation.status === OperationStatus.COMPLETED && (
        <div className="form-notice notice-success" role="status">
          <Icon name="check" size={19} />
          <span>{operation.message} <Link href={`/practice/${operation.taskId}`}>Открыть задание</Link>.</span>
        </div>
      )}
    </section>
  );
}
