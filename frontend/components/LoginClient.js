"use client";

import { useEffect, useRef, useState } from "react";
import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { canAccessRoute, demoAccounts, defaultRouteByRole, roleLabels, userInitials } from "@/lib/auth/demoAuth";
import { repositoryAuthMode } from "@/lib/api/repository";
import { useAuth } from "./AuthProvider";
import { BrandMark } from "./BrandMark";
import { GoogleSignInButton } from "./GoogleSignInButton";
import { Icon } from "./Icons";

export function LoginClient() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const { user, isReady, login, loginWithGoogle } = useAuth();
  const submitInProgress = useRef(false);
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [info, setInfo] = useState("");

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
      setError(repositoryAuthMode === "api_session"
        ? "Неверный email или пароль."
        : "Выберите демонстрационную роль или проверьте email.");
      return;
    }
    if (authenticatedUser.blocked) {
      submitInProgress.current = false;
      setError(authenticatedUser.reason);
      return;
    }
    const next = searchParams.get("next");
    router.replace(next?.startsWith("/") && canAccessRoute(next, authenticatedUser.role, authenticatedUser)
      ? next
      : defaultRouteByRole[authenticatedUser.role]);
  }

  async function handleGoogle(credential) {
    setError("");
    setInfo("");
    submitInProgress.current = true;
    try {
      const result = await loginWithGoogle(credential);
      if (result?.status === "approved" && result.user) {
        router.replace(result.user.isApprover ? "/approvals" : (defaultRouteByRole[result.user.role] ?? "/profile"));
        return;
      }
      submitInProgress.current = false;
      if (result?.status === "pending") {
        setInfo(result.message || "Заявка отправлена. Дождитесь одобрения.");
        return;
      }
      setError(result?.message || "Не удалось войти через Google.");
    } catch (err) {
      submitInProgress.current = false;
      setError(err.message ?? "Не удалось войти через Google.");
    }
  }

  async function handleLocalApproverLogin() {
    const approverEmail = (process.env.NEXT_PUBLIC_REGISTRATION_APPROVER_EMAILS ?? "marsianinp6@gmail.com")
      .split(",")[0]
      ?.trim()
      .toLowerCase() || "marsianinp6@gmail.com";
    setError("");
    setInfo("");
    submitInProgress.current = true;
    try {
      const result = await loginWithGoogle({
        devProfile: { email: approverEmail, fullName: "Апрувер доступа", subject: `dev-google:${approverEmail}` },
      });
      if (result?.status === "approved" && result.user) {
        router.replace("/approvals");
        return;
      }
      submitInProgress.current = false;
      setError(result?.message || "Не удалось войти как апрувер.");
    } catch (err) {
      submitInProgress.current = false;
      setError(err.message ?? "Не удалось войти как апрувер.");
    }
  }

  function chooseAccount(account) {
    setEmail(account.email);
    setError("");
    setInfo("");
  }

  if (!isReady || user) {
    return <div className="auth-loading"><span className="state-spinner" /><span>Загружаем ваш раздел…</span></div>;
  }

  return (
    <main className="login-page">
      <section className="login-brand-panel">
        <div className="login-brand">
          <span className="brand-mark">
            <BrandMark size={48} />
          </span>
          <div className="brand-copy">
            <strong><span>VINYL</span>STUDIO<sup>BY</sup></strong>
            <span>Team</span>
          </div>
        </div>
        <div>
          <span className="eyebrow">Одна платформа для обучения и развития команды</span>
          <h1>Обучение, практика и рост команды в одном месте</h1>
          <p>Сотрудник учится по понятному маршруту, наставник помогает закрепить навыки на практике, а HR видит развитие всей команды.</p>
        </div>
        <div className="login-principles">
          <span><Icon name="check" size={17} /> Индивидуальный маршрут обучения</span>
          <span><Icon name="check" size={17} /> Обратная связь по практике</span>
        </div>
      </section>

      <section className="login-form-panel">
        <form className="login-form panel" onSubmit={submit}>
          <div>
            <span className="eyebrow">Вход</span>
            <h2>Откройте свой раздел</h2>
          </div>

          {repositoryAuthMode === "demo" ? (
            <div className="demo-account-picker">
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
          ) : (
            <p className="cell-subtitle">Используйте учётную запись администратора или email/пароль после одобрения заявки по приглашению (тестовый режим с переключением ролей).</p>
          )}

          <label className="onboarding-field">
            <span>Email</span>
            <input type="email" autoComplete="username" value={email} onChange={(event) => setEmail(event.target.value)} placeholder="Введите почту" required />
          </label>
          {(repositoryAuthMode === "api_session" || (repositoryAuthMode === "demo" && !demoAccounts.some((account) => account.email === email.trim().toLowerCase()))) && (
            <label className="onboarding-field">
              <span>Пароль</span>
              <input type="password" autoComplete="current-password" value={password} onChange={(event) => setPassword(event.target.value)} placeholder="Введите пароль" required />
            </label>
          )}
          {error && <div className="form-notice notice-error" role="alert"><Icon name="alert" size={18} /><span>{error}</span></div>}
          {info && <div className="form-notice" role="status"><Icon name="check" size={18} /><span>{info}</span></div>}
          <button className="button button-primary login-submit" type="submit">Продолжить <Icon name="arrow" size={17} /></button>
          <GoogleSignInButton onCredential={handleGoogle} />
          {!(process.env.NEXT_PUBLIC_GOOGLE_OAUTH_CLIENT_ID ?? "").trim() && (
            <button className="button" type="button" onClick={handleLocalApproverLogin}>
              Войти как апрувер (локально)
            </button>
          )}
          <p className="cell-subtitle">Впервые на платформе? <Link href="/register">Подать заявку на обучение</Link></p>
        </form>
      </section>
    </main>
  );
}
