"use client";

import { useMemo, useState } from "react";
import { AuditListClient } from "@/components/AuditListClient";
import { developmentRepository } from "@/lib/api/repository";

export function AuditAdminClient({ initialEvents }) {
  const [events, setEvents] = useState(initialEvents);
  const [actorRole, setActorRole] = useState("");
  const [from, setFrom] = useState("");
  const [to, setTo] = useState("");
  const [message, setMessage] = useState("");

  const filtered = useMemo(() => events.filter((event) => {
    if (actorRole && event.actor.role !== actorRole) return false;
    if (from && event.occurredAt < from) return false;
    if (to && event.occurredAt > to) return false;
    return true;
  }), [events, actorRole, from, to]);

  async function reload() {
    const response = await developmentRepository.getAuditEvents({ actorRole, from, to, limit: 200 });
    setEvents(response.data.items);
  }

  async function exportJson() {
    setMessage("");
    try {
      const payload = await developmentRepository.exportAuditEvents({ actorRole, from, to, limit: 1000 });
      const blob = new Blob([JSON.stringify(payload, null, 2)], { type: "application/json" });
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = "audit-events.json";
      link.click();
      URL.revokeObjectURL(url);
    } catch (error) {
      setMessage(error.message ?? "Не удалось экспортировать журнал.");
    }
  }

  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Расширенный аудит</h1>
          <p>Фильтры по роли актора и периоду, экспорт JSON.</p>
        </div>
      </header>
      <section className="panel onboarding-form">
        <label>Роль актора<select value={actorRole} onChange={(e) => setActorRole(e.target.value)}>
          <option value="">Все</option>
          <option value="employee">Сотрудник</option>
          <option value="master">Мастер</option>
          <option value="hr">HR</option>
          <option value="admin">Администратор</option>
        </select></label>
        <label>С<input type="datetime-local" value={from} onChange={(e) => setFrom(e.target.value ? new Date(e.target.value).toISOString() : "")} /></label>
        <label>По<input type="datetime-local" value={to} onChange={(e) => setTo(e.target.value ? new Date(e.target.value).toISOString() : "")} /></label>
        <div className="button-row">
          <button type="button" className="button" onClick={reload}>Применить</button>
          <button type="button" className="button button-primary" onClick={exportJson}>Экспорт JSON</button>
        </div>
      </section>
      {message && <div className="form-notice">{message}</div>}
      <AuditListClient initialEvents={filtered} />
    </main>
  );
}
