"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { learningCourses, learningContentVersion } from "@/lib/learningContent";

const typeLabels = {
  text: "Текст", video_summary: "Конспект видео", ocr_document: "Документ",
  checklist: "Чек-лист", quality_standard: "Стандарт качества", safety_instruction: "Инструкция по безопасности",
};

const reviewStatusLabels = {
  draft: "Черновик",
  reviewed: "Опубликован",
  retired: "Снят",
};

const lines = (value) => [...new Set(String(value).split("\n").map((item) => item.trim()).filter(Boolean))];

function courseDefaults(courseId) {
  const course = learningCourses.find((item) => item.id === courseId) ?? learningCourses[0];
  return { courseId: course.id, courseSlug: course.slug, courseTitle: course.title, category: course.category };
}

function emptyForm() {
  return {
    id: "", slug: "", ...courseDefaults(learningCourses[0].id), title: "", summary: "",
    materialType: "text", required: true, position: 1, estimatedMinutes: 5, tagsText: "", contentText: "",
    sourceMaterialKey: "", sourceVersion: learningContentVersion, reviewStatus: "draft", reason: "",
  };
}

function MaterialFields({ value, setValue, editing = false }) {
  const update = (key, next) => setValue((current) => ({ ...current, [key]: next }));
  const selectCourse = (courseId) => setValue((current) => ({ ...current, ...courseDefaults(courseId) }));
  return (
    <div className="material-form">
      <div className="material-form-section">
        <h3 className="material-form-section-title">Размещение</h3>
        <div className="material-form-grid material-form-grid-2">
          <label className="material-field">
            <span>Курс</span>
            <select value={value.courseId} onChange={(e) => selectCourse(e.target.value)}>
              {learningCourses.map((course) => <option key={course.id} value={course.id}>{course.title}</option>)}
            </select>
          </label>
          <label className="material-field">
            <span>Тип</span>
            <select value={value.materialType} onChange={(e) => update("materialType", e.target.value)}>
              {Object.entries(typeLabels).map(([code, label]) => <option key={code} value={code}>{label}</option>)}
            </select>
          </label>
        </div>
      </div>
      <div className="material-form-section">
        <h3 className="material-form-section-title">Содержание</h3>
        <div className="material-form-grid">
          <label className="material-field material-field-full">
            <span>Название</span>
            <input value={value.title} onChange={(e) => update("title", e.target.value)} required />
          </label>
          <label className="material-field material-field-full">
            <span>Краткое описание</span>
            <textarea value={value.summary} onChange={(e) => update("summary", e.target.value)} rows="2" />
          </label>
          <label className="material-field material-field-full">
            <span>Темы <em>каждая с новой строки</em></span>
            <textarea value={value.tagsText} onChange={(e) => update("tagsText", e.target.value)} rows="2" placeholder="Каждая тема с новой строки" />
          </label>
          <label className="material-field material-field-full">
            <span>Текст материала <em>каждый пункт с новой строки</em></span>
            <textarea value={value.contentText} onChange={(e) => update("contentText", e.target.value)} rows="4" required placeholder="Каждый пункт с новой строки" />
          </label>
        </div>
      </div>
      <div className="material-form-section">
        <h3 className="material-form-section-title">Параметры</h3>
        <div className="material-form-grid material-form-grid-3">
          <label className="material-field">
            <span>Порядок</span>
            <input type="number" min="1" max="10000" value={value.position} onChange={(e) => update("position", e.target.value)} required />
          </label>
          <label className="material-field">
            <span>Минут</span>
            <input type="number" min="1" max="600" value={value.estimatedMinutes} onChange={(e) => update("estimatedMinutes", e.target.value)} required />
          </label>
          <label className="material-field">
            <span>Готовность</span>
            <select value={value.reviewStatus} onChange={(e) => update("reviewStatus", e.target.value)}>
              <option value="draft">Черновик</option>
              <option value="reviewed">Готов</option>
            </select>
          </label>
          <label className="material-field material-field-check">
            <input type="checkbox" checked={value.required} onChange={(e) => update("required", e.target.checked)} />
            <span>Обязательный материал</span>
          </label>
        </div>
      </div>
      <div className="material-form-section">
        <h3 className="material-form-section-title">Аудит</h3>
        <label className="material-field material-field-full">
          <span>{editing ? "Причина изменения" : "Причина создания"} <em>не короче 10 символов</em></span>
          <textarea value={value.reason} onChange={(e) => update("reason", e.target.value)} rows="2" required minLength="10" placeholder="Кратко объясните решение" />
        </label>
      </div>
    </div>
  );
}

function payload(form) {
  const { tagsText, contentText, ...rest } = form;
  return { ...rest, position: Number(form.position), estimatedMinutes: Number(form.estimatedMinutes), tags: lines(tagsText), content: lines(contentText) };
}

function matchesQuery(item, query) {
  if (!query) return true;
  const haystack = [item.title, item.summary, item.courseTitle, item.category, item.id, ...(item.tags ?? [])]
    .join(" ")
    .toLowerCase();
  return haystack.includes(query);
}

export function LearningMaterialCatalogClient({
  initialMaterials,
  eyebrow = "База обучения",
  title = "Учебные материалы",
  description = "Добавляйте материалы, обновляйте содержание и убирайте устаревшее в архив.",
  showPublish = false,
  showPageHeader = true,
  detailBasePath = "",
}) {
  const [materials, setMaterials] = useState(initialMaterials);
  const [create, setCreate] = useState(emptyForm);
  const [edit, setEdit] = useState(null);
  const [includeArchived, setIncludeArchived] = useState(false);
  const [archiveReasons, setArchiveReasons] = useState({});
  const [query, setQuery] = useState("");
  const [state, setState] = useState({ pending: "", message: "", error: "" });

  const visibleMaterials = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return materials.filter((item) => matchesQuery(item, normalized));
  }, [materials, query]);

  async function reload(showArchived = includeArchived) {
    const response = await developmentRepository.getLearningMaterials({ includeArchived: showArchived });
    setMaterials(response.data.items);
  }

  async function submitCreate(event) {
    event.preventDefault();
    setState({ pending: "create", message: "", error: "" });
    try {
      const suffix = Date.now().toString().slice(-10);
      await developmentRepository.createLearningMaterial(payload({
        ...create,
        id: `MATERIAL-${suffix}`,
        slug: `material-${suffix}`,
        sourceMaterialKey: `material-${suffix}`,
      }));
      setCreate(emptyForm());
      await reload();
      setState({ pending: "", message: "Материал добавлен.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  function beginEdit(item) {
    setEdit({
      ...item,
      tagsText: (item.tags ?? []).join("\n"),
      contentText: (item.content ?? []).join("\n"),
      reason: "",
      expectedVersion: item.version,
    });
    setState({ pending: "", message: "", error: "" });
  }

  async function submitEdit(event) {
    event.preventDefault();
    setState({ pending: `edit-${edit.id}`, message: "", error: "" });
    try {
      const { id, status, version, createdAt, updatedAt, productRules, sourceId, ...input } = payload(edit);
      await developmentRepository.updateLearningMaterial(edit.id, input);
      setEdit(null);
      await reload();
      setState({ pending: "", message: "Изменения материала сохранены.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function archive(item) {
    setState({ pending: `archive-${item.id}`, message: "", error: "" });
    try {
      await developmentRepository.archiveLearningMaterial(item.id, {
        reason: String(archiveReasons[item.id] ?? "").trim(),
        expectedVersion: item.version,
      });
      await reload();
      setState({ pending: "", message: "Материал перемещён в архив.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function publish(item) {
    setState({ pending: `publish-${item.id}`, message: "", error: "" });
    try {
      await developmentRepository.publishLearningMaterial(item.id, {
        reason: "Публикация в учебном каталоге",
        expectedVersion: item.version,
      });
      await reload();
      setState({ pending: "", message: `Материал «${item.title}» опубликован.`, error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function toggleArchive(event) {
    const checked = event.target.checked;
    setIncludeArchived(checked);
    try {
      await reload(checked);
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  return (
    <>
      {showPageHeader && (
        <header className="page-header">
          <div>
            <span className="eyebrow">{eyebrow}</span>
            <h1>{title}</h1>
            <p>{description}</p>
          </div>
        </header>
      )}
      <div className="material-admin-layout">
        <section className="panel material-panel material-create-panel">
          <div className="material-editor-panel-head">
            <h2>Добавить материал</h2>
            <span className="material-editor-panel-hint">Новая карточка в каталоге</span>
          </div>
          <form className="material-editor-form" onSubmit={submitCreate}>
            <MaterialFields value={create} setValue={setCreate} />
            <div className="material-form-footer">
              <button className="button button-primary" disabled={state.pending === "create"}>
                {state.pending === "create" ? "Добавляем…" : "Добавить материал"}
              </button>
            </div>
          </form>
        </section>
        <section className="panel list-panel">
          <div className="section-heading">
            <div><h2>Все материалы</h2><p className="material-admin-count">{visibleMaterials.length} из {materials.length}</p></div>
            <label className="checkbox-row"><input type="checkbox" checked={includeArchived} onChange={toggleArchive} /> Показать архивные</label>
          </div>
          <label className="material-admin-search">
            <span className="sr-only">Поиск материалов</span>
            <input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Поиск по названию, курсу, темам…"
            />
          </label>
          {state.message && <div className="success-banner">{state.message}</div>}
          {state.error && <div className="error-banner">{state.error}</div>}
          <div className="material-admin-list">
            {visibleMaterials.length === 0 ? (
              <div className="material-admin-empty">Ничего не найдено</div>
            ) : visibleMaterials.map((item) => (
              <article className={`material-admin-card ${item.status === "archived" ? "is-archived" : ""} ${edit?.id === item.id ? "is-editing" : ""}`} key={item.id}>
                <div className="material-admin-heading">
                  <div>
                    <span className="eyebrow">{item.courseTitle}</span>
                    <h3>{item.title}</h3>
                  </div>
                  <div className="material-admin-badges">
                    {item.status === "archived" ? (
                      <span className="status-badge">В архиве</span>
                    ) : (
                      <span className={`status-badge material-status-${item.reviewStatus}`}>
                        {reviewStatusLabels[item.reviewStatus] ?? item.reviewStatus}
                      </span>
                    )}
                  </div>
                </div>
                <p>{item.summary}</p>
                <small>{typeLabels[item.materialType] ?? item.materialType} · {item.estimatedMinutes} мин.</small>
                {edit?.id === item.id && !detailBasePath ? (
                  <form className="material-editor-form material-edit-form" onSubmit={submitEdit}>
                    <MaterialFields value={edit} setValue={setEdit} editing />
                    <div className="material-form-footer">
                      <button className="button button-primary" disabled={state.pending === `edit-${edit.id}`}>
                        {state.pending === `edit-${edit.id}` ? "Сохраняем…" : "Сохранить изменения"}
                      </button>
                      <button type="button" className="button button-ghost" onClick={() => setEdit(null)}>Отменить</button>
                    </div>
                  </form>
                ) : item.status !== "archived" && (
                  <div className="material-admin-actions">
                    {detailBasePath ? (
                      <Link className="button button-secondary" href={`${detailBasePath}/${encodeURIComponent(item.id)}`}>Открыть карточку</Link>
                    ) : (
                      <button className="button button-secondary" type="button" onClick={() => beginEdit(item)}>Изменить</button>
                    )}
                    {showPublish && item.reviewStatus === "draft" && (
                      <button
                        className="button button-primary"
                        type="button"
                        disabled={state.pending === `publish-${item.id}`}
                        onClick={() => publish(item)}
                      >
                        {state.pending === `publish-${item.id}` ? "Публикуем…" : "Опубликовать"}
                      </button>
                    )}
                    <input
                      minLength="10"
                      value={archiveReasons[item.id] ?? ""}
                      onChange={(e) => setArchiveReasons((current) => ({ ...current, [item.id]: e.target.value }))}
                      placeholder="Почему материал больше не нужен"
                    />
                    <button className="button button-danger" type="button" disabled={state.pending === `archive-${item.id}`} onClick={() => archive(item)}>
                      {state.pending === `archive-${item.id}` ? "Архивируем…" : "Архивировать"}
                    </button>
                  </div>
                )}
              </article>
            ))}
          </div>
        </section>
      </div>
    </>
  );
}
