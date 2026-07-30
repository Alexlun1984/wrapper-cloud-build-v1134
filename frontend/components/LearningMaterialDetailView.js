const typeLabels = {
  video_summary: "Видео",
  ocr_document: "Документ (OCR)",
  checklist: "Практика",
  text: "Текст",
  quality_standard: "Стандарт качества",
  safety_instruction: "Инструкция по безопасности",
};

export function LearningMaterialDetailView({ material, media, showAside = true }) {
  if (!material) return null;
  const resolvedMedia = media ?? material.media ?? null;
  const showVideo = Boolean(resolvedMedia?.href) && (material.materialType === "video_summary" || resolvedMedia);

  return (
    <div className={`learning-detail-layout material-detail-view${showAside ? "" : " learning-detail-layout-wide"}`}>
      <article className="learning-content">
        <header className={`learning-detail-header material-detail-header${showAside ? "" : " material-detail-header-solo"}`}>
          <div>
            <span className="eyebrow">{material.category} · {material.courseTitle}</span>
            <h1>{material.title}</h1>
            <p>{material.summary}</p>
            <div className="material-detail-badges">
              <span>{typeLabels[material.materialType] ?? "Материал"}</span>
              <span>{material.estimatedMinutes} мин</span>
              {material.required && <span>Обязательный</span>}
              <span>{material.reviewStatus === "reviewed" ? "Опубликован" : material.reviewStatus === "retired" ? "Снят" : "Черновик"}</span>
              {material.status === "archived" && <span>В архиве</span>}
            </div>
          </div>
        </header>

        {showVideo && (
          <section className="learning-section panel">
            <div className="learning-section-heading">
              <span>▶</span>
              <h2>Видеоурок</h2>
            </div>
            <video
              key={resolvedMedia.href}
              className="material-preview-video"
              controls
              preload="metadata"
              src={resolvedMedia.href}
            >
              Ваш браузер не поддерживает воспроизведение видео.
            </video>
            <p className="material-aside-copy">
              {resolvedMedia.source === "upload" ? "Загруженный файл" : "Локальный файл"}: {resolvedMedia.fileName}
            </p>
          </section>
        )}

        <section className="learning-section panel">
          <div className="learning-section-heading">
            <span>01</span>
            <h2>Содержание</h2>
          </div>
          {material.documentSections ? (
            <div className="learning-document">
              {material.documentSections.map((section) => (
                <section key={section.heading}>
                  <h3>{section.heading}</h3>
                  {(section.paragraphs || []).map((paragraph) => <p key={paragraph}>{paragraph}</p>)}
                </section>
              ))}
            </div>
          ) : material.materialType === "ocr_document" ? (
            <div className="learning-document">
              {(material.content || []).map((item) => <p key={item}>{item}</p>)}
            </div>
          ) : (
            <ul className="learning-list">
              {(material.content || []).map((item) => <li key={item}>{item}</li>)}
            </ul>
          )}
        </section>
      </article>

      {showAside && (
        <aside className="learning-aside panel">
          <h2>Сведения</h2>
          <dl className="material-aside-meta">
            <div><dt>Курс</dt><dd>{material.courseTitle}</dd></div>
            <div><dt>Тип</dt><dd>{typeLabels[material.materialType] ?? material.materialType}</dd></div>
            <div><dt>Порядок</dt><dd>{material.position}</dd></div>
            <div><dt>Версия</dt><dd>{material.version}</dd></div>
            {(material.tags || []).length > 0 && (
              <div><dt>Темы</dt><dd>{material.tags.join(", ")}</dd></div>
            )}
          </dl>
        </aside>
      )}
    </div>
  );
}
