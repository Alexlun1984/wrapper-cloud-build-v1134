"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { Icon } from "./Icons";

export function LearningCatalogClient({ courses }) {
  const [query, setQuery] = useState("");
  const [category, setCategory] = useState("all");
  const categories = useMemo(() => [...new Set(courses.map((course) => course.category))], [courses]);
  const visible = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return courses.filter((course) => {
      if (category !== "all" && course.category !== category) return false;
      const searchable = [course.title, course.summary, course.category, ...course.tags].join(" ").toLowerCase();
      return !normalized || searchable.includes(normalized);
    });
  }, [category, courses, query]);

  return (
    <>
      <section className="list-toolbar panel learning-toolbar">
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Поиск в базе обучения</span>
          <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Тема, операция или инструмент" />
        </label>
        <label className="audit-select">
          <span className="sr-only">Категория материала</span>
          <select value={category} onChange={(event) => setCategory(event.target.value)}>
            <option value="all">Все категории</option>
            {categories.map((item) => <option key={item} value={item}>{item}</option>)}
          </select>
        </label>
        <span className="result-count">Найдено: <strong>{visible.length}</strong></span>
      </section>

      {visible.length > 0 ? (
        <section className="learning-grid" aria-label="Учебные разделы">
          {visible.map((course) => {
            const sourceIndex = courses.findIndex((item) => item.id === course.id);
            return (
              <Link className="learning-card panel" href={`/learning/${course.slug}`} key={course.id}>
                <div className="learning-card-top">
                  <span className="learning-card-number">{String(sourceIndex + 1).padStart(2, "0")}</span>
                  <span className="learning-ready">Материал готов</span>
                </div>
                <span className="eyebrow">{course.category}</span>
                <h2>{course.title}</h2>
                <p>{course.summary}</p>
                <div className="learning-tags">
                  {course.tags.map((tag) => <span key={tag}>{tag}</span>)}
                </div>
                <span className="learning-card-link">Открыть раздел <Icon name="arrow" size={16} /></span>
              </Link>
            );
          })}
        </section>
      ) : (
        <section className="empty-inline panel learning-empty"><Icon name="search" size={24} /><strong>Материалы не найдены</strong><span>Измените запрос или выберите другую категорию.</span></section>
      )}
    </>
  );
}
