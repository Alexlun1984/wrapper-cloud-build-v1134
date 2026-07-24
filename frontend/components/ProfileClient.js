"use client";

import { roleLabels, userInitials } from "@/lib/auth/demoAuth";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

export function ProfileClient() {
  const { user } = useAuth();
  if (!user) return null;

  return (
    <main className="page narrow-page">
      <header className="page-header">
        <div><span className="eyebrow">Аккаунт</span><h1>Профиль</h1><p>Данные учётной записи и доступные разделы.</p></div>
      </header>
      <section className="panel profile-account-card">
        <span className="profile-account-avatar">{userInitials(roleLabels[user.role])}</span>
        <div><h2>{roleLabels[user.role]}</h2></div>
        <dl className="detail-list">
          <div><dt>Email</dt><dd>{user.email}</dd></div>
        </dl>
      </section>
      <section className="info-banner">
        <Icon name="shield" />
        <div><strong>Доступ по роли</strong><span>Вам доступны только разделы и действия, предусмотренные вашей ролью.</span></div>
      </section>
    </main>
  );
}

