"use client";
import { useEffect, useMemo, useState } from "react";
import { Icon } from "./Icons";
export function NewsPageClient({ initialNews }) {
  const [query, setQuery] = useState("");
  const [importantOnly, setImportantOnly] = useState(false);
  const visible = useMemo(() => { const value = query.trim().toLowerCase(); return initialNews.filter((item) => (!importantOnly || item.important) && (!value || item.text.toLowerCase().includes(value))); }, [importantOnly, initialNews, query]);
  useEffect(() => {
    try {
      window.localStorage.setItem("wrapper-news-read-ids", JSON.stringify(initialNews.map((item) => item.id)));
      window.dispatchEvent(new CustomEvent("wrapper:news-read"));
    } catch { /* local storage may be unavailable */ }
  }, [initialNews]);
  return <main className="page">
    <header className="page-header"><div><span className="eyebrow">Команда</span><h1>Новости</h1><p>Объявления, изменения процессов и важные сообщения компании.</p></div></header>
    <section className="panel news-page-panel">
      <div className="news-page-toolbar"><label className="news-search"><Icon name="search" size={18}/><input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Поиск по новостям" aria-label="Поиск по новостям"/></label><label className="checkbox-row"><input type="checkbox" checked={importantOnly} onChange={(event) => setImportantOnly(event.target.checked)}/>Только важные</label></div>
      <div className="news-page-list">{visible.map((item) => <article key={item.id} className={`news-page-card ${item.important ? "is-important" : ""}`}><div className="news-item-meta"><span className="news-date">{item.date}</span>{item.important && <span className="news-flag">Важно</span>}</div><p>{item.text}</p></article>)}</div>
      {visible.length === 0 && <div className="news-empty"><Icon name="search" size={24}/><strong>Новостей не найдено</strong><span>Измените запрос или отключите фильтр.</span></div>}
    </section>
  </main>;
}
