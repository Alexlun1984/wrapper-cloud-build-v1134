"use client";

import { useRouter } from "next/navigation";
import { useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { employeeProfileReferences, OperationStatus } from "@/lib/api/statuses";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";

const hrActor = { id: "HR-01", role: "hr", displayName: "HR-01" };

function fallbackName(employee) {
  const parts = String(employee.displayName ?? "").trim().split(/\s+/);
  return {
    lastName: employee.lastName ?? parts[0] ?? "",
    firstName: employee.firstName ?? parts.slice(1).join(" ") ?? "",
    patronymic: employee.patronymic ?? "",
  };
}

export function EmployeeProfileEditor({ employee }) {
  const router = useRouter();
  const names = useMemo(() => fallbackName(employee), [employee]);
  const [form, setForm] = useState({
    ...names,
    branchId: employee.branchId ?? "MSQ-01",
    employmentStatus: employee.employmentStatus ?? "active",
    jobTitle: employee.jobTitle ?? "wrapper",
    reason: "",
  });
  const [version, setVersion] = useState(employee.version ?? 1);
  const [operation, setOperation] = useState({ status: OperationStatus.IDLE, message: "" });
  const pending = operation.status === OperationStatus.PENDING;
  const branch = employeeProfileReferences.branches.find((item) => item.id === form.branchId);
  const blocked = ["suspended", "dismissed"].includes(form.employmentStatus);

  function update(field, value) {
    setForm((current) => ({ ...current, [field]: value }));
  }

  async function submit(event) {
    event.preventDefault();
    if (pending) return;
    setOperation({ status: OperationStatus.PENDING, message: "" });
    try {
      const response = await developmentRepository.updateEmployeeProfile(employee.id, {
        lastName: form.lastName.trim(),
        firstName: form.firstName.trim(),
        patronymic: form.patronymic.trim(),
        branchId: form.branchId,
        employmentStatus: form.employmentStatus,
        jobTitle: form.jobTitle,
        reason: form.reason.trim(),
        expectedVersion: version,
      }, hrActor);
      setVersion(response.data.version);
      setForm((current) => ({ ...current, reason: "" }));
      setOperation({
        status: OperationStatus.COMPLETED,
        message: response.data.accessBlocked
          ? "Анкета сохранена. Вход, практика и обучение сотрудника заблокированы."
          : "Анкета сохранена, изменение записано в аудит.",
      });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, message: toErrorMessage(error) });
    }
  }

  return (
    <section className="panel employee-profile-editor">
      <div className="section-heading">
        <div><span className="eyebrow">Доступно только HR</span><h2>Редактирование анкеты</h2></div>
        <span className="muted-count">версия {version}</span>
      </div>
      <form onSubmit={submit}>
        <div className="employee-profile-fields">
          <label><span>Фамилия</span><input required maxLength="100" value={form.lastName} onChange={(event) => update("lastName", event.target.value)} /></label>
          <label><span>Имя</span><input required maxLength="100" value={form.firstName} onChange={(event) => update("firstName", event.target.value)} /></label>
          <label><span>Отчество</span><input maxLength="100" value={form.patronymic} onChange={(event) => update("patronymic", event.target.value)} /></label>
          <label>
            <span>Филиал</span>
            <select value={form.branchId} onChange={(event) => update("branchId", event.target.value)}>
              {employeeProfileReferences.branches.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}
            </select>
          </label>
          <label>
            <span>Статус</span>
            <select value={form.employmentStatus} onChange={(event) => update("employmentStatus", event.target.value)}>
              {employeeProfileReferences.statuses.map((item) => <option key={item.code} value={item.code}>{item.title}</option>)}
            </select>
          </label>
          <label>
            <span>Должность</span>
            <select value={form.jobTitle} onChange={(event) => update("jobTitle", event.target.value)}>
              {employeeProfileReferences.jobTitles.map((item) => <option key={item.code} value={item.code}>{item.title}</option>)}
            </select>
          </label>
        </div>
        <div className="employee-profile-impact">
          <span><Icon name="check" size={16} /> Команда: <strong>{branch?.teamId}</strong></span>
          <span><Icon name="check" size={16} /> Мастер: <strong>{branch?.masterName}</strong></span>
          {blocked && <span className="profile-impact-warning"><Icon name="alert" size={16} /> Будут заблокированы вход, практика и обучение.</span>}
        </div>
        <label className="progression-comment">
          <span>Основание изменения</span>
          <textarea required minLength="10" maxLength="1000" rows="3" value={form.reason} onChange={(event) => update("reason", event.target.value)} placeholder="Не менее 10 символов; основание попадёт в аудит" />
        </label>
        <div className="employee-profile-actions">
          <button className="button button-primary" type="submit" disabled={pending}>{pending ? "Сохранение…" : "Сохранить анкету"}</button>
          <small>Предыдущие значения ФИО доступны HR в аудите 1 год.</small>
        </div>
      </form>
      {operation.status === OperationStatus.FAILED && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div>}
      {operation.status === OperationStatus.COMPLETED && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>}
    </section>
  );
}
