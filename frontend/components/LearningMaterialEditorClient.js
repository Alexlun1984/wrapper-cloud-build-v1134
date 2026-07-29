"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { learningCourses, learningContentVersion } from "@/lib/learningContent";
import { resolveMaterialMedia, withResolvedMedia } from "@/lib/learningMaterialMedia";
import { LearningMaterialDetailView } from "./LearningMaterialDetailView";
import { Icon } from "./Icons";

const typeLabels = {
  text: "Текст", video_summary: "Конспект видео", ocr_document: "Документ",
  checklist: "Чек-лист", quality_standard: "Стандарт качества", safety_instruction: "Инструкция по безопасности",
};

const lines = (value) => [...new Set(String(value).split("\n").map((item) => item.trim()).filter(Boolean))];

function courseDefaults(courseId) {
  const course = learningCourses.find((item) => item.id === courseId) ?? learningCourses[0];
  return { courseId: course.id, courseSlug: course.slug, courseTitle: course.title, category: course.category };
}

function toForm(item) {
  return {
    ...item,
    tagsText: (item.tags || []).join("\n"),
    contentText: (item.content || []).join("\n"),
    reason: "",
    expectedVersion: item.version,
    sourceVersion: item.sourceVersion || learningContentVersion,
  };
}

function MaterialFields({ value, setValue }) {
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
            <textarea value={value.summary} onChange={(e) => update("summary", e.target.value)} rows="3" />
          </label>
          <label className="material-field material-field-full">
            <span>Темы <em>каждая с новой строки</em></span>
            <textarea value={value.tagsText} onChange={(e) => update("tagsText", e.target.value)} rows="2" placeholder="СИЗ&#10;безопасность" />
          </label>
          <label className="material-field material-field-full">
            <span>Текст материала <em>каждый пункт с новой строки</em></span>
            <textarea value={value.contentText} onChange={(e) => update("contentText", e.target.value)} rows="8" required placeholder="Пункт 1&#10;Пункт 2" />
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
          <span>Причина изменения <em>не короче 10 символов</em></span>
          <textarea value={value.reason} onChange={(e) => update("reason", e.target.value)} rows="2" required minLength="10" placeholder="Кратко объясните решение" />
        </label>
      </div>
    </div>
  );
}

export function LearningMaterialEditorClient({ initialMaterial }) {
  const router = useRouter();
  const [material, setMaterial] = useState(() => withResolvedMedia(initialMaterial));
  const [form, setForm] = useState(() => toForm(initialMaterial));
  const [state, setState] = useState({ pending: "", message: "", error: "" });
  const [file, setFile] = useState(null);

  const preview = useMemo(() => {
    const draft = {
      ...material,
      ...form,
      tags: lines(form.tagsText),
      content: lines(form.contentText),
      position: Number(form.position) || material.position,
      estimatedMinutes: Number(form.estimatedMinutes) || material.estimatedMinutes,
    };
    return withResolvedMedia(draft);
  }, [material, form]);

  const media = resolveMaterialMedia(material);

  async function reload() {
    const response = await developmentRepository.getLearningMaterial(material.id);
    const next = withResolvedMedia(response.data);
    setMaterial(next);
    setForm(toForm(next));
    setFile(null);
  }

  async function save(event) {
    event.preventDefault();
    setState({ pending: "save", message: "", error: "" });
    try {
      const { id, status, version, createdAt, updatedAt, tagsText, contentText, media, mediaFileName, mediaRelativePath, mediaContentType, mediaSizeBytes, mediaDurationSeconds, productRules, sourceId, ...rest } = form;
      await developmentRepository.updateLearningMaterial(material.id, {
        ...rest,
        position: Number(form.position),
        estimatedMinutes: Number(form.estimatedMinutes),
        tags: lines(form.tagsText),
        content: lines(form.contentText),
        expectedVersion: material.version,
      });
      await reload();
      setState({ pending: "", message: "Изменения сохранены.", error: "" });
      router.refresh();
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function publish() {
    setState({ pending: "publish", message: "", error: "" });
    try {
      await developmentRepository.publishLearningMaterial(material.id, {
        reason: "Публикация в учебном каталоге",
        expectedVersion: material.version,
      });
      await reload();
      setState({ pending: "", message: "Материал опубликован.", error: "" });
      router.refresh();
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function archive() {
    const reason = window.prompt("Почему материал больше не нужен? (мин. 10 символов)");
    if (!reason || reason.trim().length < 10) return;
    setState({ pending: "archive", message: "", error: "" });
    try {
      await developmentRepository.archiveLearningMaterial(material.id, { reason: reason.trim(), expectedVersion: material.version });
      setState({ pending: "", message: "Материал в архиве.", error: "" });
      router.push("/admin/catalog");
      router.refresh();
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function uploadMedia(event) {
    event.preventDefault();
    if (!file) {
      setState({ pending: "", message: "", error: "Выберите видеофайл." });
      return;
    }
    setState({ pending: "upload", message: "", error: "" });
    try {
      await developmentRepository.uploadLearningMaterialMedia(material.id, {
        file,
        expectedVersion: material.version,
        reason: "Загрузка видеоматериала администратором",
      });
      await reload();
      setState({ pending: "", message: "Видео загружено.", error: "" });
      router.refresh();
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  async function clearMedia() {
    if (!window.confirm("Удалить загруженное видео у этого материала?")) return;
    setState({ pending: "clear-media", message: "", error: "" });
    try {
      await developmentRepository.clearLearningMaterialMedia(material.id, {
        reason: "Удаление загруженного видеоматериала",
        expectedVersion: material.version,
      });
      await reload();
      setState({ pending: "", message: "Видео удалено.", error: "" });
      router.refresh();
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  return (
    <main className="page material-editor-page">
      <div className="breadcrumb">
        <Link href="/admin">Админ</Link>
        <Icon name="chevron" size={14} />
        <Link href="/admin/catalog">Материалы</Link>
        <Icon name="chevron" size={14} />
        <span>{material.title}</span>
      </div>

      <header className="page-header material-editor-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Редактирование материала</h1>
          <p>Слева — как видит сотрудник. Справа — поля, медиа и публикация.</p>
        </div>
        <div className="material-editor-toolbar">
          {material.reviewStatus === "draft" && material.status !== "archived" && (
            <button type="button" className="button button-primary" disabled={Boolean(state.pending)} onClick={publish}>
              {state.pending === "publish" ? "Публикуем…" : "Опубликовать"}
            </button>
          )}
          {material.status !== "archived" && (
            <button type="button" className="button button-ghost" disabled={Boolean(state.pending)} onClick={archive}>
              {state.pending === "archive" ? "Архивируем…" : "В архив"}
            </button>
          )}
        </div>
      </header>

      {state.message && <div className="success-banner">{state.message}</div>}
      {state.error && <div className="error-banner">{state.error}</div>}

      <div className="material-editor-layout">
        <section className="panel material-editor-preview">
          <div className="material-editor-panel-head">
            <h2>Превью</h2>
            <span className="material-editor-panel-hint">Карточка сотрудника</span>
          </div>
          <LearningMaterialDetailView material={preview} media={resolveMaterialMedia(preview)} showAside={false} />
        </section>

        <section className="material-editor-forms">
          <div className="panel material-editor-panel">
            <div className="material-editor-panel-head">
              <h2>Поля материала</h2>
              <span className="material-editor-panel-hint">v{material.version}</span>
            </div>
            <form className="material-editor-form" onSubmit={save}>
              <MaterialFields value={form} setValue={setForm} />
              <div className="material-form-footer">
                <button className="button button-primary" disabled={state.pending === "save"}>
                  {state.pending === "save" ? "Сохраняем…" : "Сохранить изменения"}
                </button>
              </div>
            </form>
          </div>

          <div className="panel material-editor-panel">
            <div className="material-editor-panel-head">
              <h2>Медиа</h2>
              <span className="material-editor-panel-hint">MP4 · WebM · MKV · MOV · до 500 МБ</span>
            </div>

            <div className={`material-media-status ${media ? "has-file" : "is-empty"}`}>
              {media ? (
                <>
                  <Icon name="card" size={18} />
                  <div>
                    <strong>{media.fileName}</strong>
                    <small>{media.source === "unicraft" ? "Каталог Unicraft" : "Загруженный файл"}</small>
                  </div>
                </>
              ) : (
                <>
                  <Icon name="spark" size={18} />
                  <div>
                    <strong>Видео не привязано</strong>
                    <small>Загрузите файл или оставьте текст без ролика</small>
                  </div>
                </>
              )}
            </div>

            <form className="material-media-form" onSubmit={uploadMedia}>
              <label className="material-file-drop">
                <input
                  type="file"
                  accept="video/mp4,video/webm,video/x-matroska,video/quicktime,.mp4,.webm,.mkv,.mov"
                  onChange={(e) => setFile(e.target.files?.[0] ?? null)}
                />
                <span className="material-file-drop-title">{file ? file.name : "Выберите видеофайл"}</span>
                <span className="material-file-drop-hint">{file ? `${Math.max(1, Math.round(file.size / (1024 * 1024)))} МБ` : "Нажмите, чтобы открыть проводник"}</span>
              </label>
              <div className="material-form-footer">
                <button className="button button-primary" disabled={!file || state.pending === "upload"}>
                  {state.pending === "upload" ? "Загружаем…" : media?.source === "upload" ? "Заменить видео" : "Загрузить видео"}
                </button>
                {media?.source === "upload" && (
                  <button type="button" className="button button-ghost" disabled={state.pending === "clear-media"} onClick={clearMedia}>
                    {state.pending === "clear-media" ? "Удаляем…" : "Удалить файл"}
                  </button>
                )}
              </div>
            </form>
          </div>
        </section>
      </div>
    </main>
  );
}
