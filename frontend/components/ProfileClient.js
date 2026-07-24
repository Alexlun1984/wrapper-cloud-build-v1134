"use client";

import { repositoryDataSource } from "@/lib/api/repository";
import { roleLabels, userInitials } from "@/lib/auth/demoAuth";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

export function ProfileClient() {
  const { user } = useAuth();
  if (!user) return null;

  return (
    <main className="page narrow-page">
      <header className="page-header">
        <div><span className="eyebrow">Аккаунт</span><h1>Профиль</h1><p>Текущая локальная учётная запись и её контекст доступа.</p></div>
      </header>
      <section className="panel profile-account-card">
        <span className="profile-account-avatar">{userInitials(user.displayName)}</span>
        <div><h2>{user.displayName}</h2><p>{roleLabels[user.role]}</p></div>
        <dl className="detail-list">
          <div><dt>Идентификатор</dt><dd>{user.id}</dd></div>
          <div><dt>Email</dt><dd>{user.email}</dd></div>
          <div><dt>Студия</dt><dd>{user.branchId}</dd></div>
          <div><dt>Источник данных</dt><dd>{repositoryDataSource === "api" ? "Локальный Go API" : "Mock repository"}</dd></div>
        </dl>
      </section>
      <section className="info-banner">
        <Icon name="shield" />
        <div><strong>Локальный режим приёмки</strong><span>Роль ограничивает меню и экраны. Перед production локальные учётные записи должны быть заменены корпоративным SSO/IdP.</span></div>
      </section>
    </main>
  );
}

