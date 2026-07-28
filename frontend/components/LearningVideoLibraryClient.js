"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { learningMaterialHref } from "@/lib/learningMaterials";
import { Icon } from "./Icons";

function formatDuration(totalSeconds) {
  if (!Number.isFinite(totalSeconds) || totalSeconds <= 0) return null;
  const seconds = Math.round(totalSeconds);
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  const remainder = seconds % 60;
  return hours > 0
    ? `${hours}:${String(minutes).padStart(2, "0")}:${String(remainder).padStart(2, "0")}`
    : `${minutes}:${String(remainder).padStart(2, "0")}`;
}

function groupByCourse(materials) {
  const groups = new Map();
  for (const material of materials) {
    if (!groups.has(material.courseId)) {
      groups.set(material.courseId, { courseId: material.courseId, courseTitle: material.courseTitle, items: [] });
    }
    groups.get(material.courseId).items.push(material);
  }
  for (const group of groups.values()) group.items.sort((a, b) => a.position - b.position);
  return [...groups.values()];
}

function VideoRow({ material, showCourse = false }) {
  return (
    <Link className="video-row" href={learningMaterialHref(material)}>
      <span className="video-row-index">{String(material.position).padStart(2, "0")}</span>
      <Icon name="video" size={14} className="video-row-icon" />
      <span className="video-row-title">
        {material.title}
        {showCourse && <span className="video-row-course"> · {material.courseTitle}</span>}
      </span>
      <span className="video-row-size" aria-label={`Продолжительность ${formatDuration(material.media?.durationSeconds)}`}>
        {formatDuration(material.media?.durationSeconds)}
      </span>
      <Icon name="chevron" size={14} className="video-row-arrow" />
    </Link>
  );
}

export function LearningVideoLibraryClient({ materials }) {
  const [query, setQuery] = useState("");
  const groups = useMemo(() => groupByCourse(materials), [materials]);

  const normalized = query.trim().toLowerCase();
  const searching = normalized.length > 0;
  const searchResults = useMemo(() => {
    if (!searching) return [];
    return materials.filter((item) =>
      [item.title, item.courseTitle].join(" ").toLowerCase().includes(normalized),
    );
  }, [materials, normalized, searching]);

  return (
    <>
      <section className="list-toolbar panel learning-toolbar">
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Поиск видеоурока</span>
          <input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Название урока или курс"
          />
        </label>
        <span className="result-count">
          {searching ? <>Найдено: <strong>{searchResults.length}</strong></> : <><strong>{materials.length}</strong> видео в {groups.length} курсах</>}
        </span>
      </section>

      {searching ? (
        searchResults.length ? (
          <section className="panel video-course-list video-search-results" aria-label="Результаты поиска видео">
            {searchResults.map((material) => (
              <VideoRow key={material.id} material={material} showCourse />
            ))}
          </section>
        ) : (
          <section className="empty-inline panel learning-empty">
            <Icon name="search" size={24} />
            <strong>Видео не найдены</strong>
            <span>Измените запрос.</span>
          </section>
        )
      ) : (
        <div className="video-library">
          {groups.map((group) => (
            <details className="video-course panel" key={group.courseId}>
              <summary className="video-course-summary">
                <span className="video-course-summary-title">
                  <Icon name="chevron" size={14} className="video-course-chevron" />
                  {group.courseTitle}
                </span>
                <span className="video-course-count">{group.items.length}</span>
              </summary>
              <div className="video-course-list">
                {group.items.map((material) => (
                  <VideoRow key={material.id} material={material} />
                ))}
              </div>
            </details>
          ))}
        </div>
      )}
    </>
  );
}
