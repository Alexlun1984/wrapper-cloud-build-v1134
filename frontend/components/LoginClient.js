"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { canAccessRoute, demoAccounts, defaultRouteByRole, roleLabels } from "@/lib/auth/demoAuth";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

export function LoginClient() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { user, isReady, login } = useAuth();
  const submitInProgress = useRef(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");

  useEffect(() => {
    if (isReady && user && !submitInProgress.current) {
      router.replace(defaultRouteByRole[user.role] ?? "/profile");
    }
  }, [isReady, router, user]);

  async function submit(event) {
    event.preventDefault();
    setError("");
    submitInProgress.current = true;
    let authenticatedUser;
    try {
      authenticatedUser = await login(email, password);
    } catch {
      submitInProgress.current = false;
      setError("Не удалось проверить кадровый статус. Повторите попытку.");
      return;
    }
    if (!authenticatedUser) {
      submitInProgress.current = false;
      setError("Проверьте логин и пароль демонстрационной учётной записи.");
      return;
    }
    if (authenticatedUser.blocked) {
      submitInProgress.current = false;
      setError(authenticatedUser.reason);
      return;
    }
    const next = searchParams.get("next");
    router.replace(next?.startsWith("/") && canAccessRoute(next, authenticatedUser.role)
      ? next
      : defaultRouteByRole[authenticatedUser.role]);
  }

  function chooseAccount(account) {
    setEmail(account.email);
    setPassword(account.password);
    setError("");
  }

  if (!isReady || user) {
    return <div className="auth-loading"><span className="state-spinner" /><span>Открываем рабочее пространство…</span></div>;
  }

  return (
    <main className="login-page">
      <section className="login-brand-panel">
        <div className="login-brand">
          <span className="brand-mark" aria-hidden="true">
            <span className="brand-mark-stroke brand-mark-stroke-left" />
            <span className="brand-mark-stroke brand-mark-stroke-right" />
          </span>
          <div className="brand-copy">
            <strong><span>VINYL</span>STUDIO<sup>BY</sup></strong>
            <span>Платформа развития</span>
          </div>
        </div>
        <div>
          <span className="eyebrow">Цифровая платформа развития</span>
          <h1>Один рабочий контур для сотрудника, мастера и HR</h1>
          <p>Обучение, практика, человеческая проверка и подтверждённая история развития — без автоматических кадровых решений.</p>
        </div>
        <div className="login-principles">
          <span><Icon name="check" size={17} /> Ролевой доступ</span>
          <span><Icon name="check" size={17} /> Неизменяемая история практики</span>
          <span><Icon name="check" size={17} /> Синтетические данные</span>
        </div>
      </section>

      <section className="login-form-panel">
        <form className="login-form panel" onSubmit={submit}>
          <div>
            <span className="eyebrow">Локальная демонстрация</span>
            <h2>Вход в платформу</h2>
            <p>Выберите тестовую роль или введите её данные вручную.</p>
          </div>

          <div className="demo-account-list" aria-label="Демонстрационные учётные записи">
            {demoAccounts.map((account) => (
              <button
                className={`demo-account ${email === account.email ? "demo-account-active" : ""}`}
                key={account.id}
                type="button"
                onClick={() => chooseAccount(account)}
              >
                <span className="employee-avatar">{account.displayName.slice(-2)}</span>
                <span><strong>{roleLabels[account.role]}</strong><small>{account.displayName}</small></span>
                <Icon name="chevron" size={16} />
              </button>
            ))}
          </div>

          <label className="onboarding-field">
            <span>Email</span>
            <input type="email" autoComplete="username" value={email} onChange={(event) => setEmail(event.target.value)} placeholder="employee@wrapper.local" required />
          </label>
          <label className="onboarding-field">
            <span>Пароль</span>
            <input type="password" autoComplete="current-password" value={password} onChange={(event) => setPassword(event.target.value)} placeholder="Введите пароль" required />
          </label>
          {error && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={18} /><span>{error}</span></div>}
          <button className="button button-primary login-submit" type="submit">Войти <Icon name="arrow" size={17} /></button>
          <p className="login-security-note">Это локальный режим приёмки. Данные учётных записей синтетические и не предназначены для production.</p>
        </form>
      </section>
    </main>
  );
}
