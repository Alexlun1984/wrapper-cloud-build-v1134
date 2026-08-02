"use client";

import Link from "next/link";
import { useEffect, useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { DemoRole } from "@/lib/auth/demoAuth";
import { formatDateTime } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

const actionLabels = Object.freeze({
  practice_task_assigned: "Практика назначена",
  submission_created: "Попытка отправлена",
  review_created: "Оценка сохранена",
  employee_created: "Сотрудник создан",
  development_plan_assigned: "План назначен",
  attestation_recorded: "Аттестация сохранена",
  coefficient_changed: "Коэффициент изменён",
  coefficient_label_updated: "Название коэффициента изменено",
  employee_profile_updated: "Анкета сотрудника изменена",
  employee_archived: "Сотрудник архивирован",
  practice_reviewer_reassigned: "Проверяющий переназначен",
  practice_request_created: "Запрос на практику создан",
  practice_request_fulfilled: "Запрос на практику выполнен",
  practice_request_declined: "Запрос на практику отклонён",
  stage_created: "Этап создан",
  stage_updated: "Этап изменён",
  stage_archived: "Этап архивирован",
  skill_created: "Навык создан",
  skill_updated: "Навык изменён",
  skill_archived: "Навык архивирован",
  learning_material_created: "Учебный материал создан",
  learning_material_updated: "Учебный материал изменён",
  learning_material_archived: "Учебный материал архивирован",
  learning_material_published: "Учебный материал опубликован",
  learning_course_updated: "Курс изменён",
  learning_course_published: "Курс опубликован",
  learning_lesson_updated: "Урок изменён",
  learning_test_created: "Тест создан",
  learning_test_updated: "Тест изменён",
  learning_test_attempt_submitted: "Попытка теста отправлена",
  user_created: "Учётка создана",
  user_updated: "Учётка изменена",
  user_blocked: "Учётка заблокирована",
  user_unblocked: "Учётка разблокирована",
  news_created: "Новость создана",
  news_updated: "Новость изменена",
  news_archived: "Новость архивирована",
  news_restored: "Новость восстановлена",
  settings_updated: "Настройки обновлены",
});

const entityLabels = Object.freeze({
  practical_task: "Практическое задание",
  employee: "Сотрудник",
  development_stage: "Этап развития",
  skill: "Навык",
  learning_material: "Учебный материал",
  learning_course: "Курс",
  learning_lesson: "Урок",
  learning_test: "Тест",
  learning_test_attempt: "Попытка теста",
  coefficient: "Коэффициент",
  coefficient_level: "Уровень коэффициента",
  team: "Команда",
  practice_request: "Запрос на практику",
  user_account: "Учётная запись",
  news_item: "Новость",
  tenant_settings: "Настройки платформы",
});

const actorLabels = Object.freeze({
  employee: "Сотрудник",
  master: "Наставник",
  hr: "HR",
  admin: "Администратор",
  system: "Система",
});

const decisionLabels = Object.freeze({
  accepted: "принято",
  accepted_with_comments: "принято с замечаниями",
  not_accepted: "не принято",
});

function metadataLabel(metadata) {
  const parts = [];
  if (metadata.decision) parts.push(`решение: ${decisionLabels[metadata.decision] ?? metadata.decision}`);
  if (metadata.score !== undefined) parts.push(`оценка: ${metadata.score}`);
  if (metadata.evidenceCount !== undefined) parts.push(`файлов: ${metadata.evidenceCount}`);
  if (metadata.reassignedOpenTaskCount !== undefined) parts.push(`переназначено заданий: ${metadata.reassignedOpenTaskCount}`);
  if (metadata.reason) parts.push(`причина: ${metadata.reason}`);
  return parts.join(" · ") || "Без дополнительных сведений";
}

function entityHref(event) {
  if (event.entityType === "practical_task") return `/practice/${event.entityId}`;
  if (event.entityType === "employee") return `/hr/${event.entityId}`;
  if (event.entityType === "development_stage") return "/hr/stages";
  if (event.entityType === "skill") return "/hr/skills";
  if (event.entityType === "learning_material") return "/hr/materials";
  if (event.entityType === "learning_course" || event.entityType === "learning_lesson") return "/hr/learning";
  if (event.entityType === "user_account") return "/admin/users";
  if (event.entityType === "news_item") return "/admin/news";
  if (event.entityType === "tenant_settings") return "/admin/settings";
  return "#";
}

function toIsoFromLocal(value) {
  return value ? new Date(value).toISOString() : "";
}

export function AuditListClient({ initialEvents = [] }) {
  const { user } = useAuth();
  const isAdmin = user?.role === DemoRole.ADMIN;
  const [events, setEvents] = useState(initialEvents);
  const [query, setQuery] = useState("");
  const [action, setAction] = useState("all");
  const [actorRole, setActorRole] = useState("");
  const [fromLocal, setFromLocal] = useState("");
  const [toLocal, setToLocal] = useState("");
  const [message, setMessage] = useState("");
  const [loading, setLoading] = useState(false);

  const from = toIsoFromLocal(fromLocal);
  const to = toIsoFromLocal(toLocal);

  useEffect(() => {
    if (!isAdmin) {
      setEvents(initialEvents);
      return;
    }
    let cancelled = false;
    setLoading(true);
    developmentRepository.getAuditEvents({ limit: 200, asAdmin: true })
      .then((response) => {
        if (!cancelled) setEvents(response.data.items);
      })
      .catch((error) => {
        if (!cancelled) setMessage(error.message ?? "Не удалось загрузить полный журнал.");
      })
      .finally(() => {
        if (!cancelled) setLoading(false);
      });
    return () => { cancelled = true; };
  }, [initialEvents, isAdmin]);

  const actions = useMemo(() => [...new Set(events.map((event) => event.action))], [events]);
  const visible = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return events.filter((event) => {
      if (action !== "all" && event.action !== action) return false;
      return !normalized || JSON.stringify(event).toLowerCase().includes(normalized);
    });
  }, [action, events, query]);

  const auditSummary = useMemo(() => {
    const today = new Date().toDateString();
    return {
      total: events.length,
      visible: visible.length,
      today: events.filter((event) => new Date(event.occurredAt).toDateString() === today).length,
      actors: new Set(events.map((event) => event.actor?.role).filter(Boolean)).size,
      entities: new Set(events.map((event) => event.entityType).filter(Boolean)).size,
    };
  }, [events, visible]);
  const activeAdminFilterCount = [actorRole, fromLocal, toLocal].filter(Boolean).length;

  async function applyAdminFilters() {
    setMessage("");
    setLoading(true);
    try {
      const response = await developmentRepository.getAuditEvents({
        actorRole,
        from,
        to,
        limit: 200,
        asAdmin: true,
      });
      setEvents(response.data.items);
    } catch (error) {
      setMessage(error.message ?? "Не удалось применить фильтры.");
    } finally {
      setLoading(false);
    }
  }

  async function resetAdminFilters() {
    setActorRole("");
    setFromLocal("");
    setToLocal("");
    setMessage("");
    setLoading(true);
    try {
      const response = await developmentRepository.getAuditEvents({ limit: 200, asAdmin: true });
      setEvents(response.data.items);
    } catch (error) {
      setMessage(error.message ?? "Не удалось сбросить фильтры.");
    } finally {
      setLoading(false);
    }
  }

  function downloadVisible() {
    const blob = new Blob([`${JSON.stringify(visible, null, 2)}\n`], { type: "application/json;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = `wrapper-audit-${new Date().toISOString().slice(0, 10)}.json`;
    anchor.click();
    URL.revokeObjectURL(url);
  }

  async function exportFullJson() {
    setMessage("");
    try {
      const payload = await developmentRepository.exportAuditEvents({
        actorRole,
        from,
        to,
        limit: 1000,
      });
      const blob = new Blob([JSON.stringify(payload, null, 2)], { type: "application/json" });
      const url = URL.createObjectURL(blob);
      const link = document.createElement("a");
      link.href = url;
      link.download = "audit-events.json";
      link.click();
      URL.revokeObjectURL(url);
    } catch (error) {
      setMessage(error.message ?? "Не удалось экспортировать журнал.");
    }
  }

  return (
    <>
      <section className="panel audit-overview-strip" aria-label="Сводка журнала аудита">
        <div><span>В журнале</span><strong>{auditSummary.total}</strong><small>событий загружено</small></div>
        <div><span>Показано</span><strong>{auditSummary.visible}</strong><small>после быстрых фильтров</small></div>
        <div><span>Сегодня</span><strong>{auditSummary.today}</strong><small>новых событий</small></div>
        <div><span>Роли</span><strong>{auditSummary.actors}</strong><small>типов авторов</small></div>
        <div><span>Объекты</span><strong>{auditSummary.entities}</strong><small>типов записей</small></div>
      </section>
      {isAdmin && (
        <details className="panel audit-filter-drawer">
          <summary><span><Icon name="filter" size={17} /><span><strong>Расширенные фильтры</strong><small>Роль автора и диапазон дат</small></span></span>{activeAdminFilterCount ? <span className="audit-filter-count">{activeAdminFilterCount}</span> : <span>Не применены</span>}</summary>
          <div className="onboarding-form audit-admin-filters">
          <div className="audit-filter-title"><Icon name="filter" size={17} /><strong>Расширенные фильтры</strong></div>
          <label>
            Роль актора
            <select value={actorRole} onChange={(event) => setActorRole(event.target.value)}>
              <option value="">Все</option>
              <option value="employee">Сотрудник</option>
              <option value="master">Наставник</option>
              <option value="hr">HR</option>
              <option value="admin">Администратор</option>
            </select>
          </label>
          <label>
            С
            <input type="datetime-local" value={fromLocal} onChange={(event) => setFromLocal(event.target.value)} />
          </label>
          <label>
            По
            <input type="datetime-local" value={toLocal} onChange={(event) => setToLocal(event.target.value)} />
          </label>
          <div className="button-row">
            <button type="button" className="button" onClick={applyAdminFilters} disabled={loading}>
              Применить
            </button>
            <button type="button" className="button button-secondary" onClick={resetAdminFilters} disabled={loading || !activeAdminFilterCount}>
              Сбросить
            </button>
            <button type="button" className="button button-primary" onClick={exportFullJson}>
              <Icon name="download" size={16} /> Экспорт JSON
            </button>
          </div>
          </div>
        </details>
      )}

      {message && <div className="form-notice">{message}</div>}

      <section className="list-toolbar panel audit-toolbar">
        <span className="audit-result-count"><strong>{visible.length}</strong> событий</span>
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Поиск по журналу</span>
          <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Операция, объект или пользователь" />
        </label>
        <label className="audit-select">
          <span className="sr-only">Тип действия</span>
          <select value={action} onChange={(event) => setAction(event.target.value)}>
            <option value="all">Все действия</option>
            {actions.map((item) => (
              <option key={item} value={item}>{actionLabels[item] ?? item}</option>
            ))}
          </select>
        </label>
        {!isAdmin && (
          <button className="button button-secondary" type="button" onClick={downloadVisible} disabled={!visible.length}>
            <Icon name="download" size={16} /> Скачать журнал
          </button>
        )}
      </section>

      <section className="panel audit-table-wrap">
        <table className="audit-table">
          <thead>
            <tr>
              <th>Время</th>
              <th>Действие</th>
              <th>Объект</th>
              <th>Автор</th>
              <th>Подробности</th>
            </tr>
          </thead>
          <tbody>
            {visible.map((event) => (
              <tr key={event.eventId}>
                <td className="audit-time"><strong>{formatDateTime(event.occurredAt)}</strong></td>
                <td className="audit-action"><strong>{actionLabels[event.action] ?? "Действие выполнено"}</strong></td>
                <td className="audit-entity"><Link href={entityHref(event)}>{entityLabels[event.entityType] ?? "Запись"}</Link></td>
                <td className="audit-actor"><strong>{actorLabels[event.actor.role] ?? "Система"}</strong></td>
                <td className="audit-details"><span title={metadataLabel(event.metadata ?? {})}>{metadataLabel(event.metadata ?? {})}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
        {!visible.length && !loading && (
          <div className="empty-inline">
            <strong>События не найдены</strong>
            <span>Измените поисковый запрос или фильтр.</span>
          </div>
        )}
        {loading && (
          <div className="empty-inline">
            <strong>Загружаем журнал…</strong>
          </div>
        )}
      </section>
    </>
  );
}
