"use client";

import { useEffect, useMemo, useState } from "react";
import { DemoRole } from "@/lib/auth/demoAuth";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { formatDateTime } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";
import { StatusPill } from "./StatusPill";

const defaultCriteria = [
  { id: "surface", label: "Поверхность подготовлена по технологии", required: true },
  { id: "quality", label: "Нет складок, пузырей и повреждений", required: true },
  { id: "edges", label: "Кромки и подвороты выполнены аккуратно", required: true },
];

const emptyCreateForm = { employeeId: "", kitCode: "", title: "", reason: "" };
const emptySummary = { total: 0, open: 0, fulfilled: 0, declined: 0 };

const columnDefinitions = [
  { key: "open", label: "Открыто", status: "open" },
  { key: "fulfilled", label: "Выполнено", status: "fulfilled" },
  { key: "declined", label: "Отклонено", status: "declined" },
];

function statusTone(status) {
  if (status === "fulfilled") return "safe";
  if (status === "declined") return "high";
  return "ready";
}

function fulfillFormFor(request, employeeVersion) {
  return { title: request.title, kitCode: request.kitCode, dueAt: "", criteriaVersion: `${request.kitCode}-v1`, employeeVersion };
}

export function PracticeRequestBoardClient() {
  const { user } = useAuth();
  const isHR = user?.role === DemoRole.HR;
  const isMaster = user?.role === DemoRole.MASTER;
  const isTeamLead = isMaster || Boolean(user?.isMentor);

  const [requests, setRequests] = useState([]);
  const [summary, setSummary] = useState(emptySummary);
  const [loading, setLoading] = useState(true);
  const [loadError, setLoadError] = useState("");
  const [employees, setEmployees] = useState([]);
  const [createForm, setCreateForm] = useState(emptyCreateForm);
  const [createState, setCreateState] = useState({ pending: false, message: "", error: "" });
  const [fulfillTargetId, setFulfillTargetId] = useState("");
  const [fulfillForm, setFulfillForm] = useState(null);
  const [declineDrafts, setDeclineDrafts] = useState({});
  const [rowState, setRowState] = useState({});

  async function loadRequests() {
    if (!user) return;
    setLoading(true);
    setLoadError("");
    try {
      const response = await developmentRepository.getPracticeRequests(
        isTeamLead ? { scope: "master", requestedById: user.id } : { scope: "hr" },
      );
      setRequests(response.data.items);
      setSummary(response.data.summary ?? emptySummary);
    } catch (error) {
      setLoadError(toErrorMessage(error));
    } finally {
      setLoading(false);
    }
  }

  useEffect(() => {
    loadRequests();
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user?.id]);

  useEffect(() => {
    if (!isTeamLead || !user) return;
    let cancelled = false;
    developmentRepository.getEmployees().then((response) => {
      if (cancelled) return;
      const menteeIds = new Set(user.menteeIds ?? []);
      const own = response.data.items.filter((employee) => !employee.archived && (isMaster ? employee.assignedMaster?.id === user.id : menteeIds.has(employee.id)));
      setEmployees(own);
      setCreateForm((current) => (current.employeeId ? current : { ...current, employeeId: own[0]?.id ?? "" }));
    }).catch(() => {});
    return () => { cancelled = true; };
  }, [isTeamLead, isMaster, user]);

  const columns = useMemo(
    () => columnDefinitions.map((column) => ({ ...column, items: requests.filter((item) => item.status === column.status) })),
    [requests],
  );

  async function submitCreate(event) {
    event.preventDefault();
    setCreateState({ pending: true, message: "", error: "" });
    try {
      await developmentRepository.createPracticeRequest(createForm.employeeId, {
        kitCode: createForm.kitCode.trim(), title: createForm.title.trim(), reason: createForm.reason.trim(),
      }, user);
      setCreateForm((current) => ({ ...emptyCreateForm, employeeId: current.employeeId }));
      setCreateState({ pending: false, message: "Запрос отправлен HR.", error: "" });
      await loadRequests();
    } catch (error) {
      setCreateState({ pending: false, message: "", error: toErrorMessage(error) });
    }
  }

  async function beginFulfill(request) {
    setFulfillTargetId(request.id);
    setFulfillForm(fulfillFormFor(request, undefined));
    setRowState((current) => ({ ...current, [request.id]: { pending: "", error: "" } }));
    try {
      const employee = (await developmentRepository.getEmployee(request.employee.id)).data;
      setFulfillForm((current) => (current ? { ...current, employeeVersion: employee.version } : current));
    } catch (error) {
      setRowState((current) => ({ ...current, [request.id]: { pending: "", error: toErrorMessage(error) } }));
    }
  }

  async function submitFulfill(event, request) {
    event.preventDefault();
    setRowState((current) => ({ ...current, [request.id]: { pending: "fulfill", error: "" } }));
    try {
      await developmentRepository.fulfillPracticeRequest(request.id, {
        title: fulfillForm.title.trim(),
        kitCode: fulfillForm.kitCode.trim(),
        dueAt: new Date(fulfillForm.dueAt).toISOString(),
        criteriaVersion: fulfillForm.criteriaVersion.trim(),
        criteria: defaultCriteria,
        expectedVersion: fulfillForm.employeeVersion,
      });
      setFulfillTargetId("");
      setFulfillForm(null);
      await loadRequests();
    } catch (error) {
      setRowState((current) => ({ ...current, [request.id]: { pending: "", error: toErrorMessage(error) } }));
    }
  }

  async function submitDecline(request) {
    const reason = (declineDrafts[request.id] ?? "").trim();
    if (!reason) return;
    setRowState((current) => ({ ...current, [request.id]: { pending: "decline", error: "" } }));
    try {
      await developmentRepository.declinePracticeRequest(request.id, { reason });
      setDeclineDrafts((current) => ({ ...current, [request.id]: "" }));
      await loadRequests();
    } catch (error) {
      setRowState((current) => ({ ...current, [request.id]: { pending: "", error: toErrorMessage(error) } }));
    }
  }

  if (!user) return null;

  return (
    <div className="practice-request-board">
      {isTeamLead && (
        <section className="panel practice-request-form">
          <div className="section-heading">
            <div>
              <span className="eyebrow">Новый запрос</span>
              <h2>Запросить практику</h2>
              <p>Укажите сотрудника, комплект и задачу, для которой требуется объект практики.</p>
            </div>
          </div>
          {employees.length === 0 ? (
            <div className="empty-inline"><strong>В команде нет сотрудников</strong><span>Запрос практики доступен, когда за вами закреплён хотя бы один сотрудник.</span></div>
          ) : (
            <form className="stage-form" onSubmit={submitCreate}>
              <div className="stage-form-grid">
                <label>Сотрудник
                  <select value={createForm.employeeId} onChange={(event) => setCreateForm((current) => ({ ...current, employeeId: event.target.value }))} required>
                    {employees.map((employee) => <option key={employee.id} value={employee.id}>{employee.displayName}</option>)}
                  </select>
                </label>
                <label>Комплект
                  <input value={createForm.kitCode} onChange={(event) => setCreateForm((current) => ({ ...current, kitCode: event.target.value }))} placeholder="K3.1" required />
                </label>
                <label className="stage-form-wide practice-request-title">Название практики
                  <input value={createForm.title} onChange={(event) => setCreateForm((current) => ({ ...current, title: event.target.value }))} placeholder="Оклейка целого капота" required />
                </label>
                <label className="stage-form-wide practice-request-reason">Почему нужен запрос
                  <textarea rows="2" value={createForm.reason} onChange={(event) => setCreateForm((current) => ({ ...current, reason: event.target.value }))} placeholder="Например: нет подходящего автомобиля для практики" required />
                </label>
              </div>
              <button className="button button-primary" type="submit" disabled={createState.pending}>{createState.pending ? "Отправляем…" : "Отправить запрос HR"}</button>
              {createState.error && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={17} /><span>{createState.error}</span></div>}
              {createState.message && <div className="form-notice notice-success" role="status"><Icon name="check" size={17} /><span>{createState.message}</span></div>}
            </form>
          )}
        </section>
      )}

      <section className="practice-summary">
        <div className="panel"><span>Всего запросов</span><strong>{summary.total}</strong></div>
        <div className="panel"><span>Открыто</span><strong>{summary.open}</strong></div>
        <div className="panel"><span>Выполнено</span><strong>{summary.fulfilled}</strong></div>
        <div className="panel"><span>Отклонено</span><strong>{summary.declined}</strong></div>
      </section>

      {loadError && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={17} /><span>{loadError}</span></div>}

      {loading ? (
        <div className="empty-inline panel"><strong>Загружаем…</strong></div>
      ) : (
        <section className="master-board-grid">
          {columns.map((column) => (
            <div className="master-board-column panel" key={column.key}>
              <div className="master-board-column-header">
                <div><span className="eyebrow">Статус</span><h2>{column.label}</h2></div>
                <span className="muted-count">{column.items.length}</span>
              </div>
              <div className="master-board-column-list">
                {column.items.length > 0 ? column.items.map((request) => (
                  <article className="master-board-card" key={request.id}>
                    <div className="master-board-card-top">
                      <div><span className="eyebrow">Запрос практики · {request.kitCode}</span><h3>{request.title}</h3></div>
                      <StatusPill tone={statusTone(request.status)}>{request.statusLabel}</StatusPill>
                    </div>
                    <p className="master-board-employee">{request.employee.displayName}</p>
                    <p className="journal-comment"><strong>Причина:</strong> {request.reason}</p>
                    <div className="master-board-facts">
                      <div><span>Запросил</span><strong>{request.requestedBy.displayName}</strong></div>
                      <div><span>Создан</span><strong>{formatDateTime(request.createdAt)}</strong></div>
                      {request.status !== "open" && <div><span>Решение</span><strong>{request.resolvedBy?.displayName ?? "—"}</strong></div>}
                      {request.status !== "open" && <div><span>Когда</span><strong>{formatDateTime(request.resolvedAt)}</strong></div>}
                    </div>
                    {request.resolutionNote && <p className="journal-comment"><strong>Комментарий:</strong> {request.resolutionNote}</p>}

                    {isHR && request.status === "open" && (
                      fulfillTargetId === request.id ? (
                        <form className="stage-form material-edit-form" onSubmit={(event) => submitFulfill(event, request)}>
                          <div className="stage-form-grid">
                            <label>Название<input value={fulfillForm.title} onChange={(event) => setFulfillForm((current) => ({ ...current, title: event.target.value }))} required /></label>
                            <label>Комплект<input value={fulfillForm.kitCode} onChange={(event) => setFulfillForm((current) => ({ ...current, kitCode: event.target.value }))} required /></label>
                            <label>Срок выполнения<input type="datetime-local" value={fulfillForm.dueAt} onChange={(event) => setFulfillForm((current) => ({ ...current, dueAt: event.target.value }))} required /></label>
                            <label>Версия критериев<input value={fulfillForm.criteriaVersion} onChange={(event) => setFulfillForm((current) => ({ ...current, criteriaVersion: event.target.value }))} required /></label>
                          </div>
                          <div className="form-actions">
                            <button className="button button-primary" type="submit" disabled={rowState[request.id]?.pending === "fulfill" || !fulfillForm.employeeVersion}>{rowState[request.id]?.pending === "fulfill" ? "Назначаем…" : "Назначить практику"}</button>
                            <button className="button button-secondary" type="button" onClick={() => { setFulfillTargetId(""); setFulfillForm(null); }}>Отменить</button>
                          </div>
                        </form>
                      ) : (
                        <div className="practice-journal-footer">
                          <div className="stage-archive-row">
                            <input value={declineDrafts[request.id] ?? ""} onChange={(event) => setDeclineDrafts((current) => ({ ...current, [request.id]: event.target.value }))} placeholder="Причина отклонения" minLength="1" />
                            <button className="button button-danger" type="button" disabled={rowState[request.id]?.pending === "decline" || !(declineDrafts[request.id] ?? "").trim()} onClick={() => submitDecline(request)}>Отклонить</button>
                          </div>
                          <button className="button button-secondary" type="button" onClick={() => beginFulfill(request)}>Назначить практику</button>
                        </div>
                      )
                    )}
                    {rowState[request.id]?.error && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={17} /><span>{rowState[request.id].error}</span></div>}
                  </article>
                )) : (
                  <div className="empty-inline"><Icon name="search" size={22} /><strong>Пусто</strong><span>Здесь появятся запросы этого статуса.</span></div>
                )}
              </div>
            </div>
          ))}
        </section>
      )}
    </div>
  );
}
