"use client";

import { useEffect, useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { employeeProfileReferences } from "@/lib/api/statuses";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";

const emptyCreate = { id: "", title: "", branchId: "MSQ-01", masterId: "MASTER-01", reason: "" };

function profilePatch(employee, overrides, reason) {
  return {
    lastName: employee.lastName ?? employee.displayName ?? employee.id,
    firstName: employee.firstName ?? "-",
    patronymic: employee.patronymic ?? "",
    branchId: overrides.branchId ?? employee.branchId,
    teamId: overrides.teamId ?? employee.teamId,
    employmentStatus: employee.employmentStatus ?? "active",
    jobTitle: employee.jobTitle ?? "wrapper",
    reason,
    expectedVersion: employee.version,
  };
}

function fallbackTeamId(teams, fromTeamId, branchId) {
  const sameBranch = teams.find((team) => team.id !== fromTeamId && team.branchId === branchId && team.status === "active");
  if (sameBranch) return sameBranch.id;
  const anyOther = teams.find((team) => team.id !== fromTeamId && team.status === "active");
  return anyOther?.id ?? "";
}

function matchesEmployeeQuery(employee, query) {
  if (!query) return true;
  const haystack = [
    employee.id,
    employee.displayName,
    employee.lastName,
    employee.firstName,
    employee.patronymic,
    employee.jobTitleLabel,
    employee.jobTitle,
    employee.teamId,
  ].filter(Boolean).join(" ").toLowerCase();
  return haystack.includes(query);
}

export function TeamCatalogClient({ initialTeams, initialEmployees }) {
  const [teams, setTeams] = useState(initialTeams);
  const [employees, setEmployees] = useState(initialEmployees);
  const [includeArchived, setIncludeArchived] = useState(false);
  const [create, setCreate] = useState(emptyCreate);
  const [editingId, setEditingId] = useState("");
  const [edit, setEdit] = useState(null);
  const [expandedRosters, setExpandedRosters] = useState({});
  const [pickerOpen, setPickerOpen] = useState(false);
  const [pickerQuery, setPickerQuery] = useState("");
  const [archiveReason, setArchiveReason] = useState({});
  const [state, setState] = useState({ pending: "", message: "", error: "" });

  const membersByTeam = useMemo(() => {
    /** @type {Record<string, typeof employees>} */
    const map = {};
    for (const employee of employees) {
      if (employee.archived || !employee.teamId) continue;
      if (!map[employee.teamId]) map[employee.teamId] = [];
      map[employee.teamId].push(employee);
    }
    for (const list of Object.values(map)) {
      list.sort((a, b) => String(a.displayName).localeCompare(String(b.displayName), "ru"));
    }
    return map;
  }, [employees]);

  const pickerCandidates = useMemo(() => {
    if (!edit || !editingId) return [];
    const selected = new Set(edit.memberIds);
    const query = pickerQuery.trim().toLowerCase();
    return employees
      .filter((employee) => {
        if (employee.archived) return false;
        if (selected.has(employee.id)) return false;
        if (employee.branchId !== edit.branchId) return false;
        return matchesEmployeeQuery(employee, query);
      })
      .sort((a, b) => String(a.displayName).localeCompare(String(b.displayName), "ru"));
  }, [edit, editingId, employees, pickerQuery]);

  useEffect(() => {
    if (!pickerOpen) return undefined;
    function onKeyDown(event) {
      if (event.key === "Escape") {
        setPickerOpen(false);
        setPickerQuery("");
      }
    }
    window.addEventListener("keydown", onKeyDown);
    return () => window.removeEventListener("keydown", onKeyDown);
  }, [pickerOpen]);

  async function reload(showArchived = includeArchived) {
    const [teamsResponse, employeesResponse] = await Promise.all([
      developmentRepository.getTeams({ includeArchived: showArchived }),
      developmentRepository.getEmployees({ scope: "all" }),
    ]);
    setTeams(teamsResponse.data.items);
    setEmployees(employeesResponse.data.items);
  }

  async function toggleArchived(event) {
    const checked = event.target.checked;
    setIncludeArchived(checked);
    setState({ pending: "reload", message: "", error: "" });
    try {
      await reload(checked);
      setState({ pending: "", message: "", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  function toggleRoster(teamId) {
    setExpandedRosters((current) => ({ ...current, [teamId]: !current[teamId] }));
  }

  function openPicker() {
    setPickerQuery("");
    setPickerOpen(true);
  }

  function closePicker() {
    setPickerOpen(false);
    setPickerQuery("");
  }

  async function createTeam(event) {
    event.preventDefault();
    setState({ pending: "create", message: "", error: "" });
    try {
      await developmentRepository.createTeam({
        id: create.id.trim().toUpperCase(),
        title: create.title.trim(),
        branchId: create.branchId,
        masterId: create.masterId,
        reason: create.reason.trim(),
      });
      setCreate(emptyCreate);
      await reload();
      setState({ pending: "", message: "Команда создана и записана в аудит.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  function beginEdit(team) {
    const memberIds = (membersByTeam[team.id] ?? []).map((item) => item.id);
    setEditingId(team.id);
    setEdit({
      title: team.title,
      branchId: team.branchId,
      masterId: team.masterId,
      status: team.status,
      reason: "",
      expectedVersion: team.version,
      memberIds,
    });
    setExpandedRosters((current) => ({ ...current, [team.id]: true }));
    closePicker();
    setState({ pending: "", message: "", error: "" });
  }

  function addMember(employeeId) {
    if (!employeeId || !edit) return;
    if (edit.memberIds.includes(employeeId)) return;
    setEdit({ ...edit, memberIds: [...edit.memberIds, employeeId] });
    closePicker();
  }

  function removeMember(employeeId) {
    if (!edit) return;
    setEdit({ ...edit, memberIds: edit.memberIds.filter((id) => id !== employeeId) });
  }

  async function saveEdit(event) {
    event.preventDefault();
    const team = teams.find((item) => item.id === editingId);
    if (!team || !edit) return;
    setState({ pending: editingId, message: "", error: "" });
    try {
      const previousMemberIds = (membersByTeam[team.id] ?? []).map((item) => item.id);
      const nextMemberIds = edit.memberIds;
      const toAdd = nextMemberIds.filter((id) => !previousMemberIds.includes(id));
      const toRemove = previousMemberIds.filter((id) => !nextMemberIds.includes(id));
      const masterChanged = edit.masterId !== team.masterId;
      const branchChanged = edit.branchId !== team.branchId;
      const teamFieldsChanged = edit.title.trim() !== team.title
        || branchChanged
        || masterChanged
        || edit.status !== team.status;

      if (!teamFieldsChanged && toAdd.length === 0 && toRemove.length === 0) {
        throw new Error("Нет изменений для сохранения.");
      }
      if (toRemove.length > 0) {
        const fallbackId = fallbackTeamId(teams, team.id, edit.branchId);
        if (!fallbackId) {
          throw new Error("Некуда перевести сотрудников: создайте другую активную команду.");
        }
      }

      if (teamFieldsChanged) {
        await developmentRepository.updateTeam(editingId, {
          title: edit.title.trim(),
          branchId: edit.branchId,
          masterId: edit.masterId,
          status: edit.status,
          reason: edit.reason.trim(),
          expectedVersion: edit.expectedVersion,
        });
      }

      const employeesResponse = await developmentRepository.getEmployees({ scope: "all" });
      /** @type {Map<string, any>} */
      const byId = new Map(employeesResponse.data.items.map((item) => [item.id, item]));
      const reason = edit.reason.trim();

      for (const employeeId of toAdd) {
        const employee = byId.get(employeeId);
        if (!employee) continue;
        const result = await developmentRepository.updateEmployeeProfile(employeeId, profilePatch(employee, {
          branchId: edit.branchId,
          teamId: editingId,
        }, reason));
        byId.set(employeeId, { ...employee, version: result.data.version, teamId: editingId, branchId: edit.branchId });
      }

      for (const employeeId of toRemove) {
        const employee = byId.get(employeeId);
        if (!employee) continue;
        const fallbackId = fallbackTeamId(teams, team.id, edit.branchId);
        const fallback = teams.find((item) => item.id === fallbackId);
        const result = await developmentRepository.updateEmployeeProfile(employeeId, profilePatch(employee, {
          branchId: fallback?.branchId ?? employee.branchId,
          teamId: fallbackId,
        }, reason));
        byId.set(employeeId, { ...employee, version: result.data.version, teamId: fallbackId });
      }

      if (masterChanged || branchChanged) {
        for (const employeeId of nextMemberIds) {
          if (toAdd.includes(employeeId)) continue;
          const employee = byId.get(employeeId);
          if (!employee) continue;
          const needsSync = employee.teamId !== editingId
            || employee.branchId !== edit.branchId
            || employee.assignedMaster?.id !== edit.masterId;
          if (!needsSync) continue;
          await developmentRepository.updateEmployeeProfile(employeeId, profilePatch(employee, {
            branchId: edit.branchId,
            teamId: editingId,
          }, reason));
        }
      }

      setEditingId("");
      setEdit(null);
      closePicker();
      await reload();
      setState({ pending: "", message: "Команда, мастер и состав сохранены.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function archive(team) {
    setState({ pending: `archive-${team.id}`, message: "", error: "" });
    try {
      await developmentRepository.archiveTeam(team.id, {
        reason: String(archiveReason[team.id] ?? "").trim(),
        expectedVersion: team.version,
      });
      await reload();
      setState({ pending: "", message: "Команда перемещена в архив; история сохранена.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  function renderRosterToggle(teamId, count, label = "Состав") {
    const expanded = Boolean(expandedRosters[teamId]);
    return (
      <button
        className={`team-roster-toggle ${expanded ? "is-open" : ""}`}
        type="button"
        aria-expanded={expanded}
        onClick={() => toggleRoster(teamId)}
      >
        <span className="team-roster-toggle-label">
          <Icon name="chevron" size={16} />
          <strong>{label}</strong>
        </span>
        <span>{count} чел.</span>
      </button>
    );
  }

  return (
    <div className="stage-catalog-layout">
      <form className="panel stage-create-form" onSubmit={createTeam}>
        <div className="section-heading"><div><span className="eyebrow">Create</span><h2>Новая команда</h2></div></div>
        <div className="stage-form-grid">
          <label><span>ID</span><input required pattern="[A-Z0-9_-]{3,64}" value={create.id} onChange={(event) => setCreate({ ...create, id: event.target.value.toUpperCase() })} placeholder="TEAM-ALPHA" /></label>
          <label className="stage-form-wide"><span>Название</span><input required maxLength="200" value={create.title} onChange={(event) => setCreate({ ...create, title: event.target.value })} /></label>
          <label>
            <span>Филиал</span>
            <select value={create.branchId} onChange={(event) => setCreate({ ...create, branchId: event.target.value })}>
              {employeeProfileReferences.branches.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}
            </select>
          </label>
          <label>
            <span>Мастер</span>
            <select value={create.masterId} onChange={(event) => setCreate({ ...create, masterId: event.target.value })}>
              {employeeProfileReferences.masters.map((item) => <option key={item.id} value={item.id}>{item.displayName}</option>)}
            </select>
          </label>
          <label className="stage-form-wide"><span>Основание</span><textarea required minLength="10" rows="2" value={create.reason} onChange={(event) => setCreate({ ...create, reason: event.target.value })} /></label>
        </div>
        <button className="button button-primary" type="submit" disabled={state.pending === "create"}>{state.pending === "create" ? "Создание…" : "Создать команду"}</button>
      </form>

      <section className="panel stage-catalog">
        <div className="section-heading">
          <div><span className="eyebrow">Read · Update · Archive</span><h2>Справочник команд</h2></div>
          <label className="stage-archive-toggle"><input type="checkbox" checked={includeArchived} onChange={toggleArchived} /> Показывать архив</label>
        </div>
        <div className="stage-catalog-list">
          {teams.map((team) => {
            const members = membersByTeam[team.id] ?? [];
            const editing = editingId === team.id;
            const rosterExpanded = Boolean(expandedRosters[team.id]);
            return (
              <article className={`stage-catalog-item ${team.status === "archived" ? "stage-catalog-archived" : ""}`} key={team.id}>
                {editing && edit ? (
                  <form className="stage-edit-form" onSubmit={saveEdit}>
                    <div className="stage-form-grid">
                      <label className="stage-form-wide"><span>Название</span><input required value={edit.title} onChange={(event) => setEdit({ ...edit, title: event.target.value })} /></label>
                      <label>
                        <span>Филиал</span>
                        <select value={edit.branchId} onChange={(event) => setEdit({ ...edit, branchId: event.target.value, memberIds: edit.memberIds.filter((id) => employees.find((item) => item.id === id)?.branchId === event.target.value) })}>
                          {employeeProfileReferences.branches.map((item) => <option key={item.id} value={item.id}>{item.title}</option>)}
                        </select>
                      </label>
                      <label>
                        <span>Мастер команды</span>
                        <select value={edit.masterId} onChange={(event) => setEdit({ ...edit, masterId: event.target.value })}>
                          {employeeProfileReferences.masters.map((item) => <option key={item.id} value={item.id}>{item.displayName}</option>)}
                        </select>
                      </label>
                      <label><span>Статус</span><select value={edit.status} onChange={(event) => setEdit({ ...edit, status: event.target.value })}><option value="active">Активна</option><option value="inactive">Неактивна</option></select></label>
                      <label className="stage-form-wide"><span>Основание</span><textarea required minLength="10" rows="2" value={edit.reason} onChange={(event) => setEdit({ ...edit, reason: event.target.value })} /></label>
                    </div>

                    <div className="team-roster">
                      {renderRosterToggle(team.id, edit.memberIds.length, "Состав команды")}
                      {rosterExpanded && (
                        <>
                          <ul className="team-roster-list">
                            {edit.memberIds.length === 0 && <li className="team-roster-empty">Пока никого нет — добавьте сотрудников филиала.</li>}
                            {edit.memberIds.map((employeeId) => {
                              const employee = employees.find((item) => item.id === employeeId);
                              return (
                                <li key={employeeId}>
                                  <span>
                                    <strong>{employee?.displayName ?? employeeId}</strong>
                                    <small>{employeeId}</small>
                                  </span>
                                  <button className="button button-ghost" type="button" onClick={() => removeMember(employeeId)}>Убрать</button>
                                </li>
                              );
                            })}
                          </ul>
                          <div className="team-roster-add">
                            <button className="button button-secondary" type="button" onClick={openPicker}>Добавить сотрудника…</button>
                          </div>
                          <p className="team-roster-hint">Убранные сотрудники переводятся в другую активную команду того же филиала. Смена мастера обновляет закрепление у всего состава.</p>
                        </>
                      )}
                    </div>

                    <div className="stage-item-actions">
                      <button className="button button-primary" type="submit" disabled={state.pending === editingId}>
                        {state.pending === editingId ? "Сохранение…" : "Сохранить"}
                      </button>
                      <button className="button button-secondary" type="button" onClick={() => { setEditingId(""); setEdit(null); closePicker(); }}>Отмена</button>
                    </div>
                  </form>
                ) : (
                  <>
                    <div className="stage-item-main">
                      <span className="stage-position">{team.branchId}</span>
                      <div>
                        <span className="eyebrow">{team.id} · v{team.version}</span>
                        <h3>{team.title}</h3>
                        <p>Мастер: <strong>{team.master?.displayName ?? team.masterId}</strong> · {team.branchTitle ?? team.branchId}</p>
                      </div>
                      <span className={`stage-catalog-status status-${team.status}`}>{team.status === "active" ? "Активна" : team.status === "inactive" ? "Неактивна" : "Архив"}</span>
                    </div>
                    <div className="team-roster team-roster-readonly">
                      {renderRosterToggle(team.id, members.length)}
                      {rosterExpanded && (
                        members.length === 0 ? (
                          <p className="team-roster-empty">В команде пока нет сотрудников.</p>
                        ) : (
                          <ul className="team-roster-list">
                            {members.map((employee) => (
                              <li key={employee.id}>
                                <span>
                                  <strong>{employee.displayName}</strong>
                                  <small>{employee.id} · {employee.jobTitleLabel ?? employee.jobTitle}</small>
                                </span>
                              </li>
                            ))}
                          </ul>
                        )
                      )}
                    </div>
                    <div className="stage-item-footer">
                      {team.status !== "archived" && (
                        <div className="stage-item-actions">
                          <button className="button button-secondary" type="button" onClick={() => beginEdit(team)}>Редактировать</button>
                        </div>
                      )}
                    </div>
                    {team.status !== "archived" && (
                      <div className="stage-archive-row">
                        <input minLength="10" value={archiveReason[team.id] ?? ""} onChange={(event) => setArchiveReason({ ...archiveReason, [team.id]: event.target.value })} placeholder="Основание архивирования (не менее 10 символов)" />
                        <button className="button button-ghost" type="button" disabled={state.pending === `archive-${team.id}`} onClick={() => archive(team)}>В архив</button>
                      </div>
                    )}
                  </>
                )}
              </article>
            );
          })}
        </div>
      </section>

      {pickerOpen && edit && (
        <div className="team-picker-overlay" role="presentation" onClick={closePicker}>
          <div
            className="team-picker-dialog panel"
            role="dialog"
            aria-modal="true"
            aria-labelledby="team-picker-title"
            onClick={(event) => event.stopPropagation()}
          >
            <div className="team-picker-header">
              <div>
                <span className="eyebrow">Состав</span>
                <h3 id="team-picker-title">Добавить сотрудника</h3>
              </div>
              <button className="button button-ghost" type="button" aria-label="Закрыть" onClick={closePicker}>
                <Icon name="close" size={18} />
              </button>
            </div>
            <label className="search-field">
              <Icon name="search" size={18} />
              <input
                autoFocus
                value={pickerQuery}
                onChange={(event) => setPickerQuery(event.target.value)}
                placeholder="Поиск по ФИО, ID или должности"
              />
            </label>
            <div className="team-picker-meta">{pickerCandidates.length} кандидатов филиала</div>
            <ul className="team-picker-list">
              {pickerCandidates.length === 0 ? (
                <li className="team-roster-empty">Никого не найдено. Измените запрос.</li>
              ) : (
                pickerCandidates.map((employee) => (
                  <li key={employee.id}>
                    <span>
                      <strong>{employee.displayName}</strong>
                      <small>
                        {employee.id}
                        {employee.jobTitleLabel ? ` · ${employee.jobTitleLabel}` : ""}
                        {employee.teamId ? ` · сейчас ${employee.teamId}` : ""}
                      </small>
                    </span>
                    <button className="button button-secondary" type="button" onClick={() => addMember(employee.id)}>Добавить</button>
                  </li>
                ))
              )}
            </ul>
          </div>
        </div>
      )}

      {state.error && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{state.error}</span></div>}
      {state.message && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{state.message}</span></div>}
    </div>
  );
}
