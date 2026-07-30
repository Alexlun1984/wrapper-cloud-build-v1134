"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { employeeProfileReferences } from "@/lib/api/statuses";

const initialForm = {
  id: "",
  displayName: "",
  branchId: "MSQ-01",
  employmentStatus: "probation",
  jobTitle: "wrapper",
  initialCoefficient: "0",
  planId: "WRAPPER-BASE",
  planTitle: "Базовая программа развития оклейщика",
  stageId: "STAGE-ONBOARDING",
  stageTitle: "Организационный онбординг",
  plannedEndDate: "",
  position: "1",
  total: "5",
};

export function EmployeeOnboardingClient({ stages = [] }) {
  const router = useRouter();
  const [form, setForm] = useState(initialForm);
  const [branches, setBranches] = useState(employeeProfileReferences.branches);
  const [state, setState] = useState({ status: "idle", error: "", employeeId: "" });

  useEffect(() => {
    let active = true;
    developmentRepository.getOrgReferences().then((response) => {
      if (!active || !response.data?.branches?.length) return;
      setBranches(response.data.branches);
      setForm((current) => (
        response.data.branches.some((item) => item.id === current.branchId)
          ? current
          : { ...current, branchId: response.data.branches[0].id }
      ));
    }).catch(() => {});
    return () => { active = false; };
  }, []);

  function update(name, value) {
    setForm((current) => ({ ...current, [name]: value }));
  }

  async function submit(event) {
    event.preventDefault();
    if (state.status === "pending") return;
    setState({ status: "pending", error: "", employeeId: "" });
    try {
      const employee = await developmentRepository.createEmployee({
        id: `EMP-${Date.now().toString().slice(-10)}`,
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
        stageId: form.stageId,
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
        </div>
        <div className="form-grid">
          <Field label="Имя сотрудника">
            <input required value={form.displayName} onChange={(event) => update("displayName", event.target.value)} />
          </Field>
          <Field label="Филиал">
            <select value={form.branchId} onChange={(event) => update("branchId", event.target.value)}>
              {branches.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}
            </select>
          </Field>
          <Field label="Статус">
            <select value={form.employmentStatus} onChange={(event) => update("employmentStatus", event.target.value)}>
              {employeeProfileReferences.statuses.map((item) => <option key={item.code} value={item.code}>{item.title}</option>)}
            </select>
          </Field>
          <Field label="Должность">
            <select value={form.jobTitle} onChange={(event) => update("jobTitle", event.target.value)}>
              {employeeProfileReferences.jobTitles.map((item) => <option key={item.code} value={item.code}>{item.title}</option>)}
            </select>
          </Field>
          <Field label="Начальный коэффициент" hint="От 0 до 1,2">
            <input required type="number" min="0" max="1.2" step="0.01" value={form.initialCoefficient} onChange={(event) => update("initialCoefficient", event.target.value)} />
          </Field>
        </div>
      </section>

      <section>
        <div className="section-heading">
          <div><span className="eyebrow">Шаг 2</span><h2>Программа и первый этап</h2></div>
        </div>
        <div className="form-grid">
          <Field label="Программа развития">
            <input required value={form.planTitle} onChange={(event) => update("planTitle", event.target.value)} />
          </Field>
          <Field label="Первый этап">
            <select
              required
              value={form.stageId}
              onChange={(event) => {
                const stage = stages.find((item) => item.id === event.target.value);
                setForm((current) => ({
                  ...current,
                  stageId: event.target.value,
                  stageTitle: stage?.title ?? "",
                  position: String(stage?.position ?? current.position),
                  total: String(stages.length || current.total),
                }));
              }}
            >
              {stages.map((stage) => <option key={stage.id} value={stage.id}>{stage.position}. {stage.title}</option>)}
            </select>
          </Field>
          <Field label="Завершить до" hint="Если дата уже прошла, сотрудник попадёт в зону риска">
            <input required type="date" value={form.plannedEndDate} onChange={(event) => update("plannedEndDate", event.target.value)} />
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
          {state.status === "pending" ? "Добавляем…" : "Добавить сотрудника"}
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
