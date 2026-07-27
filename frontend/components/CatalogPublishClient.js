"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";

export function CatalogPublishClient({ initialMaterials, initialCourses }) {
  const [materials, setMaterials] = useState(initialMaterials.filter((item) => item.reviewStatus === "draft"));
  const [courses, setCourses] = useState(initialCourses.filter((item) => item.status !== "active"));
  const [message, setMessage] = useState("");

  async function publishMaterial(item) {
    const reason = window.prompt("Укажите основание публикации (не короче 10 символов):");
    if (!reason) return;
    try {
      await developmentRepository.publishLearningMaterial(item.id, { reason, expectedVersion: item.version });
      setMaterials((current) => current.filter((entry) => entry.id !== item.id));
      setMessage(`Материал «${item.title}» опубликован.`);
    } catch (error) {
      setMessage(error.message ?? "Не удалось опубликовать материал.");
    }
  }

  async function publishCourse(item) {
    const reason = window.prompt("Укажите основание публикации (не короче 10 символов):");
    if (!reason) return;
    try {
      await developmentRepository.publishLearningCourse(item.id, { reason, expectedVersion: item.version });
      setCourses((current) => current.filter((entry) => entry.id !== item.id));
      setMessage(`Курс «${item.title}» опубликован.`);
    } catch (error) {
      setMessage(error.message ?? "Не удалось опубликовать курс.");
    }
  }

  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Публикация каталога</h1>
          <p>Очередь черновиков материалов и неопубликованных курсов.</p>
        </div>
      </header>
      {message && <div className="form-notice">{message}</div>}
      <section className="panel">
        <h2>Материалы-черновики</h2>
        {materials.length === 0 ? <p>Черновиков нет.</p> : (
          <ul className="simple-list">
            {materials.map((item) => (
              <li key={item.id}>
                <span>{item.title}</span>
                <small>{item.courseTitle}</small>
                <button type="button" className="button button-primary" onClick={() => publishMaterial(item)}>Опубликовать</button>
              </li>
            ))}
          </ul>
        )}
      </section>
      <section className="panel">
        <h2>Курсы к публикации</h2>
        {courses.length === 0 ? <p>Все курсы опубликованы.</p> : (
          <ul className="simple-list">
            {courses.map((item) => (
              <li key={item.id}>
                <span>{item.title}</span>
                <small>{item.status}</small>
                <button type="button" className="button button-primary" onClick={() => publishCourse(item)}>Опубликовать</button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </main>
  );
}
