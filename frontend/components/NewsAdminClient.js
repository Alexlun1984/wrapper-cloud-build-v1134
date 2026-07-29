"use client";

import { useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { ToastNotice } from "./ToastNotice";
import { Icon } from "./Icons";

const FILTERS = [
  { id: "active", label: "Активные" },
  { id: "archived", label: "Архив" },
  { id: "all", label: "Все" },
];

const EMPTY_CREATE = { text: "", important: false, reason: "Публикация новости администратором" };

function matchesQuery(item, query) {
  if (!query) return true;
  const haystack = [item.text, item.date, item.id].join(" ").toLowerCase();
  return haystack.includes(query.trim().toLowerCase());
}

export function NewsAdminClient({ initialNews }) {
  const [items, setItems] = useState(initialNews);
  const [createForm, setCreateForm] = useState(EMPTY_CREATE);
  const [filter, setFilter] = useState("active");
  const [query, setQuery] = useState("");
  const [editingId, setEditingId] = useState("");
  const [editForm, setEditForm] = useState(null);
  const [pending, setPending] = useState("");
  const [message, setMessage] = useState("");
  const [error, setError] = useState("");

  const counts = useMemo(() => ({
    active: items.filter((item) => item.status !== "archived").length,
    archived: items.filter((item) => item.status === "archived").length,
    all: items.length,
  }), [items]);

  const visible = useMemo(() => {
    return items.filter((item) => {
      if (filter === "active" && item.status === "archived") return false;
      if (filter === "archived" && item.status !== "archived") return false;
      return matchesQuery(item, query);
    });
  }, [items, filter, query]);

  async function reload() {
    const response = await developmentRepository.getNews({ includeArchived: true });
    setItems(response.data.items);
    window.dispatchEvent(new CustomEvent("wrapper:news-updated"));
  }

  async function publish(event) {
    event.preventDefault();
    setMessage("");
    setError("");
    setPending("create");
    try {
      await developmentRepository.createNews({
        text: createForm.text.trim(),
        important: createForm.important,
        reason: createForm.reason.trim() || "Публикация новости администратором",
      });
      await reload();
      setCreateForm(EMPTY_CREATE);
      setFilter("active");
      setMessage("Новость опубликована.");
    } catch (err) {
      setError(toErrorMessage(err));
    } finally {
      setPending("");
    }
  }

  function startEdit(item) {
    setEditingId(item.id);
    setEditForm({
      text: item.text,
      important: item.important,
      reason: "Правка текста новости администратором",
      expectedVersion: item.version,
    });
    setError("");
    setMessage("");
  }

  function cancelEdit() {
    setEditingId("");
    setEditForm(null);
  }

  async function saveEdit(event) {
    event.preventDefault();
    if (!editForm || !editingId) return;
    setPending(`edit:${editingId}`);
    setError("");
    try {
      await developmentRepository.updateNews(editingId, {
        text: editForm.text.trim(),
        important: editForm.important,
        reason: editForm.reason.trim(),
        expectedVersion: editForm.expectedVersion,
      });
      await reload();
      cancelEdit();
      setMessage("Новость обновлена.");
    } catch (err) {
      setError(toErrorMessage(err));
    } finally {
      setPending("");
    }
  }

  async function archive(item) {
    const reason = window.prompt("Основание архивации (не короче 10 символов):", "Архивация устаревшей новости");
    if (!reason) return;
    if (reason.trim().length < 10) {
      setError("Основание архивации должно содержать не меньше 10 символов.");
      return;
    }
    setPending(`archive:${item.id}`);
    setError("");
    try {
      await developmentRepository.archiveNews(item.id, { reason: reason.trim(), expectedVersion: item.version });
      await reload();
      if (editingId === item.id) cancelEdit();
      setMessage("Новость перенесена в архив.");
    } catch (err) {
      setError(toErrorMessage(err));
    } finally {
      setPending("");
    }
  }

  async function restore(item) {
    if (!window.confirm("Вернуть новость в активную ленту?")) return;
    setPending(`restore:${item.id}`);
    setError("");
    try {
      await developmentRepository.restoreNews(item.id, {
        reason: "Восстановление новости из архива администратором",
        expectedVersion: item.version,
      });
      await reload();
      setFilter("active");
      setMessage("Новость восстановлена из архива.");
    } catch (err) {
      setError(toErrorMessage(err));
    } finally {
      setPending("");
    }
  }

  async function toggleImportant(item) {
    setPending(`flag:${item.id}`);
    setError("");
    try {
      await developmentRepository.updateNews(item.id, {
        important: !item.important,
        reason: item.important ? "Снят флаг важности у новости" : "Новость отмечена как важная",
        expectedVersion: item.version,
      });
      await reload();
      setMessage(item.important ? "Флаг «Важно» снят." : "Новость отмечена как важная.");
    } catch (err) {
      setError(toErrorMessage(err));
    } finally {
      setPending("");
    }
  }

  const createLen = createForm.text.trim().length;
  const busy = Boolean(pending);

  return (
    <main className="page news-admin-page">
      <ToastNotice message={message} kind="success" onClose={() => setMessage("")} />
      <ToastNotice message={error} kind="error" onClose={() => setError("")} />

      <header className="page-header news-admin-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>Новости</h1>
          <p>Публикация объявлений, правка текста и архивация без потери истории.</p>
        </div>
        <div className="news-admin-stats" aria-label="Сводка по новостям">
          <div><strong>{counts.active}</strong><span>в ленте</span></div>
          <div><strong>{counts.archived}</strong><span>в архиве</span></div>
          <div><strong>{counts.all}</strong><span>всего</span></div>
        </div>
      </header>

      <div className="news-admin-layout">
        <section className="panel news-admin-compose">
          <div className="news-admin-panel-head">
            <h2>Новая новость</h2>
            <span className="news-admin-panel-hint">Видна всем ролям</span>
          </div>

          <form className="news-admin-form" onSubmit={publish}>
            <div className="material-form-section">
              <h3 className="material-form-section-title">Содержание</h3>
              <label className="material-field material-field-full">
                <span>Текст <em>{createLen}/2000</em></span>
                <textarea
                  value={createForm.text}
                  onChange={(e) => setCreateForm((current) => ({ ...current, text: e.target.value }))}
                  rows={5}
                  required
                  maxLength={2000}
                  placeholder="Коротко и по делу: что изменилось и что сделать сотрудникам"
                />
              </label>
              <label className="material-field-check">
                <input
                  type="checkbox"
                  checked={createForm.important}
                  onChange={(e) => setCreateForm((current) => ({ ...current, important: e.target.checked }))}
                />
                <span>Пометить как важную</span>
              </label>
            </div>

            <div className="material-form-section">
              <h3 className="material-form-section-title">Аудит</h3>
              <label className="material-field material-field-full">
                <span>Причина публикации <em>не короче 10 символов</em></span>
                <textarea
                  value={createForm.reason}
                  onChange={(e) => setCreateForm((current) => ({ ...current, reason: e.target.value }))}
                  rows={2}
                  required
                  minLength={10}
                />
              </label>
            </div>

            <div className="material-form-footer">
              <button className="button button-primary" type="submit" disabled={busy || createLen === 0}>
                {pending === "create" ? "Публикуем…" : "Опубликовать"}
              </button>
            </div>
          </form>
        </section>

        <section className="panel news-admin-feed">
          <div className="news-admin-panel-head">
            <h2>Лента</h2>
            <span className="news-admin-panel-hint">{visible.length} из {items.length}</span>
          </div>

          <div className="news-admin-toolbar">
            <div className="news-admin-filters" role="tablist" aria-label="Фильтр новостей">
              {FILTERS.map((entry) => (
                <button
                  key={entry.id}
                  type="button"
                  role="tab"
                  aria-selected={filter === entry.id}
                  className={`news-admin-filter${filter === entry.id ? " is-active" : ""}`}
                  onClick={() => setFilter(entry.id)}
                >
                  {entry.label}
                  <em>{counts[entry.id]}</em>
                </button>
              ))}
            </div>
            <label className="news-admin-search">
              <Icon name="search" size={16} />
              <input
                value={query}
                onChange={(e) => setQuery(e.target.value)}
                placeholder="Поиск по тексту…"
                aria-label="Поиск по новостям"
              />
            </label>
          </div>

          {visible.length === 0 ? (
            <div className="news-admin-empty">
              {query ? "Ничего не найдено по запросу." : filter === "archived" ? "Архив пуст." : "Пока нет активных новостей."}
            </div>
          ) : (
            <ul className="news-admin-cards">
              {visible.map((item) => {
                const isEditing = editingId === item.id;
                const isArchived = item.status === "archived";
                const itemBusy = pending.endsWith(`:${item.id}`);

                return (
                  <li key={item.id} className={`news-admin-card${isArchived ? " is-archived" : ""}${item.important ? " is-important" : ""}${isEditing ? " is-editing" : ""}`}>
                    <div className="news-admin-card-top">
                      <div className="news-admin-card-meta">
                        <span className="news-date">{item.date}</span>
                        {item.important && <span className="news-flag">Важно</span>}
                        {isArchived ? (
                          <span className="status-badge material-status-draft">В архиве</span>
                        ) : (
                          <span className="status-badge material-status-reviewed">В ленте</span>
                        )}
                        <span className="news-admin-version">v{item.version}</span>
                      </div>
                      {!isEditing && (
                        <div className="news-admin-card-actions">
                          {!isArchived && (
                            <>
                              <button type="button" className="button button-ghost" disabled={busy} onClick={() => startEdit(item)}>
                                Изменить
                              </button>
                              <button type="button" className="button button-ghost" disabled={itemBusy} onClick={() => toggleImportant(item)}>
                                {item.important ? "Снять важно" : "Важно"}
                              </button>
                              <button type="button" className="button button-secondary" disabled={itemBusy} onClick={() => archive(item)}>
                                {pending === `archive:${item.id}` ? "…" : "В архив"}
                              </button>
                            </>
                          )}
                          {isArchived && (
                            <button type="button" className="button button-primary" disabled={itemBusy} onClick={() => restore(item)}>
                              {pending === `restore:${item.id}` ? "Восстанавливаем…" : "Разархивировать"}
                            </button>
                          )}
                        </div>
                      )}
                    </div>

                    {isEditing && editForm ? (
                      <form className="news-admin-edit" onSubmit={saveEdit}>
                        <label className="material-field material-field-full">
                          <span>Текст</span>
                          <textarea
                            value={editForm.text}
                            onChange={(e) => setEditForm((current) => ({ ...current, text: e.target.value }))}
                            rows={4}
                            required
                            maxLength={2000}
                          />
                        </label>
                        <label className="material-field-check">
                          <input
                            type="checkbox"
                            checked={editForm.important}
                            onChange={(e) => setEditForm((current) => ({ ...current, important: e.target.checked }))}
                          />
                          <span>Важная новость</span>
                        </label>
                        <label className="material-field material-field-full">
                          <span>Причина изменения <em>не короче 10 символов</em></span>
                          <textarea
                            value={editForm.reason}
                            onChange={(e) => setEditForm((current) => ({ ...current, reason: e.target.value }))}
                            rows={2}
                            required
                            minLength={10}
                          />
                        </label>
                        <div className="material-form-footer">
                          <button className="button button-primary" type="submit" disabled={itemBusy}>
                            {pending === `edit:${item.id}` ? "Сохраняем…" : "Сохранить"}
                          </button>
                          <button className="button button-ghost" type="button" disabled={itemBusy} onClick={cancelEdit}>
                            Отмена
                          </button>
                          <button className="button button-secondary" type="button" disabled={itemBusy} onClick={() => archive(item)}>
                            В архив
                          </button>
                        </div>
                      </form>
                    ) : (
                      <p className="news-admin-card-text">{item.text}</p>
                    )}
                  </li>
                );
              })}
            </ul>
          )}
        </section>
      </div>
    </main>
  );
}
