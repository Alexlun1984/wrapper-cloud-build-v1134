"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";

export function NewsAdminClient({ initialNews }) {
  const [items, setItems] = useState(initialNews);
  const [text, setText] = useState("");
  const [important, setImportant] = useState(false);
  const [reason, setReason] = useState("");
  const [message, setMessage] = useState("");

  async function publish(event) {
    event.preventDefault();
    setMessage("");
    try {
      await developmentRepository.createNews({ text, important, reason });
      const response = await developmentRepository.getNews({ includeArchived: true });
      setItems(response.data.items);
      setText("");
      setImportant(false);
      setReason("");
      setMessage("Новость опубликована.");
    } catch (error) {
      setMessage(error.message ?? "Не удалось сохранить новость.");
    }
  }

  async function archive(item) {
    const archiveReason = window.prompt("Укажите основание архивации (не короче 10 символов):");
    if (!archiveReason) return;
    try {
      await developmentRepository.archiveNews(item.id, { reason: archiveReason, expectedVersion: item.version });
      const response = await developmentRepository.getNews({ includeArchived: true });
      setItems(response.data.items);
      setMessage("Новость перенесена в архив.");
    } catch (error) {
      setMessage(error.message ?? "Не удалось архивировать новость.");
    }
  }

  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Новости</h1>
          <p>Централизованная лента объявлений для всех ролей.</p>
        </div>
      </header>

      <div className="news-admin-layout">
        <section className="panel news-panel">
          <div className="section-heading"><div><h2>Добавить новость</h2></div></div>
          <form className="stage-form" onSubmit={publish}>
            <div className="stage-form-grid">
              <label className="stage-form-wide">
                Текст новости
                <textarea
                  value={text}
                  onChange={(e) => { setText(e.target.value); setMessage(""); }}
                  rows={3}
                  required
                  placeholder="О чём сообщить всем ролям"
                />
              </label>
              <label className="checkbox-row">
                <input type="checkbox" checked={important} onChange={(e) => setImportant(e.target.checked)} />
                Важно
              </label>
              <label className="stage-form-wide">
                Основание
                <textarea
                  value={reason}
                  onChange={(e) => setReason(e.target.value)}
                  rows={2}
                  required
                  placeholder="Почему публикуете это сообщение"
                />
              </label>
            </div>
            <button className="button button-primary" type="submit">Опубликовать</button>
          </form>
          {message && <div className="success-banner">{message}</div>}
        </section>

        <section className="panel list-panel">
          <div className="section-heading"><div><h2>Опубликованные новости</h2></div></div>
          <ul className="news-list news-admin-list">
            {items.map((item) => (
              <li key={item.id} className={`news-item ${item.status === "archived" ? "is-archived" : ""}`}>
                <div className="news-item-meta">
                  <span className="news-date">{item.date}</span>
                  {item.important && <span className="news-flag">Важно</span>}
                  {item.status === "archived" && <span className="status-badge">В архиве</span>}
                </div>
                <p>{item.text}</p>
                {item.status !== "archived" && (
                  <div className="news-admin-actions">
                    <button type="button" className="button button-secondary" onClick={() => archive(item)}>
                      В архив
                    </button>
                  </div>
                )}
              </li>
            ))}
          </ul>
        </section>
      </div>
    </main>
  );
}
