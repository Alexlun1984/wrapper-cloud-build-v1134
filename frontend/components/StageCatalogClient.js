"use client";

import { useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";

const emptyCreate = { id: "", code: "", title: "", description: "", position: 1, durationDays: 30, reason: "" };

function formatDays(value) {
  const days = Number(value);
  const mod10 = days % 10;
  const mod100 = days % 100;
  if (mod10 === 1 && mod100 !== 11) return `${days} день`;
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14)) return `${days} дня`;
  return `${days} дней`;
}

function statusLabel(status) {
  return status === "active" ? "Активен" : status === "inactive" ? "Неактивен" : "Архив";
}

export function StageCatalogClient({ initialStages }) {
  const [stages, setStages] = useState(initialStages);
  const [includeArchived, setIncludeArchived] = useState(false);
  const [createOpen, setCreateOpen] = useState(false);
  const [create, setCreate] = useState(emptyCreate);
  const [editingId, setEditingId] = useState("");
  const [edit, setEdit] = useState(null);
  const [archiveReason, setArchiveReason] = useState({});
  const [state, setState] = useState({ pending: "", message: "", error: "" });

  const summary = useMemo(() => ({
    active: stages.filter((stage) => stage.status === "active").length,
    inactive: stages.filter((stage) => stage.status === "inactive").length,
    archived: stages.filter((stage) => stage.status === "archived").length,
    duration: stages.filter((stage) => stage.status !== "archived").reduce((total, stage) => total + Number(stage.durationDays || 0), 0),
  }), [stages]);

  async function reload(showArchived = includeArchived) {
    const response = await developmentRepository.getStages({ includeArchived: showArchived });
    setStages(response.data.items);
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

  async function createStage(event) {
    event.preventDefault();
    setState({ pending: "create", message: "", error: "" });
    try {
      const generatedCode = `STAGE-${Date.now().toString().slice(-10)}`;
      await developmentRepository.createStage({
        ...create,
        id: generatedCode,
        code: generatedCode,
        title: create.title.trim(),
        description: create.description.trim(),
        position: Number(create.position),
        durationDays: Number(create.durationDays),
        reason: create.reason.trim(),
      });
      setCreate(emptyCreate);
      setCreateOpen(false);
      await reload();
      setState({ pending: "", message: "Этап добавлен.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  function beginEdit(stage) {
    setEditingId(stage.id);
    setEdit({
      title: stage.title,
      description: stage.description,
      position: stage.position,
      durationDays: stage.durationDays,
      status: stage.status,
      reason: "",
      expectedVersion: stage.version,
    });
    setState({ pending: "", message: "", error: "" });
  }

  async function saveEdit(event) {
    event.preventDefault();
    setState({ pending: editingId, message: "", error: "" });
    try {
      await developmentRepository.updateStage(editingId, {
        ...edit,
        position: Number(edit.position),
        durationDays: Number(edit.durationDays),
        title: edit.title.trim(),
        description: edit.description.trim(),
        reason: edit.reason.trim(),
      });
      setEditingId("");
      setEdit(null);
      await reload();
      setState({ pending: "", message: "Изменения этапа сохранены.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function archive(stage) {
    setState({ pending: `archive-${stage.id}`, message: "", error: "" });
    try {
      await developmentRepository.archiveStage(stage.id, {
        reason: String(archiveReason[stage.id] ?? "").trim(),
        expectedVersion: stage.version,
      });
      await reload();
      setState({ pending: "", message: "Этап перемещён в архив.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  return (
    <div className="stage-workspace">
      <section className="panel stage-overview-strip" aria-label="Сводка по этапам">
        <div><span>Всего в списке</span><strong>{stages.length}</strong><small>этапов</small></div>
        <div><span>Активные</span><strong>{summary.active}</strong><small>используются сейчас</small></div>
        <div><span>Неактивные</span><strong>{summary.inactive}</strong><small>временно скрыты</small></div>
        <div><span>Срок программы</span><strong>{summary.duration}</strong><small>дней суммарно</small></div>
        <div><span>Архив</span><strong>{includeArchived ? summary.archived : "—"}</strong><small>{includeArchived ? "показан" : "скрыт"}</small></div>
      </section>

      <details className="panel stage-create-disclosure" open={createOpen} onToggle={(event) => setCreateOpen(event.currentTarget.open)}>
        <summary>
          <span><Icon name="stage" size={18} /><span><strong>Добавить этап</strong><small>Форма открывается только при необходимости</small></span></span>
          <span className="stage-disclosure-action">{createOpen ? "Свернуть" : "Открыть форму"}</span>
        </summary>
        <form className="stage-create-compact-form" onSubmit={createStage}>
          <div className="stage-form-grid stage-create-fields">
            <label className="stage-field-title"><span>Название</span><input required maxLength="200" placeholder="Например, первый месяц адаптации" value={create.title} onChange={(event) => setCreate({ ...create, title: event.target.value })} /></label>
            <label className="stage-field-position"><span>Порядок</span><input required type="number" min="1" max="1000" value={create.position} onChange={(event) => setCreate({ ...create, position: event.target.value })} /></label>
            <label className="stage-field-duration"><span>Срок, дней</span><input required type="number" min="1" max="3650" value={create.durationDays} onChange={(event) => setCreate({ ...create, durationDays: event.target.value })} /></label>
            <label className="stage-field-description"><span>Краткое описание</span><textarea rows="2" maxLength="2000" placeholder="Что сотрудник освоит" value={create.description} onChange={(event) => setCreate({ ...create, description: event.target.value })} /></label>
            <label className="stage-field-reason"><span>Причина создания</span><textarea required minLength="10" rows="2" placeholder="Зачем этап нужен программе" value={create.reason} onChange={(event) => setCreate({ ...create, reason: event.target.value })} /></label>
          </div>
          <div className="stage-form-actions"><button className="button button-primary" type="submit" disabled={state.pending === "create"}>{state.pending === "create" ? "Добавляем…" : "Добавить этап"}</button><button className="button button-secondary" type="button" onClick={() => setCreateOpen(false)}>Отмена</button></div>
        </form>
      </details>

      <section className="panel stage-list-panel">
        <div className="stage-list-toolbar">
          <div><span className="eyebrow">Последовательность программы</span><h2>Этапы развития</h2></div>
          <label className="stage-archive-toggle"><input type="checkbox" checked={includeArchived} onChange={toggleArchived} /> Показать архивные</label>
        </div>

        <div className="stage-compact-list">
          {stages.map((stage) => editingId === stage.id ? (
            <article className="stage-compact-item stage-compact-editing" key={stage.id}>
              <form className="stage-edit-form" onSubmit={saveEdit}>
                <div className="stage-form-grid">
                  <label className="stage-form-wide"><span>Название</span><input required value={edit.title} onChange={(event) => setEdit({ ...edit, title: event.target.value })} /></label>
                  <label><span>Порядок</span><input required type="number" min="1" value={edit.position} onChange={(event) => setEdit({ ...edit, position: event.target.value })} /></label>
                  <label><span>Срок, дней</span><input required type="number" min="1" value={edit.durationDays} onChange={(event) => setEdit({ ...edit, durationDays: event.target.value })} /></label>
                  <label><span>Статус</span><select value={edit.status} onChange={(event) => setEdit({ ...edit, status: event.target.value })}><option value="active">Активен</option><option value="inactive">Неактивен</option></select></label>
                  <label className="stage-form-wide"><span>Описание</span><textarea rows="2" value={edit.description} onChange={(event) => setEdit({ ...edit, description: event.target.value })} /></label>
                  <label className="stage-form-wide"><span>Причина изменения</span><textarea required minLength="10" rows="2" placeholder="Что и почему меняется" value={edit.reason} onChange={(event) => setEdit({ ...edit, reason: event.target.value })} /></label>
                </div>
                <div className="stage-form-actions"><button className="button button-primary" type="submit" disabled={state.pending === editingId}>Сохранить</button><button className="button button-secondary" type="button" onClick={() => { setEditingId(""); setEdit(null); }}>Отмена</button></div>
              </form>
            </article>
          ) : (
            <details className={`stage-compact-item ${stage.status === "archived" ? "stage-catalog-archived" : ""}`} key={stage.id}>
              <summary>
                <span className="stage-position">{stage.position}</span>
                <span className="stage-compact-title"><small>Шаг {stage.position}</small><strong>{stage.title}</strong><span>{stage.description || "Без описания"}</span></span>
                <span className="stage-compact-meta"><strong>{formatDays(stage.durationDays)}</strong><span className={`stage-catalog-status status-${stage.status}`}>{statusLabel(stage.status)}</span></span>
              </summary>
              <div className="stage-compact-body">
                <p>{stage.description || "Описание этапа пока не заполнено."}</p>
                {stage.status !== "archived" ? (
                  <>
                    <button className="button button-secondary" type="button" onClick={() => beginEdit(stage)}><Icon name="spark" size={15} /> Изменить этап</button>
                    <div className="stage-archive-compact">
                      <label><span>Архивирование</span><input minLength="10" value={archiveReason[stage.id] ?? ""} onChange={(event) => setArchiveReason({ ...archiveReason, [stage.id]: event.target.value })} placeholder="Укажите причину (не менее 10 символов)" /></label>
                      <button className="button button-ghost" type="button" disabled={state.pending === `archive-${stage.id}` || String(archiveReason[stage.id] ?? "").trim().length < 10} onClick={() => archive(stage)}>В архив</button>
                    </div>
                  </>
                ) : null}
              </div>
            </details>
          ))}
        </div>
      </section>

      {state.error ? <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{state.error}</span></div> : null}
      {state.message ? <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{state.message}</span></div> : null}
    </div>
  );
}
