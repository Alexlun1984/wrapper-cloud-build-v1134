"use client";

import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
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
  const defaultBranch = employee.branchId ?? "MSQ-01";
  const defaultTeam = employee.teamId
    ?? employeeProfileReferences.branches.find((item) => item.id === defaultBranch)?.teamId
    ?? "TEAM-MSQ-01";
  const [form, setForm] = useState({
    ...names,
    branchId: defaultBranch,
    teamId: defaultTeam,
    employmentStatus: employee.employmentStatus ?? "active",
    jobTitle: employee.jobTitle ?? "wrapper",
    reason: "",
  });
  const [teams, setTeams] = useState([]);
  const [deleteReason, setDeleteReason] = useState("");
  const [version, setVersion] = useState(employee.version ?? 1);
  const [archived, setArchived] = useState(Boolean(employee.archived));
  const [operation, setOperation] = useState({ status: OperationStatus.IDLE, message: "" });
  const pending = operation.status === OperationStatus.PENDING;
  const blocked = ["suspended", "dismissed"].includes(form.employmentStatus);
  const teamsForBranch = teams.filter((team) => team.branchId === form.branchId && team.status !== "archived");
  const selectedTeam = teamsForBranch.find((team) => team.id === form.teamId) ?? teamsForBranch[0];

  useEffect(() => {
    let active = true;
    developmentRepository.getTeams().then((response) => {
      if (active) setTeams(response.data.items);
    }).catch(() => {
      if (active) setTeams([]);
    });
    return () => { active = false; };
  }, []);

  useEffect(() => {
    if (!teamsForBranch.length) return;
    if (!teamsForBranch.some((team) => team.id === form.teamId)) {
      setForm((current) => ({ ...current, teamId: teamsForBranch[0].id }));
    }
  }, [form.branchId, form.teamId, teamsForBranch]);

  function update(field, value) {
    setForm((current) => ({ ...current, [field]: value }));
  }

  async function submit(event) {
    event.preventDefault();
    if (pending || archived) return;
    setOperation({ status: OperationStatus.PENDING, message: "" });
    try {
      const response = await developmentRepository.updateEmployeeProfile(employee.id, {
        lastName: form.lastName.trim(),
        firstName: form.firstName.trim(),
        patronymic: form.patronymic.trim(),
        branchId: form.branchId,
        teamId: selectedTeam?.id ?? form.teamId,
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
          : "Анкета сохранена, сотрудник закреплён за мастером команды.",
      });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, message: toErrorMessage(error) });
    }
  }

  async function removeEmployee() {
    if (pending || archived) return;
    setOperation({ status: OperationStatus.PENDING, message: "" });
    try {
      const response = await developmentRepository.deleteEmployee(employee.id, {
        reason: deleteReason.trim(),
        expectedVersion: version,
      }, hrActor);
      setVersion(response.data.version);
      setArchived(true);
      setDeleteReason("");
      setOperation({
        status: OperationStatus.COMPLETED,
        message: "Сотрудник удалён из активного списка. История и аудит сохранены.",
      });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, message: toErrorMessage(error) });
    }
  }

  if (archived) {
    return (
      <section className="panel employee-profile-editor employee-profile-archived">
        <div className="section-heading">
          <div><span className="eyebrow">Удалено</span><h2>Карточка в архиве</h2></div>
          <span className="muted-count">версия {version}</span>
        </div>
        <p>Сотрудник скрыт из основного списка HR. Новые назначения, правки анкеты и практика недоступны. История сохранена.</p>
        {operation.status === OperationStatus.COMPLETED && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>}
      </section>
    );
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
            <span>Команда</span>
            <select required value={selectedTeam?.id ?? form.teamId} onChange={(event) => update("teamId", event.target.value)}>
              {teamsForBranch.map((team) => <option key={team.id} value={team.id}>{team.title}</option>)}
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
          <span><Icon name="check" size={16} /> Команда: <strong>{selectedTeam?.title ?? form.teamId}</strong></span>
          <span><Icon name="check" size={16} /> Мастер: <strong>{selectedTeam?.master?.displayName ?? selectedTeam?.masterId ?? "—"}</strong></span>
          {blocked && <span className="profile-impact-warning"><Icon name="alert" size={16} /> Будут заблокированы вход, практика и обучение.</span>}
        </div>
        <label className="progression-comment">
          <span>Основание изменения</span>
          <textarea required minLength="10" maxLength="1000" rows="3" value={form.reason} onChange={(event) => update("reason", event.target.value)} placeholder="Не менее 10 символов; основание попадёт в аудит" />
        </label>
        <div className="employee-profile-actions">
          <button className="button button-primary" type="submit" disabled={pending || !selectedTeam}>{pending ? "Сохранение…" : "Сохранить анкету"}</button>
          <small>Назначение в команду закрепляет сотрудника за её мастером.</small>
        </div>
      </form>

      <div className="employee-delete-panel">
        <div className="section-heading">
          <div><span className="eyebrow">Delete</span><h2>Удаление сотрудника</h2></div>
        </div>
        <p className="employee-delete-hint">Карточка исчезнет из активного списка, но история и аудит останутся. Жёсткое удаление данных не выполняется.</p>
        <label className="progression-comment">
          <span>Основание удаления</span>
          <textarea minLength="10" maxLength="1000" rows="2" value={deleteReason} onChange={(event) => setDeleteReason(event.target.value)} placeholder="Не менее 10 символов; основание попадёт в аудит" />
        </label>
        <button className="button button-ghost" type="button" disabled={pending || deleteReason.trim().length < 10} onClick={removeEmployee}>
          {pending ? "Удаление…" : "Удалить сотрудника"}
        </button>
      </div>

      {operation.status === OperationStatus.FAILED && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div>}
      {operation.status === OperationStatus.COMPLETED && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>}
    </section>
  );
}
