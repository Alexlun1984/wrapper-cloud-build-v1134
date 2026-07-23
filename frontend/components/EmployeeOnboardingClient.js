"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";

const initialForm = {
  id: "",
  displayName: "",
  branchId: "MSQ-01",
  employmentStatus: "стажёр",
  jobTitle: "оклейщик",
  initialCoefficient: "0",
  planId: "WRAPPER-BASE",
  planTitle: "Базовая программа развития оклейщика",
  stageTitle: "Организационный онбординг",
  plannedEndDate: "",
  position: "1",
  total: "5",
};

export function EmployeeOnboardingClient() {
  const router = useRouter();
  const [form, setForm] = useState(initialForm);
  const [state, setState] = useState({ status: "idle", error: "", employeeId: "" });

  function update(name, value) {
    setForm((current) => ({ ...current, [name]: value }));
  }

  async function submit(event) {
    event.preventDefault();
    if (state.status === "pending") return;
    setState({ status: "pending", error: "", employeeId: "" });
    try {
      const employee = await developmentRepository.createEmployee({
        id: form.id.trim().toUpperCase(),
        displayName: form.displayName.trim(),
        branchId: form.branchId.trim(),
        employmentStatus: form.employmentStatus.trim(),
        jobTitle: form.jobTitle.trim(),
        initialCoefficient: Number(form.initialCoefficient),
      });
      const employeeId = employee.data.entityId;
      await developmentRepository.assignDevelopmentPlan(employeeId, {
        planId: form.planId.trim(),
        planTitle: form.planTitle.trim(),
        stageTitle: form.stageTitle.trim(),
        plannedEndDate: form.plannedEndDate,
        position: Number(form.position),
        total: Number(form.total),
        expectedVersion: employee.data.version,
      });
      setState({ status: "completed", error: "", employeeId });
      router.refresh();
    } catch (error) {
      setState({ status: "failed", error: toErrorMessage(error), employeeId: "" });
    }
  }

  return (
    <form className="panel onboarding-form" onSubmit={submit}>
      <section>
        <div className="section-heading">
          <div><span className="eyebrow">Шаг 1</span><h2>Карточка сотрудника</h2></div>
          <span className="required-note">* обязательные поля</span>
        </div>
        <div className="form-grid">
          <Field label="ID сотрудника *" hint="Например, EMP-2026-011">
            <input required pattern="[A-Z0-9_-]{3,32}" value={form.id} onChange={(event) => update("id", event.target.value.toUpperCase())} />
          </Field>
          <Field label="Отображаемое имя *">
            <input required value={form.displayName} onChange={(event) => update("displayName", event.target.value)} />
          </Field>
          <Field label="Филиал *">
            <input required value={form.branchId} onChange={(event) => update("branchId", event.target.value)} />
          </Field>
          <Field label="Статус *">
            <select value={form.employmentStatus} onChange={(event) => update("employmentStatus", event.target.value)}>
              <option value="кандидат">Кандидат</option>
              <option value="студент">Студент</option>
              <option value="стажёр">Стажёр</option>
              <option value="сотрудник">Сотрудник</option>
            </select>
          </Field>
          <Field label="Должность *">
            <input required value={form.jobTitle} onChange={(event) => update("jobTitle", event.target.value)} />
          </Field>
          <Field label="Начальный коэффициент *" hint="От 0 до 10">
            <input required type="number" min="0" max="10" step="0.01" value={form.initialCoefficient} onChange={(event) => update("initialCoefficient", event.target.value)} />
          </Field>
        </div>
      </section>

      <section>
        <div className="section-heading">
          <div><span className="eyebrow">Шаг 2</span><h2>Программа и первый этап</h2></div>
        </div>
        <div className="form-grid">
          <Field label="Код программы *">
            <input required value={form.planId} onChange={(event) => update("planId", event.target.value)} />
          </Field>
          <Field label="Название программы *">
            <input required value={form.planTitle} onChange={(event) => update("planTitle", event.target.value)} />
          </Field>
          <Field label="Название этапа *">
            <input required value={form.stageTitle} onChange={(event) => update("stageTitle", event.target.value)} />
          </Field>
          <Field label="Плановая дата *" hint="Просроченная дата сразу создаст сигнал риска">
            <input required type="date" value={form.plannedEndDate} onChange={(event) => update("plannedEndDate", event.target.value)} />
          </Field>
          <Field label="Номер этапа *">
            <input required type="number" min="1" value={form.position} onChange={(event) => update("position", event.target.value)} />
          </Field>
          <Field label="Всего этапов *">
            <input required type="number" min="1" value={form.total} onChange={(event) => update("total", event.target.value)} />
          </Field>
        </div>
      </section>

      {state.status === "failed" && <div className="form-notice notice-error" role="alert">{state.error}</div>}
      {state.status === "completed" && (
        <div className="form-notice notice-success" role="status">
          Карточка и этап сохранены. <Link href={`/hr/${state.employeeId}`}>Открыть сотрудника</Link>
        </div>
      )}
      <div className="onboarding-actions">
        <Link className="button button-secondary" href="/hr">Отмена</Link>
        <button className="button button-primary" type="submit" disabled={state.status === "pending"}>
          {state.status === "pending" ? "Сохранение…" : "Создать и назначить этап"}
        </button>
      </div>
    </form>
  );
}

function Field({ label, hint, children }) {
  return (
    <label className="onboarding-field">
      <span>{label}</span>
      {children}
      {hint && <small>{hint}</small>}
    </label>
  );
}
