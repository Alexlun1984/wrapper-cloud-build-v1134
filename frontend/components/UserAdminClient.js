"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { roleLabels } from "@/lib/auth/demoAuth";

const roleOptions = ["employee", "master", "hr", "admin"];

export function UserAdminClient({ initialUsers }) {
  const [users, setUsers] = useState(initialUsers);
  const [message, setMessage] = useState("");
  const [form, setForm] = useState({ id: "", email: "", role: "employee", displayName: "", linkedEmployeeId: "", reason: "" });

  async function createUser(event) {
    event.preventDefault();
    setMessage("");
    try {
      await developmentRepository.createUser(form);
      const response = await developmentRepository.getUsers();
      setUsers(response.data.items);
      setForm({ id: "", email: "", role: "employee", displayName: "", linkedEmployeeId: "", reason: "" });
      setMessage("Учётная запись создана.");
    } catch (error) {
      setMessage(error.message ?? "Не удалось создать учётную запись.");
    }
  }

  async function blockUser(user) {
    const reason = window.prompt("Укажите основание блокировки (не короче 10 символов):");
    if (!reason) return;
    try {
      await developmentRepository.updateUser(user.id, { status: "blocked", reason, expectedVersion: user.version });
      const response = await developmentRepository.getUsers();
      setUsers(response.data.items);
      setMessage(`Учётная запись ${user.email} заблокирована.`);
    } catch (error) {
      setMessage(error.message ?? "Не удалось заблокировать учётную запись.");
    }
  }

  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Пользователи</h1>
          <p>Учётные записи, роли и блокировка доступа.</p>
        </div>
      </header>
      {message && <div className="form-notice">{message}</div>}
      <section className="panel">
        <table className="data-table">
          <thead><tr><th>Email</th><th>Имя</th><th>Роль</th><th>Статус</th><th /></tr></thead>
          <tbody>
            {users.map((user) => (
              <tr key={user.id}>
                <td>{user.email}</td>
                <td>{user.displayName}</td>
                <td>{roleLabels[user.role] ?? user.role}</td>
                <td>{user.status === "blocked" ? "Заблокирован" : "Активен"}</td>
                <td>{user.status !== "blocked" && user.role !== "admin" && <button type="button" className="button button-ghost" onClick={() => blockUser(user)}>Заблокировать</button>}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
      <form className="panel onboarding-form" onSubmit={createUser}>
        <h2>Новая учётная запись</h2>
        <label>ID<input value={form.id} onChange={(e) => setForm({ ...form, id: e.target.value })} required /></label>
        <label>Email<input type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} required /></label>
        <label>Имя<input value={form.displayName} onChange={(e) => setForm({ ...form, displayName: e.target.value })} required /></label>
        <label>Роль<select value={form.role} onChange={(e) => setForm({ ...form, role: e.target.value })}>{roleOptions.map((role) => <option key={role} value={role}>{roleLabels[role] ?? role}</option>)}</select></label>
        <label>Связанный сотрудник<input value={form.linkedEmployeeId} onChange={(e) => setForm({ ...form, linkedEmployeeId: e.target.value })} /></label>
        <label>Основание<textarea value={form.reason} onChange={(e) => setForm({ ...form, reason: e.target.value })} required /></label>
        <button className="button button-primary" type="submit">Создать</button>
      </form>
    </main>
  );
}
