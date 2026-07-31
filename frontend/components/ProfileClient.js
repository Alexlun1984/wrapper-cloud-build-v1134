"use client";

import { useRouter } from "next/navigation";
import { DemoRole, roleLabels, testModeAccounts, userInitials } from "@/lib/auth/demoAuth";
import { formatCurrency, formatSalary } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const DEMO_EARNED_TO_DATE = 2380;

export function ProfileClient({ salaryByn }) {
  const router = useRouter();
  const { user, switchTestRole } = useAuth();
  if (!user) return null;

  async function onSwitchRole(role) {
    if (!switchTestRole || role === user.role) return;
    const result = await switchTestRole(role);
    if (result?.href) router.push(result.href);
  }

  return (
    <main className="page narrow-page">
      <header className="page-header">
        <div><span className="eyebrow">Аккаунт</span><h1>Профиль</h1><p>Данные учётной записи и доступные разделы.</p></div>
      </header>
      <section className="panel profile-account-card">
        <span className="profile-account-avatar">{userInitials(roleLabels[user.role])}</span>
        <div>
          <h2>{roleLabels[user.role]}</h2>
          {user.testMode && <p className="cell-subtitle">Тестовый доступ по приглашению{user.testerEmail ? ` · ${user.testerEmail}` : ""}</p>}
        </div>
        <dl className="detail-list">
          <div><dt>Email</dt><dd>{user.testerEmail || user.email}</dd></div>
          {user.role === DemoRole.EMPLOYEE && salaryByn != null && <div><dt>Заработная плата</dt><dd>{formatSalary(salaryByn)}</dd></div>}
        </dl>
        {user.role === DemoRole.EMPLOYEE && <span className="earnings-badge"><Icon name="card" size={15} /> Заработано на текущий момент: <strong>{formatCurrency(DEMO_EARNED_TO_DATE)}</strong></span>}
      </section>

      {user.testMode && (
        <section className="panel">
          <div className="page-header">
            <div>
              <span className="eyebrow">Тестовый режим</span>
              <h2>Переключение ролей</h2>
              <p>Пока собираем фидбек: можно зайти в разделы разных ролей без отдельных учёток.</p>
            </div>
          </div>
          <div className="demo-account-list" aria-label="Роли тестового режима">
            {testModeAccounts.map((account) => (
              <button
                className={`demo-account ${user.role === account.role ? "demo-account-active" : ""}`}
                key={account.role}
                type="button"
                aria-pressed={user.role === account.role}
                onClick={() => onSwitchRole(account.role)}
              >
                <span className="employee-avatar">{userInitials(account.displayName)}</span>
                <span><strong>{roleLabels[account.role]}</strong><small>{account.displayName}</small></span>
                <Icon name="chevron" size={16} />
              </button>
            ))}
          </div>
        </section>
      )}
    </main>
  );
}
