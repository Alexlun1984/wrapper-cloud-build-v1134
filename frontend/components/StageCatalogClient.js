"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";

const emptyCreate = { id: "", code: "", title: "", description: "", position: 1, durationDays: 30, reason: "" };

export function StageCatalogClient({ initialStages }) {
  const [stages, setStages] = useState(initialStages);
  const [includeArchived, setIncludeArchived] = useState(false);
  const [create, setCreate] = useState(emptyCreate);
  const [editingId, setEditingId] = useState("");
  const [edit, setEdit] = useState(null);
  const [archiveReason, setArchiveReason] = useState({});
  const [state, setState] = useState({ pending: "", message: "", error: "" });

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
      await developmentRepository.createStage({
        ...create,
        id: create.id.trim().toUpperCase(), code: create.code.trim().toUpperCase(),
        title: create.title.trim(), description: create.description.trim(),
        position: Number(create.position), durationDays: Number(create.durationDays), reason: create.reason.trim(),
      });
      setCreate(emptyCreate);
      await reload();
      setState({ pending: "", message: "Этап создан и записан в аудит.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  function beginEdit(stage) {
    setEditingId(stage.id);
    setEdit({
      title: stage.title, description: stage.description, position: stage.position,
      durationDays: stage.durationDays, status: stage.status, reason: "", expectedVersion: stage.version,
    });
    setState({ pending: "", message: "", error: "" });
  }

  async function saveEdit(event) {
    event.preventDefault();
    setState({ pending: editingId, message: "", error: "" });
    try {
      await developmentRepository.updateStage(editingId, {
        ...edit, position: Number(edit.position), durationDays: Number(edit.durationDays),
        title: edit.title.trim(), description: edit.description.trim(), reason: edit.reason.trim(),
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
      setState({ pending: "", message: "Этап перемещён в архив; история сохранена.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  return (
    <div className="stage-catalog-layout">
      <form className="panel stage-create-form" onSubmit={createStage}>
        <div className="section-heading"><div><span className="eyebrow">Create</span><h2>Новый этап</h2></div></div>
        <div className="stage-form-grid">
          <label><span>ID</span><input required pattern="[A-Z0-9_-]{3,64}" value={create.id} onChange={(event) => setCreate({ ...create, id: event.target.value.toUpperCase() })} placeholder="STAGE-PRO" /></label>
          <label><span>Код</span><input required value={create.code} onChange={(event) => setCreate({ ...create, code: event.target.value.toUpperCase() })} placeholder="PRO" /></label>
          <label className="stage-form-wide"><span>Название</span><input required maxLength="200" value={create.title} onChange={(event) => setCreate({ ...create, title: event.target.value })} /></label>
          <label><span>Позиция</span><input required type="number" min="1" max="1000" value={create.position} onChange={(event) => setCreate({ ...create, position: event.target.value })} /></label>
          <label><span>Длительность, дней</span><input required type="number" min="1" max="3650" value={create.durationDays} onChange={(event) => setCreate({ ...create, durationDays: event.target.value })} /></label>
          <label className="stage-form-wide"><span>Описание</span><textarea rows="2" maxLength="2000" value={create.description} onChange={(event) => setCreate({ ...create, description: event.target.value })} /></label>
          <label className="stage-form-wide"><span>Основание</span><textarea required minLength="10" rows="2" value={create.reason} onChange={(event) => setCreate({ ...create, reason: event.target.value })} /></label>
        </div>
        <button className="button button-primary" type="submit" disabled={state.pending === "create"}>{state.pending === "create" ? "Создание…" : "Создать этап"}</button>
      </form>

      <section className="panel stage-catalog">
        <div className="section-heading">
          <div><span className="eyebrow">Read · Update · Archive</span><h2>Справочник этапов</h2></div>
          <label className="stage-archive-toggle"><input type="checkbox" checked={includeArchived} onChange={toggleArchived} /> Показывать архив</label>
        </div>
        <div className="stage-catalog-list">
          {stages.map((stage) => (
            <article className={`stage-catalog-item ${stage.status === "archived" ? "stage-catalog-archived" : ""}`} key={stage.id}>
              {editingId === stage.id ? (
                <form className="stage-edit-form" onSubmit={saveEdit}>
                  <div className="stage-form-grid">
                    <label className="stage-form-wide"><span>Название</span><input required value={edit.title} onChange={(event) => setEdit({ ...edit, title: event.target.value })} /></label>
                    <label><span>Позиция</span><input required type="number" min="1" value={edit.position} onChange={(event) => setEdit({ ...edit, position: event.target.value })} /></label>
                    <label><span>Длительность</span><input required type="number" min="1" value={edit.durationDays} onChange={(event) => setEdit({ ...edit, durationDays: event.target.value })} /></label>
                    <label><span>Статус</span><select value={edit.status} onChange={(event) => setEdit({ ...edit, status: event.target.value })}><option value="active">Активен</option><option value="inactive">Неактивен</option></select></label>
                    <label className="stage-form-wide"><span>Описание</span><textarea rows="2" value={edit.description} onChange={(event) => setEdit({ ...edit, description: event.target.value })} /></label>
                    <label className="stage-form-wide"><span>Основание</span><textarea required minLength="10" rows="2" value={edit.reason} onChange={(event) => setEdit({ ...edit, reason: event.target.value })} /></label>
                  </div>
                  <div className="stage-item-actions"><button className="button button-primary" type="submit">Сохранить</button><button className="button button-secondary" type="button" onClick={() => setEditingId("")}>Отмена</button></div>
                </form>
              ) : (
                <>
                  <div className="stage-item-main">
                    <span className="stage-position">{stage.position}</span>
                    <div><span className="eyebrow">{stage.id} · {stage.code} · v{stage.version}</span><h3>{stage.title}</h3><p>{stage.description || "Описание не задано"}</p></div>
                    <span className={`stage-catalog-status status-${stage.status}`}>{stage.status === "active" ? "Активен" : stage.status === "inactive" ? "Неактивен" : "Архив"}</span>
                  </div>
                  <div className="stage-item-footer">
                    <span>{stage.durationDays} дней</span>
                    {stage.status !== "archived" && <div className="stage-item-actions"><button className="button button-secondary" type="button" onClick={() => beginEdit(stage)}>Редактировать</button></div>}
                  </div>
                  {stage.status !== "archived" && <div className="stage-archive-row"><input minLength="10" value={archiveReason[stage.id] ?? ""} onChange={(event) => setArchiveReason({ ...archiveReason, [stage.id]: event.target.value })} placeholder="Основание архивирования (не менее 10 символов)" /><button className="button button-ghost" type="button" disabled={state.pending === `archive-${stage.id}`} onClick={() => archive(stage)}>В архив</button></div>}
                </>
              )}
            </article>
          ))}
        </div>
      </section>
      {state.error && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{state.error}</span></div>}
      {state.message && <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{state.message}</span></div>}
    </div>
  );
}
