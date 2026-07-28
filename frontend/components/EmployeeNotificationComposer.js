"use client";

import { useState } from "react";
import { DemoRole } from "@/lib/auth/demoAuth";
import { developmentRepository } from "@/lib/api/repository";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";
import { ToastNotice } from "./ToastNotice";

export function EmployeeNotificationComposer({ employeeId, employeeName }) {
  const { user } = useAuth();
  const [text, setText] = useState("");
  const [message, setMessage] = useState("");
  const [isPending, setIsPending] = useState(false);

  if (!user || ![DemoRole.HR, DemoRole.ADMIN].includes(user.role)) return null;

  async function submit(event) {
    event.preventDefault();
    setMessage("");
    setIsPending(true);
    try {
      await developmentRepository.sendEmployeeNotification(employeeId, { text }, user.role);
      setText("");
      setMessage(`Уведомление для ${employeeName} отправлено.`);
    } catch (error) {
      setMessage(error.message ?? "Не удалось отправить уведомление.");
    } finally {
      setIsPending(false);
    }
  }

  return (
    <section className="panel compact-panel employee-notification-composer">
      <div className="section-heading">
        <div><span className="eyebrow">Связь с сотрудником</span><h2>Отправить уведомление</h2></div>
        <Icon name="bell" size={20} />
      </div>
      <form onSubmit={submit}>
        <label>
          Сообщение для {employeeName}
          <textarea value={text} onChange={(event) => { setText(event.target.value); setMessage(""); }} minLength={3} maxLength={500} rows={2} required placeholder="Например: ознакомьтесь с обновлённым планом развития" />
        </label>
        <div className="employee-notification-actions">
          <span>{text.length}/500</span>
          <button className="button button-primary" type="submit" disabled={isPending}><Icon name="bell" size={15} />{isPending ? "Отправляем…" : "Отправить"}</button>
        </div>
      </form>
      <ToastNotice message={message} kind={message.includes("отправлено") ? "success" : "error"} onClose={() => setMessage("")} />
    </section>
  );
}
