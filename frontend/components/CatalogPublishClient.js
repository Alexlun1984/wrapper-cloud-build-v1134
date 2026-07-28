"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { Icon } from "./Icons";
import { ToastNotice } from "./ToastNotice";

export function CatalogPublishClient({ initialMaterials, initialCourses }) {
  const [materials, setMaterials] = useState(initialMaterials.filter((item) => item.reviewStatus === "draft"));
  const [courses, setCourses] = useState(initialCourses.filter((item) => item.status !== "active"));
  const [message, setMessage] = useState("");
  const [pendingId, setPendingId] = useState(null);

  async function publishMaterial(item) {
    const reason = "Публикация в учебном каталоге";
    setPendingId(item.id);
    setMessage("");
    try {
      await developmentRepository.publishLearningMaterial(item.id, { reason, expectedVersion: item.version });
      setMaterials((current) => current.filter((entry) => entry.id !== item.id));
      setMessage(`Материал «${item.title}» опубликован.`);
    } catch (error) {
      setMessage(error.message ?? "Не удалось опубликовать материал.");
    } finally {
      setPendingId(null);
    }
  }

  async function publishCourse(item) {
    const reason = "Публикация в учебном каталоге";
    setPendingId(item.id);
    setMessage("");
    try {
      await developmentRepository.publishLearningCourse(item.id, { reason, expectedVersion: item.version });
      setCourses((current) => current.filter((entry) => entry.id !== item.id));
      setMessage(`Курс «${item.title}» опубликован.`);
    } catch (error) {
      setMessage(error.message ?? "Не удалось опубликовать курс.");
    } finally {
      setPendingId(null);
    }
  }

  return (
    <main className="page">
      <header className="page-header catalog-publish-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Публикация</h1>
          <p>Проверьте готовые материалы и курсы перед добавлением в каталог.</p>
        </div>
        <div className="catalog-publish-summary" aria-label="Очередь публикации">
          <span><strong>{materials.length}</strong> материалов</span>
          <span><strong>{courses.length}</strong> курсов</span>
        </div>
      </header>

      <ToastNotice message={message} kind={message.startsWith("Не удалось") ? "error" : "success"} onClose={() => setMessage("")} />

      <div className="catalog-publish-layout">
        <PublishSection
          title="Материалы-черновики"
          description="Статьи, инструкции и видео, ожидающие публикации"
          items={materials}
          emptyText="Черновиков нет"
          getMeta={(item) => item.courseTitle || "Без курса"}
          pendingId={pendingId}
          onPublish={publishMaterial}
        />
        <PublishSection
          title="Курсы к публикации"
          description="Готовые курсы, ещё не доступные сотрудникам"
          items={courses}
          emptyText="Все курсы опубликованы"
          getMeta={() => "Курс · Черновик"}
          pendingId={pendingId}
          onPublish={publishCourse}
        />
      </div>
    </main>
  );
}

function PublishSection({ title, description, items, emptyText, getMeta, pendingId, onPublish }) {
  return (
    <section className="panel catalog-publish-panel">
      <div className="section-heading catalog-publish-heading">
        <div><h2>{title}</h2><p>{description}</p></div>
        <span className="catalog-publish-count">{items.length}</span>
      </div>
      {items.length === 0 ? (
        <div className="catalog-publish-empty"><Icon name="check" size={22} /><span>{emptyText}</span></div>
      ) : (
        <ul className="catalog-publish-list">
          {items.map((item) => (
            <li key={item.id} className="catalog-publish-row">
              <div className="catalog-publish-main">
                <strong>{item.title}</strong>
                <small>{getMeta(item)}</small>
              </div>
              <span className="status-badge">Ожидает</span>
              <button type="button" className="button button-primary catalog-publish-button" disabled={pendingId !== null} onClick={() => onPublish(item)}>
                {pendingId === item.id ? "Публикуем…" : "Опубликовать"}
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  );
}