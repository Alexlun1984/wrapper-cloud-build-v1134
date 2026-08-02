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
      setState({ pending: "", message: "Название коэффициента обновлено.", error: "" });
    } catch (error) {
      setState({ pending: "", message: "", error: toErrorMessage(error) });
    }
  }

  return (
    <section className="panel coefficient-scale-panel">
      <div className="coefficient-scale-heading">
        <div><span className="eyebrow">Рабочая шкала</span><h2>Названия коэффициентов</h2><p>Значения фиксированы; HR может уточнять понятные сотрудникам названия.</p></div>
        <span className="employee-section-count">{coefficients.length} уровней</span>
      </div>

      <details className="coefficient-rules-disclosure">
        <summary><Icon name="shield" size={17} /><span><strong>Как устроена шкала</strong><small>Правила и журналирование изменений</small></span><span>Показать</span></summary>
        <div className="coefficient-rule-grid coefficient-rule-grid-compact">
          <div><Icon name="shield" /><span><strong>Значения заданы заранее</strong><small>Единая шкала от 0 до 1,2 для всей команды.</small></span></div>
          <div><Icon name="profile" /><span><strong>Названия можно уточнять</strong><small>Используйте понятные сотрудникам формулировки.</small></span></div>
          <div><Icon name="history" /><span><strong>Изменения сохраняются</strong><small>При редактировании укажите короткую причину.</small></span></div>
        </div>
      </details>

      {state.error ? <div className="form-notice notice-error" role="alert">{state.error}</div> : null}
      {state.message ? <div className="form-notice notice-success" role="status">{state.message}</div> : null}

      <div className="coefficient-compact-list">
        {coefficients.map((coefficient) => (
          <article className={`coefficient-compact-row ${editingId === coefficient.id ? "is-editing" : ""}`} key={coefficient.id}>
            <span className="coefficient-compact-value">{formatCatalogCoefficient(coefficient.value)}</span>
            {editingId === coefficient.id ? (
              <form className="coefficient-compact-edit" onSubmit={saveLabel}>
                <label><span>Название</span><input required maxLength="120" value={edit.label} onChange={(event) => setEdit({ ...edit, label: event.target.value })} /></label>
                <label><span>Причина изменения</span><input required minLength="10" maxLength="1000" value={edit.reason} onChange={(event) => setEdit({ ...edit, reason: event.target.value })} placeholder="Не менее 10 символов" /></label>
                <div className="coefficient-actions"><button className="button button-primary" type="submit" disabled={state.pending === coefficient.id}>{state.pending === coefficient.id ? "Сохраняем…" : "Сохранить"}</button><button className="button button-secondary" type="button" onClick={() => { setEditingId(""); setEdit(null); }}>Отмена</button></div>
              </form>
            ) : (
              <>
                <span className="coefficient-compact-label"><small>Название уровня</small><strong>{coefficient.label}</strong></span>
                <button className="button button-secondary coefficient-compact-action" type="button" onClick={() => beginEdit(coefficient)}><Icon name="spark" size={15} /> Изменить</button>
              </>
            )}
          </article>
        ))}
      </div>
    </section>
  );
}
