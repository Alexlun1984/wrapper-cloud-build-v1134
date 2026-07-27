"use client";

import { useState } from "react";
import { addNews } from "@/lib/newsStore";

export function NewsAdminForm() {
  const [text, setText] = useState("");
  const [important, setImportant] = useState(false);
  const [message, setMessage] = useState("");

  function submit(event) {
    event.preventDefault();
    if (!text.trim()) return;
    addNews({ text, important });
    setText("");
    setImportant(false);
    setMessage("Новость опубликована.");
  }

  return (
    <section className="panel news-panel">
      <div className="section-heading"><div><h2>Добавить новость</h2></div></div>
      <form className="stage-form" onSubmit={submit}>
        <div className="stage-form-grid">
          <label className="stage-form-wide">Текст новости
            <textarea value={text} onChange={(e) => { setText(e.target.value); setMessage(""); }} rows="3" required placeholder="О чём сообщить всем ролям" />
          </label>
          <label className="checkbox-row"><input type="checkbox" checked={important} onChange={(e) => setImportant(e.target.checked)} /> Важно</label>
        </div>
        <button className="button button-primary">Опубликовать</button>
      </form>
      {message && <div className="success-banner">{message}</div>}
    </section>
  );
}
