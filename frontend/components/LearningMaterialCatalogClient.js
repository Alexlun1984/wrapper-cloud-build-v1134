"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { learningCourses, learningContentVersion } from "@/lib/learningContent";
import { NewsAdminForm } from "./NewsAdminForm";

const typeLabels = {
  text: "Текст", video_summary: "Конспект видео", ocr_document: "Документ",
  checklist: "Чек-лист", quality_standard: "Стандарт качества", safety_instruction: "Инструкция по безопасности",
};
const lines = (value) => [...new Set(String(value).split("\n").map((item) => item.trim()).filter(Boolean))];
function courseDefaults(courseId) {
  const course = learningCourses.find((item) => item.id === courseId) ?? learningCourses[0];
  return { courseId: course.id, courseSlug: course.slug, courseTitle: course.title, category: course.category };
}
function emptyForm() {
  return { id: "", slug: "", ...courseDefaults(learningCourses[0].id), title: "", summary: "",
    materialType: "text", required: true, position: 1, estimatedMinutes: 5, tagsText: "", contentText: "",
    sourceMaterialKey: "", sourceVersion: learningContentVersion, reviewStatus: "draft", reason: "" };
}
function MaterialFields({ value, setValue, editing = false }) {
  const update = (key, next) => setValue((current) => ({ ...current, [key]: next }));
  const selectCourse = (courseId) => setValue((current) => ({ ...current, ...courseDefaults(courseId) }));
  return (
    <div className="stage-form-grid">
      <label>Курс<select value={value.courseId} onChange={(e) => selectCourse(e.target.value)}>{learningCourses.map((course) => <option key={course.id} value={course.id}>{course.title}</option>)}</select></label>
      <label>Тип<select value={value.materialType} onChange={(e) => update("materialType", e.target.value)}>{Object.entries(typeLabels).map(([code, label]) => <option key={code} value={code}>{label}</option>)}</select></label>
      <label className="stage-form-wide">Название<input value={value.title} onChange={(e) => update("title", e.target.value)} required /></label>
      <label className="stage-form-wide">Краткое описание<textarea value={value.summary} onChange={(e) => update("summary", e.target.value)} rows="2" /></label>
      <label>Порядок<input type="number" min="1" max="10000" value={value.position} onChange={(e) => update("position", e.target.value)} required /></label>
      <label>Время, минут<input type="number" min="1" max="600" value={value.estimatedMinutes} onChange={(e) => update("estimatedMinutes", e.target.value)} required /></label>
      <label>Готовность<select value={value.reviewStatus} onChange={(e) => update("reviewStatus", e.target.value)}><option value="draft">Черновик</option><option value="reviewed">Готов</option></select></label>
      <label className="checkbox-row"><input type="checkbox" checked={value.required} onChange={(e) => update("required", e.target.checked)} /> Обязательный</label>
      <label className="stage-form-wide">Темы<textarea value={value.tagsText} onChange={(e) => update("tagsText", e.target.value)} rows="2" placeholder="Каждая тема с новой строки" /></label>
      <label className="stage-form-wide">Содержание<textarea value={value.contentText} onChange={(e) => update("contentText", e.target.value)} rows="3" required placeholder="Каждый пункт с новой строки" /></label>
      <label className="stage-form-wide">{editing ? "Причина изменения" : "Причина создания"}<textarea value={value.reason} onChange={(e) => update("reason", e.target.value)} rows="2" required minLength="10" placeholder="Кратко объясните решение" /></label>
    </div>
  );
}
function payload(form) {
  const { tagsText, contentText, ...rest } = form;
  return { ...rest, position: Number(form.position), estimatedMinutes: Number(form.estimatedMinutes), tags: lines(tagsText), content: lines(contentText) };
}

export function LearningMaterialCatalogClient({ initialMaterials }) {
  const [materials, setMaterials] = useState(initialMaterials);
  const [create, setCreate] = useState(emptyForm);
  const [edit, setEdit] = useState(null);
  const [includeArchived, setIncludeArchived] = useState(false);
  const [archiveReasons, setArchiveReasons] = useState({});
  const [state, setState] = useState({ pending: "", message: "", error: "" });
  async function reload(showArchived = includeArchived) {
    const response = await developmentRepository.getLearningMaterials({ includeArchived: showArchived });
    setMaterials(response.data.items);
  }
  async function submitCreate(event) {
    event.preventDefault(); setState({ pending: "create", message: "", error: "" });
    try {
      const suffix = Date.now().toString().slice(-10);
      await developmentRepository.createLearningMaterial(payload({
        ...create,
        id: `MATERIAL-${suffix}`,
        slug: `material-${suffix}`,
        sourceMaterialKey: `material-${suffix}`,
      })); setCreate(emptyForm()); await reload();
      setState({ pending: "", message: "Материал добавлен.", error: "" });
    } catch (error) { setState({ pending: "", message: "", error: toErrorMessage(error) }); }
  }
  function beginEdit(item) {
    setEdit({ ...item, tagsText: item.tags.join("\n"), contentText: item.content.join("\n"), reason: "", expectedVersion: item.version });
    setState({ pending: "", message: "", error: "" });
  }
  async function submitEdit(event) {
    event.preventDefault(); setState({ pending: `edit-${edit.id}`, message: "", error: "" });
    try {
      const { id, status, version, createdAt, updatedAt, productRules, sourceId, ...input } = payload(edit);
      await developmentRepository.updateLearningMaterial(edit.id, input); setEdit(null); await reload();
      setState({ pending: "", message: "Изменения материала сохранены.", error: "" });
    } catch (error) { setState({ pending: "", message: "", error: toErrorMessage(error) }); }
  }
  async function archive(item) {
    setState({ pending: `archive-${item.id}`, message: "", error: "" });
    try { await developmentRepository.archiveLearningMaterial(item.id, { reason: String(archiveReasons[item.id] ?? "").trim(), expectedVersion: item.version }); await reload();
      setState({ pending: "", message: "Материал перемещён в архив.", error: "" });
    } catch (error) { setState({ pending: "", message: "", error: toErrorMessage(error) }); }
  }
  async function toggleArchive(event) {
    const checked = event.target.checked; setIncludeArchived(checked);
    try { await reload(checked); } catch (error) { setState({ pending: "", message: "", error: toErrorMessage(error) }); }
  }
  return (
    <div className="material-admin-layout">
      <section className="panel material-panel">
        <div className="section-heading"><div><h2>Добавить материал</h2></div></div>
        <form className="stage-form" onSubmit={submitCreate}><MaterialFields value={create} setValue={setCreate} /><button className="button button-primary" disabled={state.pending === "create"}>{state.pending === "create" ? "Добавляем…" : "Добавить материал"}</button></form>
      </section>
      <NewsAdminForm />
      <section className="panel list-panel">
        <div className="section-heading"><div><h2>Все материалы</h2></div><label className="checkbox-row"><input type="checkbox" checked={includeArchived} onChange={toggleArchive} /> Показать архивные</label></div>
        {state.message && <div className="success-banner">{state.message}</div>}{state.error && <div className="error-banner">{state.error}</div>}
        <div className="material-admin-list">
          {materials.map((item) => (
            <article className={`material-admin-card ${item.status === "archived" ? "is-archived" : ""} ${edit?.id === item.id ? "is-editing" : ""}`} key={item.id}>
              <div className="material-admin-heading"><div><span className="eyebrow">{item.courseTitle}</span><h3>{item.title}</h3></div>{item.status === "archived" && <span className="status-badge">В архиве</span>}</div>
              <p>{item.summary}</p><small>{typeLabels[item.materialType] ?? item.materialType} · {item.estimatedMinutes} мин.</small>
              {edit?.id === item.id ? <form className="stage-form material-edit-form" onSubmit={submitEdit}><MaterialFields value={edit} setValue={setEdit} editing /><div className="form-actions"><button className="button button-primary">Сохранить изменения</button><button type="button" className="button button-secondary" onClick={() => setEdit(null)}>Отменить</button></div></form>
                : item.status !== "archived" && <div className="material-admin-actions"><button className="button button-secondary" type="button" onClick={() => beginEdit(item)}>Изменить</button><input minLength="10" value={archiveReasons[item.id] ?? ""} onChange={(e) => setArchiveReasons((current) => ({ ...current, [item.id]: e.target.value }))} placeholder="Почему материал больше не нужен" /><button className="button button-danger" type="button" onClick={() => archive(item)}>Архивировать</button></div>}
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}
