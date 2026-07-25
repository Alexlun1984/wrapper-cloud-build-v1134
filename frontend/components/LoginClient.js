"use client";

import { useEffect, useRef, useState } from "react";
import { useRouter, useSearchParams } from "next/navigation";
import { canAccessRoute, demoAccounts, defaultRouteByRole, roleLabels, userInitials } from "@/lib/auth/demoAuth";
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
      setError("Не удалось войти. Проверьте соединение и попробуйте ещё раз.");
      return;
    }
    if (!authenticatedUser) {
      submitInProgress.current = false;
      setError("Неверный email или пароль. Выберите роль или проверьте введённые данные.");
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
    return <div className="auth-loading"><span className="state-spinner" /><span>Загружаем ваш раздел…</span></div>;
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
            <span>Обучение и практика</span>
          </div>
        </div>
        <div>
          <span className="eyebrow">Развитие команды в одном месте</span>
          <h1>Учитесь, практикуйтесь и двигайтесь к следующему этапу</h1>
          <p>Сотрудник видит свой маршрут, мастер проверяет практику, а HR помогает команде развиваться без потери контекста.</p>
        </div>
        <div className="login-principles">
          <span><Icon name="check" size={17} /> Понятный следующий шаг</span>
          <span><Icon name="check" size={17} /> Вся история практики сохранена</span>
        </div>
      </section>

      <section className="login-form-panel">
        <form className="login-form panel" onSubmit={submit}>
          <div>
            <span className="eyebrow">Вход</span>
            <h2>Откройте свой раздел</h2>
            <p>Выберите роль — поля для входа заполнятся сами.</p>
          </div>

          <div className="demo-account-picker">
            <span className="field-label">Роль</span>
            <div className="demo-account-list" aria-label="Роли для входа">
              {demoAccounts.map((account) => (
                <button
                  className={`demo-account ${email === account.email ? "demo-account-active" : ""}`}
                  key={account.id}
                  type="button"
                  aria-pressed={email === account.email}
                  onClick={() => chooseAccount(account)}
                >
                  <span className="employee-avatar">{userInitials(account.displayName)}</span>
                  <span><strong>{roleLabels[account.role]}</strong><small>{account.displayName}</small></span>
                  <Icon name="chevron" size={16} />
                </button>
              ))}
            </div>
          </div>

          <label className="onboarding-field">
            <span>Email</span>
            <input type="email" autoComplete="username" value={email} onChange={(event) => setEmail(event.target.value)} placeholder="Введите почту" required />
          </label>
          <label className="onboarding-field">
            <span>Пароль</span>
            <input type="password" autoComplete="current-password" value={password} onChange={(event) => setPassword(event.target.value)} placeholder="Введите пароль" required />
          </label>
          {error && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={18} /><span>{error}</span></div>}
          <button className="button button-primary login-submit" type="submit">Продолжить <Icon name="arrow" size={17} /></button>
        </form>
      </section>
    </main>
  );
}
