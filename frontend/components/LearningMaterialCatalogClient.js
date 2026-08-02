"use client";

import Link from "next/link";
import { Fragment, useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { learningCourses, learningContentVersion } from "@/lib/learningContent";
import { Icon } from "./Icons";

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
  const [courseFilter, setCourseFilter] = useState("all");
  const [statusFilter, setStatusFilter] = useState("all");
  const [showCreate, setShowCreate] = useState(false);
  const [archiveTarget, setArchiveTarget] = useState("");
  const [state, setState] = useState({ pending: "", message: "", error: "" });

  const visibleMaterials = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return materials.filter((item) => {
      const matchesCourse = courseFilter === "all" || item.courseId === courseFilter;
      const itemStatus = item.status === "archived" ? "archived" : item.reviewStatus;
      const matchesStatus = statusFilter === "all" || itemStatus === statusFilter;
      return matchesCourse && matchesStatus && matchesQuery(item, normalized);
    });
  }, [courseFilter, materials, query, statusFilter]);

  const catalogSummary = useMemo(() => ({
    total: materials.length,
    published: materials.filter((item) => item.status !== "archived" && item.reviewStatus === "reviewed").length,
    drafts: materials.filter((item) => item.status !== "archived" && item.reviewStatus === "draft").length,
    courses: new Set(materials.map((item) => item.courseId).filter(Boolean)).size,
  }), [materials]);

  const activeFilterCount = Number(Boolean(query.trim())) + Number(courseFilter !== "all") + Number(statusFilter !== "all") + Number(includeArchived);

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
      setShowCreate(false);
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
      setArchiveTarget("");
      setArchiveReasons((current) => ({ ...current, [item.id]: "" }));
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
    if (!checked && statusFilter === "archived") setStatusFilter("all");
    try {
      await reload(checked);
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  function resetFilters() {
    setQuery("");
    setCourseFilter("all");
    setStatusFilter("all");
    if (includeArchived) {
      setIncludeArchived(false);
      reload(false).catch((error) => setState({ pending: "", message: "", error: toErrorMessage(error) }));
    }
  }

  return (
    <div className={`material-catalog-workspace ${detailBasePath ? "is-admin-catalog" : "is-inline-catalog"}`}>
      {showPageHeader && (
        <header className="page-header material-catalog-header">
          <div>
            <span className="eyebrow">{eyebrow}</span>
            <h1>{title}</h1>
            <p>{description}</p>
          </div>
          <button className="button button-primary material-create-toggle" type="button" aria-expanded={showCreate} onClick={() => setShowCreate((current) => !current)}>
            <Icon name={showCreate ? "close" : "book"} size={16} />
            {showCreate ? "Закрыть форму" : "Новый материал"}
          </button>
        </header>
      )}
      <section className="material-catalog-summary" aria-label="Сводка каталога">
        <div><span>Всего</span><strong>{catalogSummary.total}</strong></div>
        <div><span>Опубликовано</span><strong>{catalogSummary.published}</strong></div>
        <div><span>Черновики</span><strong>{catalogSummary.drafts}</strong></div>
        <div><span>Курсы</span><strong>{catalogSummary.courses}</strong></div>
      </section>

      {showCreate && (
        <section className="panel material-panel material-create-panel is-expanded">
          <div className="material-editor-panel-head">
            <div><span className="eyebrow">Новая запись</span><h2>Добавить материал</h2></div>
            <span className="material-editor-panel-hint">Заполните обязательные поля</span>
          </div>
          <form className="material-editor-form" onSubmit={submitCreate}>
            <MaterialFields value={create} setValue={setCreate} />
            <div className="material-form-footer">
              <button className="button button-primary" disabled={state.pending === "create"}>
                {state.pending === "create" ? "Добавляем…" : "Добавить материал"}
              </button>
              <button type="button" className="button button-ghost" onClick={() => setShowCreate(false)}>Отменить</button>
            </div>
          </form>
        </section>
      )}

      <section className="panel list-panel material-register-panel">
        <div className="material-register-heading">
          <div>
            <span className="eyebrow">Реестр</span>
            <h2>Все материалы</h2>
          </div>
          <p><strong>{visibleMaterials.length}</strong> из {materials.length}</p>
        </div>

        <div className="material-admin-toolbar" aria-label="Фильтры материалов">
          <label className="material-admin-search">
            <span className="sr-only">Поиск материалов</span>
            <Icon name="search" size={16} />
            <input
              value={query}
              onChange={(event) => setQuery(event.target.value)}
              placeholder="Название, курс или тема"
            />
          </label>
          <label className="material-filter-field">
            <span className="sr-only">Курс</span>
            <select value={courseFilter} onChange={(event) => setCourseFilter(event.target.value)}>
              <option value="all">Все курсы</option>
              {learningCourses.map((course) => <option key={course.id} value={course.id}>{course.title}</option>)}
            </select>
          </label>
          <label className="material-filter-field material-status-filter">
            <span className="sr-only">Статус</span>
            <select value={statusFilter} onChange={(event) => setStatusFilter(event.target.value)}>
              <option value="all">Все статусы</option>
              <option value="draft">Черновики</option>
              <option value="reviewed">Опубликованные</option>
              {includeArchived && <option value="archived">Архивные</option>}
            </select>
          </label>
          <label className="material-archive-toggle"><input type="checkbox" checked={includeArchived} onChange={toggleArchive} /> <span>Архив</span></label>
          {activeFilterCount > 0 && <button className="button button-ghost material-filter-reset" type="button" onClick={resetFilters}>Сбросить <span>{activeFilterCount}</span></button>}
        </div>

        {state.message && <div className="success-banner material-catalog-notice">{state.message}</div>}
        {state.error && <div className="error-banner material-catalog-notice">{state.error}</div>}

        {visibleMaterials.length === 0 ? (
          <div className="material-admin-empty">
            <Icon name="search" size={22} />
            <strong>Материалы не найдены</strong>
            <span>Измените запрос или сбросьте фильтры.</span>
            {activeFilterCount > 0 && <button className="button button-secondary" type="button" onClick={resetFilters}>Сбросить фильтры</button>}
          </div>
        ) : (
          <div className="material-register-scroll">
            <table className="material-register-table">
              <thead><tr><th>Материал</th><th>Тип</th><th>Темы</th><th>Статус</th><th><span className="sr-only">Действия</span></th></tr></thead>
              <tbody>
                {visibleMaterials.map((item) => (
                  <Fragment key={item.id}>
                    <tr className={`${item.status === "archived" ? "is-archived" : ""} ${edit?.id === item.id ? "is-editing" : ""}`}>
                      <td className="material-register-title">
                        <strong title={item.title}>{item.title}</strong>
                        <span title={item.courseTitle}>{item.courseTitle}</span>
                        {item.summary && <small>{item.summary}</small>}
                      </td>
                      <td><span className="material-register-type">{typeLabels[item.materialType] ?? item.materialType}</span><small>{item.estimatedMinutes} мин.</small></td>
                      <td>
                        <div className="material-register-tags">
                          {(item.tags ?? []).slice(0, 2).map((tag) => <span key={tag}>{tag}</span>)}
                          {(item.tags ?? []).length > 2 && <span>+{item.tags.length - 2}</span>}
                          {item.required && <span className="is-required">Обязательный</span>}
                        </div>
                      </td>
                      <td>
                        {item.status === "archived" ? <span className="status-badge">В архиве</span> : <span className={`status-badge material-status-${item.reviewStatus}`}>{reviewStatusLabels[item.reviewStatus] ?? item.reviewStatus}</span>}
                      </td>
                      <td className="material-register-actions">
                        {item.status !== "archived" && (detailBasePath ? (
                          <Link className="button button-secondary" href={`${detailBasePath}/${encodeURIComponent(item.id)}`}>Открыть</Link>
                        ) : (
                          <button className="button button-secondary" type="button" onClick={() => beginEdit(item)}>Изменить</button>
                        ))}
                        {item.status !== "archived" && showPublish && item.reviewStatus === "draft" && (
                          <button className="button button-primary" type="button" disabled={state.pending === `publish-${item.id}`} onClick={() => publish(item)}>
                            {state.pending === `publish-${item.id}` ? "Публикуем…" : "Опубликовать"}
                          </button>
                        )}
                        {item.status !== "archived" && <button className="button button-ghost" type="button" aria-expanded={archiveTarget === item.id} onClick={() => setArchiveTarget((current) => current === item.id ? "" : item.id)}>В архив</button>}
                      </td>
                    </tr>
                    {edit?.id === item.id && !detailBasePath && (
                      <tr className="material-register-edit-row"><td colSpan="5"><form className="material-editor-form material-edit-form" onSubmit={submitEdit}><MaterialFields value={edit} setValue={setEdit} editing /><div className="material-form-footer"><button className="button button-primary" disabled={state.pending === `edit-${edit.id}`}>{state.pending === `edit-${edit.id}` ? "Сохраняем…" : "Сохранить изменения"}</button><button type="button" className="button button-ghost" onClick={() => setEdit(null)}>Отменить</button></div></form></td></tr>
                    )}
                    {archiveTarget === item.id && item.status !== "archived" && (
                      <tr className="material-register-archive-row">
                        <td colSpan="5">
                          <div><strong>Переместить «{item.title}» в архив?</strong><span>Укажите причину — она сохранится в аудите.</span></div>
                          <input minLength="10" value={archiveReasons[item.id] ?? ""} onChange={(event) => setArchiveReasons((current) => ({ ...current, [item.id]: event.target.value }))} placeholder="Причина, не менее 10 символов" autoFocus />
                          <button className="button button-danger" type="button" disabled={state.pending === `archive-${item.id}` || String(archiveReasons[item.id] ?? "").trim().length < 10} onClick={() => archive(item)}>{state.pending === `archive-${item.id}` ? "Архивируем…" : "Подтвердить"}</button>
                          <button className="button button-ghost" type="button" onClick={() => setArchiveTarget("")}>Отмена</button>
                        </td>
                      </tr>
                    )}
                  </Fragment>
                ))}
              </tbody>
            </table>
          </div>
        )}
      </section>
    </div>
  );
}
