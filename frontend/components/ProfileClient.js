"use client";

import { DemoRole, roleLabels, userInitials } from "@/lib/auth/demoAuth";
import { formatCurrency } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const DEMO_EARNED_TO_DATE = 2380;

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
        {user.role === DemoRole.EMPLOYEE && <span className="earnings-badge"><Icon name="card" size={15} /> Заработано на текущий момент: <strong>{formatCurrency(DEMO_EARNED_TO_DATE)}</strong></span>}
      </section>
      <section className="info-banner">
        <Icon name="shield" />
        <div><strong>Доступ по роли</strong><span>Вам доступны только разделы и действия, предусмотренные вашей ролью.</span></div>
      </section>
    </main>
  );
}

