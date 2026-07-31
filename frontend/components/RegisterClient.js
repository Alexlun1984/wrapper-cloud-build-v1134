"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { defaultRouteByRole } from "@/lib/auth/demoAuth";
import { developmentRepository } from "@/lib/api/repository";
import { useAuth } from "./AuthProvider";
import { BrandMark } from "./BrandMark";
import { GoogleSignInButton } from "./GoogleSignInButton";

export function RegisterClient() {
  const router = useRouter();
  const { loginWithGoogle } = useAuth();
  const [form, setForm] = useState({ fullName: "", email: "", phone: "", password: "", inviteCode: "" });
  const [state, setState] = useState({ pending: false, error: "", completed: false, info: "" });

  function change(field, value) {
    setForm((current) => ({ ...current, [field]: value }));
    setState((current) => ({ ...current, error: "", info: "" }));
  }

  async function submit(event) {
    event.preventDefault();
    setState({ pending: true, error: "", completed: false, info: "" });
    try {
      await developmentRepository.registerStudent(form);
      setState({ pending: false, error: "", completed: true, info: "" });
    } catch (error) {
      setState({ pending: false, error: error.message ?? "Не удалось отправить заявку.", completed: false, info: "" });
    }
  }

  async function handleGoogle(credential) {
    setState((current) => ({ ...current, error: "", info: "", pending: true }));
    try {
      const result = await loginWithGoogle(credential);
      if (result?.status === "approved" && result.user) {
        router.replace(defaultRouteByRole[result.user.role] ?? "/profile");
        return;
      }
      setState({
        pending: false,
        error: result?.status === "rejected" ? (result.message ?? "Заявка отклонена.") : "",
        completed: result?.status === "pending",
        info: result?.status === "pending" ? (result.message ?? "Заявка отправлена. Дождитесь одобрения HR.") : "",
      });
    } catch (error) {
      setState({ pending: false, error: error.message ?? "Не удалось войти через Google.", completed: false, info: "" });
    }
  }

  return (
    <main className="login-page">
      <section className="login-brand-panel">
        <div className="login-brand"><span className="brand-mark"><BrandMark size={48} /></span><strong>VINYLSTUDIO Team</strong></div>
        <div>
          <span className="eyebrow">Предварительная программа</span>
          <h1>Подайте заявку на обучение</h1>
          <p>Доступ по коду приглашения или через Google. После одобрения HR можно войти и переключать роли в тестовом контуре.</p>
        </div>
      </section>
      <section className="login-form-panel">
        {state.completed ? (
          <div className="login-form panel">
            <span className="eyebrow">Заявка отправлена</span>
            <h2>Ожидайте решения HR</h2>
            <p>{state.info || "До одобрения вход в кабинет недоступен."}</p>
            <Link className="button button-primary" href="/login">Вернуться ко входу</Link>
          </div>
        ) : (
          <form className="login-form panel" onSubmit={submit}>
            <div><span className="eyebrow">Регистрация студента</span><h2>Данные заявки</h2></div>
            <GoogleSignInButton onCredential={handleGoogle} disabled={state.pending} />
            <label className="onboarding-field"><span>Код приглашения</span><input value={form.inviteCode} onChange={(event) => change("inviteCode", event.target.value)} autoComplete="off" required /></label>
            <label className="onboarding-field"><span>ФИО</span><input value={form.fullName} onChange={(event) => change("fullName", event.target.value)} maxLength={120} required /></label>
            <label className="onboarding-field"><span>Email</span><input type="email" value={form.email} onChange={(event) => change("email", event.target.value)} required /></label>
            <label className="onboarding-field"><span>Телефон</span><input type="tel" value={form.phone} onChange={(event) => change("phone", event.target.value)} /></label>
            <label className="onboarding-field"><span>Пароль</span><input type="password" value={form.password} onChange={(event) => change("password", event.target.value)} minLength={8} required /><small>Не менее 8 символов, обязательно буквы и цифры.</small></label>
            {state.error && <div className="error-banner" role="alert">{state.error}</div>}
            <button className="button button-primary login-submit" disabled={state.pending} type="submit">{state.pending ? "Отправляем…" : "Подать заявку"}</button>
            <p className="cell-subtitle">Уже есть доступ? <Link href="/login">Войти</Link></p>
          </form>
        )}
      </section>
    </main>
  );
}
