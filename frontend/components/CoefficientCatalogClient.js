"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { formatCatalogCoefficient } from "@/lib/coefficientCatalog";
import { Icon } from "./Icons";

export function CoefficientCatalogClient({ initialCoefficients }) {
  const [coefficients, setCoefficients] = useState(initialCoefficients);
  const [editingId, setEditingId] = useState("");
  const [edit, setEdit] = useState(null);
  const [state, setState] = useState({ pending: "", message: "", error: "" });

  async function reload() {
    const response = await developmentRepository.getCoefficients();
    setCoefficients(response.data.items);
  }

  function beginEdit(coefficient) {
    setEditingId(coefficient.id);
    setEdit({ label: coefficient.label, reason: "", expectedVersion: coefficient.version });
    setState({ pending: "", message: "", error: "" });
  }

  async function saveLabel(event) {
    event.preventDefault();
    setState({ pending: editingId, message: "", error: "" });
    try {
      await developmentRepository.updateCoefficientLabel(editingId, {
        label: edit.label.trim(),
        reason: edit.reason.trim(),
        expectedVersion: edit.expectedVersion,
      });
      setEditingId("");
      setEdit(null);
      await reload();
      setState({ pending: "", message: "Название коэффициента обновлено. Изменение записано в аудит.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  return (
    <div className="coefficient-catalog-layout">
      <section className="panel coefficient-rules">
        <div className="section-heading">
          <div><span className="eyebrow">Правила справочника</span><h2>Фиксированная шкала</h2></div>
          <span className="coefficient-source">Источник: квалификационная модель</span>
        </div>
        <div className="coefficient-rule-grid">
          <div><Icon name="shield" /><span><strong>Значение неизменяемо</strong><small>Коэффициенты 0…1.2 закреплены моделью.</small></span></div>
          <div><Icon name="profile" /><span><strong>Редактирует HR</strong><small>Можно изменить только понятное пользователю название.</small></span></div>
          <div><Icon name="history" /><span><strong>Обязательный аудит</strong><small>Причина и версии «до/после» сохраняются в журнале.</small></span></div>
        </div>
      </section>

      {state.error && <div className="notice notice-error" role="alert">{state.error}</div>}
      {state.message && <div className="notice notice-success" role="status">{state.message}</div>}

      <section className="panel">
        <div className="section-heading">
          <div><span className="eyebrow">Seed · Update label</span><h2>Уровни коэффициента</h2></div>
          <span className="coefficient-count">{coefficients.length} уровней</span>
        </div>
        <div className="coefficient-catalog-grid">
          {coefficients.map((coefficient) => (
            <article className="coefficient-card" key={coefficient.id}>
              <div className="coefficient-card-head">
                <span className="coefficient-value">{formatCatalogCoefficient(coefficient.value)}</span>
                <span className="coefficient-version">v{coefficient.version}</span>
              </div>
              {editingId === coefficient.id ? (
                <form className="coefficient-edit-form" onSubmit={saveLabel}>
                  <label>
                    <span>Название</span>
                    <input required maxLength="120" value={edit.label} onChange={(event) => setEdit({ ...edit, label: event.target.value })} />
                  </label>
                  <label>
                    <span>Причина изменения</span>
                    <textarea required minLength="10" maxLength="1000" rows="3" value={edit.reason} onChange={(event) => setEdit({ ...edit, reason: event.target.value })} placeholder="Не менее 10 символов" />
                  </label>
                  <div className="coefficient-actions">
                    <button className="button button-primary" type="submit" disabled={state.pending === coefficient.id}>{state.pending === coefficient.id ? "Сохранение…" : "Сохранить"}</button>
                    <button className="button button-secondary" type="button" onClick={() => { setEditingId(""); setEdit(null); }}>Отмена</button>
                  </div>
                </form>
              ) : (
                <>
                  <div className="coefficient-label"><span>Название уровня</span><strong>{coefficient.label}</strong></div>
                  <div className="coefficient-card-foot">
                    <small>{coefficient.id}</small>
                    <button className="button button-secondary" type="button" onClick={() => beginEdit(coefficient)}><Icon name="spark" size={16} /> Изменить название</button>
                  </div>
                </>
              )}
            </article>
          ))}
        </div>
      </section>
    </div>
  );
}
