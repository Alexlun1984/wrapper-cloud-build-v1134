"use client";

import Link from "next/link";

export function AdminDashboardClient({ stats, recentAudit }) {
  return (
    <main className="page admin-dashboard-page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Обзор платформы</h1>
          <p>Счётчики, черновики материалов и последние события аудита.</p>
        </div>
        <Link className="button button-primary" href="/admin/analytics">Подробная аналитика</Link>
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
          <span className="eyebrow">Материалы</span>
          <strong>{stats.draftMaterials > 0 ? `${stats.draftMaterials} черновиков` : "Черновиков нет"}</strong>
          <p>{stats.draftMaterials > 0 ? "Откройте каталог, отредактируйте и опубликуйте готовые материалы." : "Все активные материалы уже опубликованы."}</p>
          <Link className="button button-primary" href="/admin/catalog">Открыть материалы</Link>
        </section>
      </div>
    </main>
  );
}
