"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { DemoRole, roleLabels, userInitials } from "@/lib/auth/demoAuth";
import { formatDateTime } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";
import { StatusPill } from "./StatusPill";

const roleOptions = ["employee", "master", "hr", "admin", "student", "curator"];

function statusTone(status) {
  return status === "blocked" ? "blocked" : "safe";
}

function statusLabel(status) {
  return status === "blocked" ? "Заблокирован" : "Активен";
}

export function UserCardClient({ initialUser, linkedEmployee = null }) {
  const router = useRouter();
  const { user: sessionUser } = useAuth();
  const [user, setUser] = useState(initialUser);
  const [form, setForm] = useState({
    displayName: initialUser.displayName,
    role: initialUser.role,
    linkedEmployeeId: initialUser.linkedEmployeeId ?? "",
    reason: "",
  });
  const [message, setMessage] = useState("");
  const [saving, setSaving] = useState(false);
  const needsLink = form.role === "employee";
  const allowOptionalLink = ["employee", "master", "curator"].includes(form.role);
  const isSelf = sessionUser?.id === user.id;
  const canToggleStatus = !isSelf || user.role !== DemoRole.ADMIN;

  async function reloadUser() {
    const response = await developmentRepository.getUser(user.id);
    setUser(response.data);
    setForm((current) => ({
      ...current,
      displayName: response.data.displayName,
      role: response.data.role,
      linkedEmployeeId: response.data.linkedEmployeeId ?? "",
    }));
    router.refresh();
  }

  function updateField(key, value) {
    setForm((current) => ({ ...current, [key]: value }));
  }

  async function saveUser(event) {
    event.preventDefault();
    setMessage("");
    setSaving(true);
    try {
      await developmentRepository.updateUser(user.id, {
        displayName: form.displayName.trim(),
        role: form.role,
        linkedEmployeeId: allowOptionalLink ? form.linkedEmployeeId.trim() : "",
        reason: form.reason.trim(),
        expectedVersion: user.version,
      });
      setForm((current) => ({ ...current, reason: "" }));
      await reloadUser();
      setMessage("Изменения сохранены.");
    } catch (error) {
      setMessage(error.message ?? "Не удалось сохранить учётную запись.");
    } finally {
      setSaving(false);
    }
  }

  async function setStatus(nextStatus) {
    const reason = window.prompt(
      nextStatus === "blocked"
        ? "Укажите основание блокировки (не короче 10 символов):"
        : "Укажите основание разблокировки (не короче 10 символов):",
    );
    if (!reason) return;
    setMessage("");
    setSaving(true);
    try {
      await developmentRepository.updateUser(user.id, {
        status: nextStatus,
        reason: reason.trim(),
        expectedVersion: user.version,
      });
      await reloadUser();
      setMessage(nextStatus === "blocked" ? "Учётная запись заблокирована." : "Учётная запись разблокирована.");
    } catch (error) {
      setMessage(error.message ?? "Не удалось изменить статус.");
    } finally {
      setSaving(false);
    }
  }

  return (
    <>
      <header className="profile-header panel">
        <div className="profile-identity">
          <span className="profile-avatar">{userInitials(user.displayName)}</span>
          <div>
            <span className="eyebrow">{user.id}</span>
            <h1>{user.displayName}</h1>
            <p>{user.email} · {roleLabels[user.role] ?? user.role}</p>
          </div>
        </div>
        <div className="profile-status">
          <StatusPill tone={statusTone(user.status)}>{statusLabel(user.status)}</StatusPill>
          <span>Обновлено {formatDateTime(user.updatedAt)}</span>
        </div>
      </header>

      {user.status === "blocked" && (
        <div className="form-notice notice-error employee-access-banner" role="status">
          <Icon name="alert" size={20} />
          <span><strong>Учётная запись заблокирована.</strong> Вход и действия от имени этой учётки недоступны.</span>
        </div>
      )}

      {message && <div className="form-notice">{message}</div>}

      <div className="profile-grid">
        <div className="profile-main">
          <form className="panel onboarding-form" onSubmit={saveUser}>
            <div className="section-heading">
              <div>
                <span className="eyebrow">Профиль</span>
                <h2>Редактирование</h2>
              </div>
            </div>
            <label>
              Отображаемое имя
              <input
                value={form.displayName}
                onChange={(event) => updateField("displayName", event.target.value)}
                required
              />
            </label>
            <label>
              Роль
              <select value={form.role} onChange={(event) => updateField("role", event.target.value)}>
                {roleOptions.map((role) => (
                  <option key={role} value={role}>{roleLabels[role] ?? role}</option>
                ))}
              </select>
            </label>
            {allowOptionalLink && (
              <label>
                Связанный сотрудник{needsLink ? "" : " (необязательно)"}
                <input
                  value={form.linkedEmployeeId}
                  onChange={(event) => updateField("linkedEmployeeId", event.target.value)}
                  required={needsLink}
                />
              </label>
            )}
            <label>
              Основание изменения
              <textarea
                value={form.reason}
                onChange={(event) => updateField("reason", event.target.value)}
                required
                minLength={10}
                placeholder="Не короче 10 символов"
              />
            </label>
            <div className="button-row">
              <button className="button button-primary" type="submit" disabled={saving}>
                {saving ? "Сохранение…" : "Сохранить"}
              </button>
            </div>
          </form>
        </div>

        <aside className="profile-aside">
          <section className="panel action-card">
            <span className="eyebrow">Действия</span>
            <h2>Доступ</h2>
            <p>Блокировка отключает учётную запись без удаления истории.</p>
            {user.status !== "blocked" ? (
              <button
                type="button"
                className="button button-secondary"
                disabled={saving || !canToggleStatus}
                onClick={() => setStatus("blocked")}
              >
                Заблокировать
              </button>
            ) : (
              <button
                type="button"
                className="button button-primary"
                disabled={saving || !canToggleStatus}
                onClick={() => setStatus("active")}
              >
                Разблокировать
              </button>
            )}
            {!canToggleStatus && (
              <span className="cell-subtitle">Нельзя заблокировать текущую сессию администратора.</span>
            )}
          </section>

          {user.linkedEmployeeId && (
            <section className="panel">
              <span className="eyebrow">Связь</span>
              <h2>Сотрудник</h2>
              <p>{linkedEmployee?.displayName ?? user.linkedEmployeeId}</p>
              {linkedEmployee ? (
                <Link className="button button-secondary" href={`/hr/${user.linkedEmployeeId}`}>
                  Открыть карточку сотрудника
                </Link>
              ) : (
                <span className="cell-subtitle">Карточка сотрудника с ID {user.linkedEmployeeId} не найдена.</span>
              )}
            </section>
          )}

          <section className="panel">
            <span className="eyebrow">Метаданные</span>
            <div className="profile-facts">
              <div><span>Создано</span><strong>{formatDateTime(user.createdAt)}</strong></div>
              <div><span>Версия</span><strong>{user.version}</strong></div>
              <div><span>Email</span><strong>{user.email}</strong></div>
            </div>
          </section>
        </aside>
      </div>
    </>
  );
}
