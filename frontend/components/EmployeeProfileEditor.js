"use client";

import { useRouter } from "next/navigation";
import { useEffect, useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { employeeProfileReferences, OperationStatus } from "@/lib/api/statuses";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";
import { useAuth } from "./AuthProvider";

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
  const { user } = useAuth();
  const editorActor = {
    id: user?.id || "HR-01",
    role: user?.role || "hr",
    displayName: user?.displayName || "HR",
  };
  const names = useMemo(() => fallbackName(employee), [employee]);
  const defaultBranch = employee.branchId ?? "MSQ-01";
  const defaultTeam = employee.teamId
    ?? employeeProfileReferences.branches.find((item) => item.id === defaultBranch)?.teamId
    ?? "TEAM-PRODUCTION";
  const [form, setForm] = useState({
    ...names,
    branchId: defaultBranch,
    teamId: defaultTeam,
    employmentStatus: employee.employmentStatus ?? "active",
    jobTitle: employee.jobTitle ?? "wrapper",
    managerComment: employee.managerComment ?? "",
    expertAssessment: employee.expertAssessment ?? "",
    workQualities: employee.workQualities ?? "",
    plannedEndDate: employee.stage?.plannedEndDate?.slice?.(0, 10) ?? "",
    hrDevelopmentComment: employee.hrDevelopmentComment ?? "",
    reason: "",
  });
  const [teams, setTeams] = useState([]);
  const [branches, setBranches] = useState(employeeProfileReferences.branches);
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
    developmentRepository.getOrgReferences().then((response) => {
      if (active && response.data?.branches?.length) setBranches(response.data.branches);
    }).catch(() => {});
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
        managerComment: form.managerComment.trim(),
        expertAssessment: form.expertAssessment.trim(),
        workQualities: form.workQualities.trim(),
        plannedEndDate: form.plannedEndDate,
        hrDevelopmentComment: form.hrDevelopmentComment.trim(),
        comments: employee.comments ?? "",
        reason: form.reason.trim(),
        expectedVersion: version,
      }, editorActor);
      setVersion(response.data.version);
      setForm((current) => ({ ...current, reason: "" }));
      setOperation({
        status: OperationStatus.COMPLETED,
        message: response.data.accessBlocked
          ? "Анкета сохранена. Вход, практика и обучение сотрудника заблокированы."
          : "Анкета сохранена, сотрудник закреплён за наставником команды.",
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
      }, editorActor);
      setVersion(response.data.version);
      setArchived(true);
      setDeleteReason("");
      setOperation({
        status: OperationStatus.COMPLETED,
        message: "Сотрудник удалён из активного списка.",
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
        </div>
        <p>Сотрудник скрыт из основного списка. Новые назначения, изменения анкеты и практика недоступны.</p>
        {operation.status === OperationStatus.COMPLETED && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>}
      </section>
    );
  }

  return (
    <details className="panel employee-profile-editor">
      <summary className="employee-profile-editor-summary">
        <span><span className="eyebrow">Личная карточка</span><strong>Оценка и данные сотрудника</strong></span>
        <span className="employee-profile-editor-summary-action">Редактировать</span>
      </summary>
      <form onSubmit={submit}>
        <div className="employee-profile-fields">
          <label><span>Фамилия</span><input required maxLength="100" value={form.lastName} onChange={(event) => update("lastName", event.target.value)} /></label>
          <label><span>Имя</span><input required maxLength="100" value={form.firstName} onChange={(event) => update("firstName", event.target.value)} /></label>
          <label><span>Отчество</span><input maxLength="100" value={form.patronymic} onChange={(event) => update("patronymic", event.target.value)} /></label>
          <label>
            <span>Филиал</span>
            <select value={form.branchId} onChange={(event) => update("branchId", event.target.value)}>
              {branches.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}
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
        <div className="employee-review-fields">
          <label>
            <span>Комментарий руководителя</span>
            <textarea maxLength="3000" rows="4" value={form.managerComment} onChange={(event) => update("managerComment", event.target.value)} placeholder="Наблюдения руководителя, сильные стороны и зоны внимания" />
          </label>
          <label>
            <span>Экспертная оценка</span>
            <textarea maxLength="3000" rows="4" value={form.expertAssessment} onChange={(event) => update("expertAssessment", event.target.value)} placeholder="Оценка уровня навыков и качества выполнения работ" />
          </label>
          <label className="employee-review-wide">
            <span>Рабочие качества</span>
            <textarea maxLength="3000" rows="3" value={form.workQualities} onChange={(event) => update("workQualities", event.target.value)} placeholder="Ответственность, скорость, аккуратность, командная работа" />
          </label>
        </div>
        <div className="employee-development-editor">
          <div className="section-heading">
            <div><span className="eyebrow">План развития</span><h2>Сроки и комментарий HR</h2></div>
          </div>
          <label>
            <span>Срок выполнения</span>
            <input type="date" value={form.plannedEndDate} onChange={(event) => update("plannedEndDate", event.target.value)} />
          </label>
          <label className="employee-review-wide">
            <span>Комментарий HR</span>
            <textarea maxLength="3000" rows="3" value={form.hrDevelopmentComment} onChange={(event) => update("hrDevelopmentComment", event.target.value)} placeholder="Контрольные точки, договорённости и ожидаемый результат" />
          </label>
        </div>
        <div className="employee-profile-impact">
          <span><Icon name="check" size={16} /> Команда: <strong>{selectedTeam?.title ?? "не назначена"}</strong></span>
          <span><Icon name="check" size={16} /> Наставник: <strong>{selectedTeam?.master?.displayName ?? "не назначен"}</strong></span>
          {blocked && <span className="profile-impact-warning"><Icon name="alert" size={16} /> Будут заблокированы вход, практика и обучение.</span>}
        </div>
        <label className="progression-comment">
          <span>Причина изменения</span>
          <textarea required minLength="10" maxLength="1000" rows="3" value={form.reason} onChange={(event) => update("reason", event.target.value)} placeholder="Коротко объясните, что изменилось" />
        </label>
        <div className="employee-profile-actions">
          <button className="button button-primary" type="submit" disabled={pending || !selectedTeam}>{pending ? "Сохраняем…" : "Сохранить анкету"}</button>
          <small>Назначение в команду закрепляет сотрудника за её наставником.</small>
        </div>
      </form>

      <div className="employee-delete-panel">
        <div className="section-heading">
          <div><span className="eyebrow">Удаление из списка</span><h2>Удалить сотрудника</h2></div>
        </div>
        <p className="employee-delete-hint">Карточка исчезнет из активного списка. При необходимости её можно будет найти в архиве.</p>
        <label className="progression-comment">
          <span>Причина удаления</span>
          <textarea minLength="10" maxLength="1000" rows="2" value={deleteReason} onChange={(event) => setDeleteReason(event.target.value)} placeholder="Почему сотрудника нужно убрать из списка" />
        </label>
        <button className="button button-ghost" type="button" disabled={pending || deleteReason.trim().length < 10} onClick={removeEmployee}>
          {pending ? "Удаление…" : "Удалить сотрудника"}
        </button>
      </div>

      {operation.status === OperationStatus.FAILED && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div>}
      {operation.status === OperationStatus.COMPLETED && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>}
    </details>
  );
}
