"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { learningCourses, learningContentVersion } from "@/lib/learningContent";

const typeLabels = {
  text: "Текст", video_summary: "Конспект видео", ocr_document: "OCR-документ",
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
      {!editing && <label>ID<input value={value.id} onChange={(e) => update("id", e.target.value.toUpperCase())} placeholder="COURSE-NEW-MAT-01" required /></label>}
      <label>Slug<input value={value.slug} onChange={(e) => update("slug", e.target.value.toLowerCase())} placeholder="new-material" required /></label>
      <label>Курс<select value={value.courseId} onChange={(e) => selectCourse(e.target.value)}>{learningCourses.map((course) => <option key={course.id} value={course.id}>{course.title}</option>)}</select></label>
      <label>Тип<select value={value.materialType} onChange={(e) => update("materialType", e.target.value)}>{Object.entries(typeLabels).map(([code, label]) => <option key={code} value={code}>{label}</option>)}</select></label>
      <label className="stage-form-wide">Название<input value={value.title} onChange={(e) => update("title", e.target.value)} required /></label>
      <label className="stage-form-wide">Краткое описание<textarea value={value.summary} onChange={(e) => update("summary", e.target.value)} rows="2" /></label>
      <label>Позиция<input type="number" min="1" max="10000" value={value.position} onChange={(e) => update("position", e.target.value)} required /></label>
      <label>Минут<input type="number" min="1" max="600" value={value.estimatedMinutes} onChange={(e) => update("estimatedMinutes", e.target.value)} required /></label>
      <label>Проверка<select value={value.reviewStatus} onChange={(e) => update("reviewStatus", e.target.value)}><option value="draft">Черновик</option><option value="reviewed">Проверен</option></select></label>
      <label className="checkbox-row"><input type="checkbox" checked={value.required} onChange={(e) => update("required", e.target.checked)} /> Обязательный</label>
      <label className="stage-form-wide">Теги, по одному на строке<textarea value={value.tagsText} onChange={(e) => update("tagsText", e.target.value)} rows="3" /></label>
      <label className="stage-form-wide">Содержимое, один блок на строке<textarea value={value.contentText} onChange={(e) => update("contentText", e.target.value)} rows="5" required /></label>
      <label>Ключ источника<input value={value.sourceMaterialKey} onChange={(e) => update("sourceMaterialKey", e.target.value)} required /></label>
      <label>Версия источника<input value={value.sourceVersion} onChange={(e) => update("sourceVersion", e.target.value)} required /></label>
      <label className="stage-form-wide">Основание изменения (не менее 10 символов)<textarea value={value.reason} onChange={(e) => update("reason", e.target.value)} rows="2" required /></label>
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
    try { await developmentRepository.createLearningMaterial(payload(create)); setCreate(emptyForm()); await reload();
      setState({ pending: "", message: "Материал создан; действие записано в аудит.", error: "" });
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
      setState({ pending: "", message: "Материал перемещён в архив; история сохранена.", error: "" });
    } catch (error) { setState({ pending: "", message: "", error: toErrorMessage(error) }); }
  }
  async function toggleArchive(event) {
    const checked = event.target.checked; setIncludeArchived(checked);
    try { await reload(checked); } catch (error) { setState({ pending: "", message: "", error: toErrorMessage(error) }); }
  }
  return (
    <div className="material-admin-layout">
      <section className="panel">
        <div className="section-heading"><div><span className="eyebrow">Новая запись</span><h2>Создать материал</h2></div></div>
        <form className="stage-form" onSubmit={submitCreate}><MaterialFields value={create} setValue={setCreate} /><button className="button button-primary" disabled={state.pending === "create"}>Создать материал</button></form>
      </section>
      <section className="panel">
        <div className="section-heading"><div><span className="eyebrow">Каталог</span><h2>Материалы</h2></div><label className="checkbox-row"><input type="checkbox" checked={includeArchived} onChange={toggleArchive} /> Показать архив</label></div>
        {state.message && <div className="success-banner">{state.message}</div>}{state.error && <div className="error-banner">{state.error}</div>}
        <div className="material-admin-list">
          {materials.map((item) => (
            <article className={`material-admin-card ${item.status === "archived" ? "is-archived" : ""}`} key={item.id}>
              <div className="material-admin-heading"><div><span className="eyebrow">{item.courseTitle}</span><h3>{item.title}</h3></div><span className="status-badge">{item.status === "archived" ? "Архив" : `v${item.version}`}</span></div>
              <p>{item.summary}</p><small>{item.id} · {typeLabels[item.materialType] ?? item.materialType} · {item.estimatedMinutes} мин.</small>
              {edit?.id === item.id ? <form className="stage-form material-edit-form" onSubmit={submitEdit}><MaterialFields value={edit} setValue={setEdit} editing /><div className="form-actions"><button className="button button-primary">Сохранить</button><button type="button" className="button button-secondary" onClick={() => setEdit(null)}>Отмена</button></div></form>
                : item.status !== "archived" && <div className="material-admin-actions"><button className="button button-secondary" type="button" onClick={() => beginEdit(item)}>Редактировать</button><input value={archiveReasons[item.id] ?? ""} onChange={(e) => setArchiveReasons((current) => ({ ...current, [item.id]: e.target.value }))} placeholder="Причина архивирования" /><button className="button button-danger" type="button" onClick={() => archive(item)}>В архив</button></div>}
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}
