"use client";

import Link from "next/link";
import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { BrandMark } from "./BrandMark";

export function RegisterClient() {
  const [form, setForm] = useState({ fullName: "", email: "", phone: "", password: "" });
  const [state, setState] = useState({ pending: false, error: "", completed: false });

  function change(field, value) {
    setForm((current) => ({ ...current, [field]: value }));
    setState((current) => ({ ...current, error: "" }));
  }

  async function submit(event) {
    event.preventDefault();
    setState({ pending: true, error: "", completed: false });
    try {
      await developmentRepository.registerStudent(form);
      setState({ pending: false, error: "", completed: true });
    } catch (error) {
      setState({ pending: false, error: error.message ?? "Не удалось отправить заявку.", completed: false });
    }
  }

  return (
    <main className="login-page">
      <section className="login-brand-panel">
        <div className="login-brand"><span className="brand-mark"><BrandMark size={48} /></span><strong>VINYLSTUDIO Team</strong></div>
        <div><span className="eyebrow">Предварительная программа</span><h1>Подайте заявку на обучение</h1><p>После проверки HR назначит куратора и откроет доступ к программе.</p></div>
      </section>
      <section className="login-form-panel">
        {state.completed ? (
          <div className="login-form panel">
            <span className="eyebrow">Заявка отправлена</span>
            <h2>Ожидайте решения HR</h2>
            <p>До одобрения вход в кабинет недоступен.</p>
            <Link className="button button-primary" href="/login">Вернуться ко входу</Link>
          </div>
        ) : (
          <form className="login-form panel" onSubmit={submit}>
            <div><span className="eyebrow">Регистрация студента</span><h2>Данные заявки</h2></div>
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
