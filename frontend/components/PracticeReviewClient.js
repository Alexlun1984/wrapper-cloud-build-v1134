"use client";

import { useMemo, useState } from "react";
import { Icon } from "./Icons";

export function PracticeReviewClient({ task }) {
  const [checked, setChecked] = useState(() => Object.fromEntries(task.criteria.map((criterion) => [criterion.id, criterion.checked])));
  const [comment, setComment] = useState(task.initialComment);
  const [notice, setNotice] = useState(null);
  const checkedCount = useMemo(() => Object.values(checked).filter(Boolean).length, [checked]);

  function submit(result) {
    if (result === "confirmed" && checkedCount !== task.criteria.length) {
      setNotice({ tone: "error", text: "Для подтверждения отметьте все обязательные критерии." });
      return;
    }
    if ((result === "rework" || result === "failed") && comment.trim().length < 10) {
      setNotice({ tone: "error", text: "Для переделки или отказа нужен комментарий не короче 10 символов." });
      return;
    }
    const labels = { confirmed: "Подтверждено", rework: "Назначена переделка", failed: "Не пройдено" };
    setNotice({ tone: "success", text: `${labels[result]}. Решение сохранено только в локальном состоянии stub.` });
  }

  return (
    <div className="review-layout">
      <section className="review-main panel">
        <div className="section-heading"><div><span className="eyebrow">Доказательства</span><h2>Материалы попытки</h2></div><span className="muted-count">{task.evidence.length} файла</span></div>
        {task.evidence.length > 0 ? (
          <div className="evidence-grid">
            {task.evidence.map((item, index) => (
              <button className="evidence-card" type="button" key={`${item.label}-${index}`}>
                <span className="evidence-preview"><Icon name={item.type === "video" ? "video" : "image"} size={26} /></span>
                <span><strong>{item.label}</strong><small>{item.type === "video" ? "Видео" : "Фото"} · синтетический файл</small></span>
              </button>
            ))}
          </div>
        ) : <div className="empty-inline"><strong>Материалы ещё не загружены</strong><span>Задание назначено, но сотрудник не отправил попытку.</span></div>}

        <div className="divider" />
        <div className="section-heading"><div><span className="eyebrow">Версия {task.criteriaVersion}</span><h2>Критерии проверки</h2></div><span className="criteria-score">{checkedCount}/{task.criteria.length}</span></div>
        <div className="criteria-list">
          {task.criteria.map((criterion) => (
            <label className={`criterion-row ${checked[criterion.id] ? "criterion-checked" : ""}`} key={criterion.id}>
              <input type="checkbox" checked={checked[criterion.id]} onChange={() => setChecked((current) => ({ ...current, [criterion.id]: !current[criterion.id] }))} />
              <span className="custom-check"><Icon name="check" size={15} /></span>
              <span>{criterion.label}</span>
            </label>
          ))}
        </div>

        <label className="comment-field">
          <span>Комментарий проверяющего</span>
          <textarea rows="4" value={comment} onChange={(event) => setComment(event.target.value)} placeholder="Обязательно для переделки и отказа" />
          <small>Комментарий сохранится только локально и исчезнет после перезагрузки.</small>
        </label>

        {notice && <div className={`form-notice notice-${notice.tone}`} role="status"><Icon name={notice.tone === "error" ? "alert" : "check"} size={19} /><span>{notice.text}</span></div>}

        <div className="review-actions">
          <button className="button button-ghost" type="button" onClick={() => submit("failed")}>Не пройдено</button>
          <button className="button button-secondary" type="button" onClick={() => submit("rework")}>На переделку</button>
          <button className="button button-primary" type="button" onClick={() => submit("confirmed")}>Подтвердить <Icon name="check" size={17} /></button>
        </div>
      </section>

      <aside className="review-aside">
        <section className="panel compact-panel">
          <span className="eyebrow">Задание</span>
          <dl className="detail-list">
            <div><dt>Комплект</dt><dd>{task.kit}</dd></div>
            <div><dt>Попытка</dt><dd>№ {task.attempt}</dd></div>
            <div><dt>Назначено</dt><dd>{task.assignedAt}</dd></div>
            <div><dt>Срок</dt><dd>{task.dueAt}</dd></div>
          </dl>
        </section>
        <section className="panel compact-panel reviewer-card">
          <span className="eyebrow">Проверяющий</span>
          <div className="reviewer"><span className="employee-avatar">M2</span><div><strong>Мастер-02</strong><span>Уполномочен на K3.1</span></div></div>
          <p>В production автор, время и версия критериев должны попасть в аудит.</p>
        </section>
      </aside>
    </div>
  );
}
