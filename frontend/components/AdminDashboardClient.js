"use client";

import Link from "next/link";

export function AdminDashboardClient({ stats, recentAudit }) {
  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Обзор платформы</h1>
          <p>Счётчики, черновики к публикации и последние события аудита.</p>
        </div>
      </header>
      <div className="admin-stats">
        <div className="admin-stat-card"><span>Пользователи</span><strong>{stats.users}</strong></div>
        <div className="admin-stat-card"><span>Черновики материалов</span><strong>{stats.draftMaterials}</strong></div>
        <div className="admin-stat-card"><span>Новости</span><strong>{stats.news}</strong></div>
      </div>
      <section className="panel">
        <div className="panel-heading"><strong>Последние события</strong><Link href="/admin/audit">Все события</Link></div>
        <ul className="simple-list">
          {recentAudit.map((event) => (
            <li key={event.eventId}>
              <span>{event.action}</span>
              <small>{event.actor.displayName || event.actor.id} · {event.occurredAt}</small>
            </li>
          ))}
        </ul>
      </section>
      {stats.draftMaterials > 0 && (
        <section className="panel">
          <p>Есть материалы, ожидающие публикации.</p>
          <Link className="button button-primary" href="/admin/catalog">Открыть очередь публикации</Link>
        </section>
      )}
    </main>
  );
}
