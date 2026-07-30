"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { ToastNotice } from "./ToastNotice";

const FLAG_LABELS = {
  practiceRequestsBoard: "Доска запросов на практику",
  learningTests: "Обучающие тесты",
  unicraftCatalog: "Каталог Unicraft / внешние медиа",
};

function newBranchId(branches) {
  let index = branches.length + 1;
  let id = `MSQ-${String(index).padStart(2, "0")}`;
  while (branches.some((item) => item.id === id)) {
    index += 1;
    id = `MSQ-${String(index).padStart(2, "0")}`;
  }
  return id;
}

function newMasterId(masters) {
  let index = masters.length + 1;
  let id = `MASTER-${String(index).padStart(2, "0")}`;
  while (masters.some((item) => item.id === id)) {
    index += 1;
    id = `MASTER-${String(index).padStart(2, "0")}`;
  }
  return id;
}

export function SettingsAdminClient({ initialSettings }) {
  const [settings, setSettings] = useState(initialSettings);
  const [tenantName, setTenantName] = useState(initialSettings.tenantName);
  const [branches, setBranches] = useState(initialSettings.branches || []);
  const [masters, setMasters] = useState(initialSettings.masters || []);
  const [featureFlags, setFeatureFlags] = useState({ ...(initialSettings.featureFlags || {}) });
  const [reason, setReason] = useState("");
  const [pending, setPending] = useState(false);
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  function syncMasterNames(nextBranches, nextMasters) {
    return nextBranches.map((branch) => {
      const master = nextMasters.find((item) => item.id === branch.masterId);
      return { ...branch, masterName: master?.displayName || branch.masterName || "" };
    });
  }

  function updateBranch(index, patch) {
    setBranches((current) => {
      const next = current.map((item, i) => (i === index ? { ...item, ...patch } : item));
      return syncMasterNames(next, masters);
    });
  }

  function updateMaster(index, patch) {
    setMasters((current) => {
      const next = current.map((item, i) => (i === index ? { ...item, ...patch } : item));
      setBranches((branchesCurrent) => syncMasterNames(branchesCurrent, next));
      return next;
    });
  }

  async function save(event) {
    event.preventDefault();
    setMessage("");
    setError("");
    if (branches.length < 1) {
      setError("Нужен хотя бы один филиал.");
      return;
    }
    if (masters.length < 1) {
      setError("Нужен хотя бы один наставник.");
      return;
    }
    setPending(true);
    try {
      const response = await developmentRepository.updateSettings({
        tenantName: tenantName.trim(),
        branches: syncMasterNames(branches, masters).map((branch) => ({
          ...branch,
          teamId: branch.teamId || `TEAM-${branch.id}`,
        })),
        masters,
        featureFlags,
        reason: reason.trim(),
        expectedVersion: settings.version,
      });
      const refreshed = await developmentRepository.getSettings();
      setSettings(refreshed.data);
      setTenantName(refreshed.data.tenantName);
      setBranches(refreshed.data.branches || []);
      setMasters(refreshed.data.masters || []);
      setFeatureFlags({ ...(refreshed.data.featureFlags || {}) });
      setReason("");
      setMessage(`Настройки сохранены (версия ${response.data.version}).`);
      if (typeof window !== "undefined") {
        window.dispatchEvent(new CustomEvent("wrapper:feature-flags-updated"));
      }
    } catch (err) {
      setError(toErrorMessage(err));
      try {
        const refreshed = await developmentRepository.getSettings();
        setSettings(refreshed.data);
        setTenantName(refreshed.data.tenantName);
        setBranches(refreshed.data.branches || []);
        setMasters(refreshed.data.masters || []);
        setFeatureFlags({ ...(refreshed.data.featureFlags || {}) });
      } catch {
        /* keep local draft */
      }
    } finally {
      setPending(false);
    }
  }

  return (
    <main className="page settings-admin-page">
      <ToastNotice message={message} kind="success" onClose={() => setMessage("")} />
      <ToastNotice message={error} kind="error" onClose={() => setError("")} />

      <header className="page-header settings-admin-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Настройки сайта</h1>
          <p>Организация, филиалы, наставники и переключатели функций платформы.</p>
        </div>
        <div className="settings-admin-meta">
          <span>v{settings.version}</span>
          <small>обновлено {settings.updatedAt ? new Date(settings.updatedAt).toLocaleString("ru-RU") : "—"}</small>
        </div>
      </header>

      <form className="panel settings-admin-form" onSubmit={save}>
        <div className="material-form-section">
          <h3 className="material-form-section-title">Организация</h3>
          <label className="material-field material-field-full">
            <span>Название</span>
            <input value={tenantName} onChange={(e) => setTenantName(e.target.value)} required maxLength={120} />
          </label>
        </div>

        <div className="material-form-section">
          <div className="settings-section-head">
            <h3 className="material-form-section-title">Филиалы</h3>
            <button
              type="button"
              className="button button-ghost"
              onClick={() => setBranches((current) => [
                ...current,
                {
                  id: newBranchId(current),
                  title: `Филиал №${current.length + 1}`,
                  teamId: "",
                  masterId: masters[0]?.id || "",
                  masterName: masters[0]?.displayName || "",
                },
              ])}
            >
              Добавить
            </button>
          </div>
          <div className="settings-entity-list">
            {branches.map((branch, index) => (
              <div key={`${branch.id}-${index}`} className="settings-entity-row">
                <label className="material-field">
                  <span>ID</span>
                  <input value={branch.id} onChange={(e) => updateBranch(index, { id: e.target.value, teamId: `TEAM-${e.target.value}` })} required />
                </label>
                <label className="material-field">
                  <span>Название</span>
                  <input value={branch.title} onChange={(e) => updateBranch(index, { title: e.target.value })} required />
                </label>
                <label className="material-field">
                  <span>Наставник</span>
                  <select value={branch.masterId || ""} onChange={(e) => updateBranch(index, { masterId: e.target.value })}>
                    <option value="">Не выбран</option>
                    {masters.map((master) => (
                      <option key={master.id} value={master.id}>{master.displayName}</option>
                    ))}
                  </select>
                </label>
                <button
                  type="button"
                  className="button button-ghost"
                  disabled={branches.length <= 1}
                  onClick={() => setBranches((current) => current.filter((_, i) => i !== index))}
                >
                  Удалить
                </button>
              </div>
            ))}
          </div>
        </div>

        <div className="material-form-section">
          <div className="settings-section-head">
            <h3 className="material-form-section-title">Наставники</h3>
            <button
              type="button"
              className="button button-ghost"
              onClick={() => setMasters((current) => [
                ...current,
                { id: newMasterId(current), displayName: `Наставник ${current.length + 1}` },
              ])}
            >
              Добавить
            </button>
          </div>
          <div className="settings-entity-list">
            {masters.map((master, index) => (
              <div key={`${master.id}-${index}`} className="settings-entity-row settings-entity-row-master">
                <label className="material-field">
                  <span>ID</span>
                  <input value={master.id} onChange={(e) => updateMaster(index, { id: e.target.value })} required />
                </label>
                <label className="material-field">
                  <span>Имя</span>
                  <input value={master.displayName} onChange={(e) => updateMaster(index, { displayName: e.target.value })} required />
                </label>
                <button
                  type="button"
                  className="button button-ghost"
                  disabled={masters.length <= 1}
                  onClick={() => {
                    const removedId = masters[index].id;
                    setMasters((current) => current.filter((_, i) => i !== index));
                    setBranches((current) => current.map((branch) => (
                      branch.masterId === removedId
                        ? { ...branch, masterId: "", masterName: "" }
                        : branch
                    )));
                  }}
                >
                  Удалить
                </button>
              </div>
            ))}
          </div>
        </div>

        <div className="material-form-section">
          <h3 className="material-form-section-title">Feature flags</h3>
          <div className="settings-flag-list">
            {Object.keys(FLAG_LABELS).map((key) => (
              <label key={key} className="settings-flag-row">
                <input
                  type="checkbox"
                  checked={Boolean(featureFlags[key])}
                  onChange={(e) => setFeatureFlags((current) => ({ ...current, [key]: e.target.checked }))}
                />
                <span>
                  <strong>{FLAG_LABELS[key]}</strong>
                  <small>{key}</small>
                </span>
              </label>
            ))}
          </div>
        </div>

        <div className="material-form-section">
          <h3 className="material-form-section-title">Основание</h3>
          <label className="material-field material-field-full">
            <span>Причина изменения <em>не короче 10 символов</em></span>
            <textarea value={reason} onChange={(e) => setReason(e.target.value)} rows={3} required minLength={10} placeholder="Кратко объясните, что меняете и почему" />
          </label>
        </div>

        <div className="material-form-footer">
          <button className="button button-primary" type="submit" disabled={pending}>
            {pending ? "Сохраняем…" : "Сохранить настройки"}
          </button>
        </div>
      </form>
    </main>
  );
}
