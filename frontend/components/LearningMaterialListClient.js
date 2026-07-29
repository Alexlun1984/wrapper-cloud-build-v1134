"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { learningMaterialHref } from "@/lib/learningMaterials";
import { Icon } from "./Icons";

export function LearningMaterialListClient({ materials }) {
  const [query, setQuery] = useState("");
  const [courseId, setCourseId] = useState("all");
  const courses = useMemo(
    () => [...new Map(materials.map((item) => [item.courseId, item.courseTitle])).entries()],
    [materials],
  );
  const visible = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return materials.filter((item) => {
      if (courseId !== "all" && item.courseId !== courseId) return false;
      const searchable = [
        item.title,
        item.summary,
        item.courseTitle,
        item.category,
        ...(item.tags || []),
      ].join(" ").toLowerCase();
      return !normalized || searchable.includes(normalized);
    });
  }, [courseId, materials, query]);

  return (
    <>
      <section className="list-toolbar panel learning-toolbar">
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Поиск учебного материала</span>
          <input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Название, тема или ключевое слово"
          />
        </label>
        <label className="audit-select">
          <span className="sr-only">Учебный раздел</span>
          <select value={courseId} onChange={(event) => setCourseId(event.target.value)}>
            <option value="all">Все разделы</option>
            {courses.map(([id, title]) => <option key={id} value={id}>{title}</option>)}
          </select>
        </label>
        <span className="result-count">Найдено: <strong>{visible.length}</strong></span>
      </section>

      {visible.length ? (
        <section className="material-list" aria-label="Учебные материалы">
          {visible.map((material) => (
            <Link className="material-list-item panel" href={learningMaterialHref(material)} key={material.id}>
              <div className="material-list-index">{String(material.position).padStart(2, "0")}</div>
              <div className="material-list-main">
                <div className="material-list-meta">
                  <span>{material.courseTitle}</span>
                  <span>{material.materialType === "text" ? "Текст" : material.materialType}</span>
                  <span>{material.estimatedMinutes} мин</span>
                </div>
                <h2>{material.title}</h2>
                <p>{material.summary}</p>
                <div className="learning-tags">
                  {material.tags.slice(0, 3).map((tag) => <span key={tag}>{tag}</span>)}
                </div>
              </div>
              <span className="material-list-arrow" aria-hidden="true"><Icon name="arrow" size={18} /></span>
            </Link>
          ))}
        </section>
      ) : (
        <section className="empty-inline panel learning-empty">
          <Icon name="search" size={24} />
          <strong>Материалы не найдены</strong>
          <span>Измените запрос или выберите другой раздел.</span>
        </section>
      )}
    </>
  );
}
