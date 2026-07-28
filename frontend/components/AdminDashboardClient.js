"use client";

import Link from "next/link";

export function AdminDashboardClient({ stats, recentAudit }) {
  return (
    <main className="page admin-dashboard-page">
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
      <div className="admin-dashboard-grid">
        <section className="panel admin-audit-preview">
          <div className="panel-heading"><strong>Последние события</strong><Link href="/audit">Все события</Link></div>
          <ul className="simple-list">
            {recentAudit.map((event) => (
              <li key={event.eventId}>
                <span>{event.action}</span>
                <small>{event.actor.displayName || event.actor.id} · {event.occurredAt}</small>
              </li>
            ))}
          </ul>
        </section>
        <section className="panel admin-publication-queue">
          <span className="eyebrow">Публикация</span>
          <strong>{stats.draftMaterials > 0 ? `${stats.draftMaterials} ожидают проверки` : "Очередь пуста"}</strong>
          <p>{stats.draftMaterials > 0 ? "Проверьте черновики и опубликуйте готовые материалы." : "Новых материалов для проверки пока нет."}</p>
          <Link className="button button-primary" href="/admin/catalog">Открыть очередь</Link>
        </section>
      </div>
    </main>
  );
}
