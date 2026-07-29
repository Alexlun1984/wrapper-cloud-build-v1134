"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { developmentRepository, repositoryAuthMode } from "@/lib/api/repository";
import { roleLabels } from "@/lib/auth/demoAuth";

const roleOptions = ["employee", "master", "hr", "admin", "student", "curator"];

const emptyForm = {
  id: "",
  email: "",
  role: "employee",
  displayName: "",
  linkedEmployeeId: "",
  temporaryPassword: "",
  reason: "",
};

export function UserCreateClient() {
  const router = useRouter();
  const [form, setForm] = useState(emptyForm);
  const [message, setMessage] = useState("");
  const [saving, setSaving] = useState(false);
  const needsLink = form.role === "employee";
  const allowOptionalLink = ["employee", "master", "curator"].includes(form.role);
  const requiresPassword = repositoryAuthMode === "api_session";

  function updateField(key, value) {
    setForm((current) => ({ ...current, [key]: value }));
  }

  async function createUser(event) {
    event.preventDefault();
    setMessage("");
    setSaving(true);
    try {
      const payload = {
        ...form,
        linkedEmployeeId: allowOptionalLink ? form.linkedEmployeeId.trim() : "",
      };
      const result = await developmentRepository.createUser(payload);
      router.push(`/admin/users/${result.data.entityId}`);
      router.refresh();
    } catch (error) {
      setMessage(error.message ?? "Не удалось создать учётную запись.");
      setSaving(false);
    }
  }

  return (
    <form className="panel onboarding-form" onSubmit={createUser}>
      {message && <div className="form-notice notice-error">{message}</div>}
      <label>
        ID
        <input value={form.id} onChange={(event) => updateField("id", event.target.value)} required placeholder="USER-01" />
      </label>
      <label>
        Email
        <input type="email" value={form.email} onChange={(event) => updateField("email", event.target.value)} required />
      </label>
      <label>
        Отображаемое имя
        <input value={form.displayName} onChange={(event) => updateField("displayName", event.target.value)} required />
      </label>
      <label>
        Роль
        <select value={form.role} onChange={(event) => updateField("role", event.target.value)}>
          {roleOptions.map((role) => (
            <option key={role} value={role}>{roleLabels[role] ?? role}</option>
          ))}
        </select>
      </label>
      {requiresPassword && (
        <label>
          Временный пароль
          <input
            type="password"
            autoComplete="new-password"
            value={form.temporaryPassword}
            onChange={(event) => updateField("temporaryPassword", event.target.value)}
            required
            minLength={12}
            placeholder="Не менее 12 символов"
          />
          <small>Строчная и заглавная буквы, цифра и специальный символ.</small>
        </label>
      )}
      {allowOptionalLink && (
        <label>
          Связанный сотрудник{needsLink ? "" : " (необязательно)"}
          <input
            value={form.linkedEmployeeId}
            onChange={(event) => updateField("linkedEmployeeId", event.target.value)}
            required={needsLink}
            placeholder="EMP-TEST-002"
          />
        </label>
      )}
      <label>
        Основание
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
          {saving ? "Создание…" : "Создать учётку"}
        </button>
      </div>
    </form>
  );
}
