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
    <section className="learning-catalog-workspace">
      <div className="panel learning-compact-toolbar">
        <label className="search-field learning-compact-search">
          <Icon name="search" size={18} />
          <span className="sr-only">Поиск в базе обучения</span>
          <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Тема, операция или инструмент" />
        </label>
        <span className="result-count">Найдено: <strong>{visible.length}</strong></span>
      </div>

      <div className="learning-category-chips" role="group" aria-label="Категории обучения">
        <button type="button" className={category === "all" ? "is-active" : ""} onClick={() => setCategory("all")}>Все <span>{courses.length}</span></button>
        {categories.map((item) => {
          const count = courses.filter((course) => course.category === item).length;
          return <button type="button" className={category === item ? "is-active" : ""} key={item} onClick={() => setCategory(item)}>{item} <span>{count}</span></button>;
        })}
      </div>

      {visible.length ? (
        <div className="panel learning-compact-list" aria-label="Учебные разделы">
          {visible.map((course) => {
            const sourceIndex = courses.findIndex((item) => item.id === course.id);
            return (
              <Link className="learning-compact-row" href={`/learning/${course.slug}`} key={course.id}>
                <span className="learning-compact-number">{String(sourceIndex + 1).padStart(2, "0")}</span>
                <div className="learning-compact-copy">
                  <span className="eyebrow">{course.category}</span>
                  <strong>{course.title}</strong>
                  <small>{course.summary}</small>
                </div>
                <div className="learning-compact-tags">{course.tags.slice(0, 2).map((tag) => <span key={tag}>{tag}</span>)}</div>
                <span className="learning-compact-ready"><Icon name="check" size={14} /> Готово</span>
                <Icon className="learning-compact-arrow" name="chevron" size={17} />
              </Link>
            );
          })}
        </div>
      ) : (
        <section className="empty-inline panel learning-empty"><Icon name="search" size={24} /><strong>Материалы не найдены</strong><span>Измените запрос или выберите другую категорию.</span></section>
      )}
    </section>
  );
}
