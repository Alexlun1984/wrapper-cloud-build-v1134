"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";

export function SettingsAdminClient({ initialSettings }) {
  const [settings, setSettings] = useState(initialSettings);
  const [tenantName, setTenantName] = useState(initialSettings.tenantName);
  const [reason, setReason] = useState("");
  const [message, setMessage] = useState("");

  async function save(event) {
    event.preventDefault();
    setMessage("");
    try {
      const response = await developmentRepository.updateSettings({
        tenantName,
        branches: settings.branches,
        masters: settings.masters,
        featureFlags: settings.featureFlags,
        reason,
        expectedVersion: settings.version,
      });
      const refreshed = await developmentRepository.getSettings();
      setSettings(refreshed.data);
      setTenantName(refreshed.data.tenantName);
      setReason("");
      setMessage(`Настройки сохранены (версия ${response.data.version}).`);
    } catch (error) {
      setMessage(error.message ?? "Не удалось сохранить настройки.");
    }
  }

  return (
    <main className="page">
      <header className="page-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Настройки</h1>
          <p>Организация, филиалы, наставники и feature flags.</p>
        </div>
      </header>
      {message && <div className="form-notice">{message}</div>}
      <form className="panel onboarding-form" onSubmit={save}>
        <label>Название организации<input value={tenantName} onChange={(e) => setTenantName(e.target.value)} required /></label>
        <div>
          <strong>Филиалы</strong>
          <ul className="simple-list">{settings.branches.map((branch) => <li key={branch.id}>{branch.title} · {branch.masterName}</li>)}</ul>
        </div>
        <div>
          <strong>Наставники</strong>
          <ul className="simple-list">{settings.masters.map((master) => <li key={master.id}>{master.displayName}</li>)}</ul>
        </div>
        <label>Основание<textarea value={reason} onChange={(e) => setReason(e.target.value)} required /></label>
        <button className="button button-primary" type="submit">Сохранить</button>
      </form>
    </main>
  );
}
