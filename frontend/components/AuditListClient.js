"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { formatDateTime } from "@/lib/formatters";
import { Icon } from "./Icons";

const actionLabels = Object.freeze({
  practice_task_assigned: "Практика назначена",
  submission_created: "Попытка отправлена",
  review_created: "Оценка зафиксирована",
  employee_created: "Сотрудник создан",
  development_plan_assigned: "План назначен",
  attestation_recorded: "Аттестация зафиксирована",
  coefficient_changed: "Коэффициент изменён",
  employee_profile_updated: "Анкета сотрудника изменена",
  practice_reviewer_reassigned: "Проверяющий переназначен",
  stage_created: "Этап создан",
  stage_updated: "Этап изменён",
  stage_archived: "Этап архивирован",
  skill_created: "Навык создан",
  skill_updated: "Навык изменён",
  skill_archived: "Навык архивирован",
  learning_material_created: "Учебный материал создан",
  learning_material_updated: "Учебный материал изменён",
  learning_material_archived: "Учебный материал архивирован",
});

const entityLabels = Object.freeze({
  practical_task: "Практическое задание",
  employee: "Сотрудник",
  development_stage: "Этап развития",
  skill: "Навык",
  learning_material: "Учебный материал",
  coefficient: "Коэффициент",
  team: "Команда",
});

const actorLabels = Object.freeze({
  employee: "Сотрудник",
  master: "Мастер",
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
  if (metadata.reason) parts.push(`основание: ${metadata.reason}`);
  return parts.join(" · ") || "Дополнительные поля отсутствуют";
}

function entityHref(event) {
  if (event.entityType === "practical_task") return `/practice/${event.entityId}`;
  if (event.entityType === "employee") return `/hr/${event.entityId}`;
  if (event.entityType === "development_stage") return "/hr/stages";
  if (event.entityType === "skill") return "/hr/skills";
  if (event.entityType === "learning_material") return "/hr/materials";
  return "#";
}

export function AuditListClient({ initialEvents }) {
  const [query, setQuery] = useState("");
  const [action, setAction] = useState("all");
  const actions = useMemo(() => [...new Set(initialEvents.map((event) => event.action))], [initialEvents]);
  const visible = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return initialEvents.filter((event) => {
      if (action !== "all" && event.action !== action) return false;
      return !normalized || JSON.stringify(event).toLowerCase().includes(normalized);
    });
  }, [action, initialEvents, query]);

  function download() {
    const blob = new Blob([`${JSON.stringify(visible, null, 2)}\n`], { type: "application/json;charset=utf-8" });
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = `wrapper-audit-${new Date().toISOString().slice(0, 10)}.json`;
    anchor.click();
    URL.revokeObjectURL(url);
  }

  return (
    <>
      <section className="list-toolbar panel audit-toolbar">
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Поиск по журналу</span>
          <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Операция, объект или пользователь" />
        </label>
        <label className="audit-select">
          <span className="sr-only">Тип действия</span>
          <select value={action} onChange={(event) => setAction(event.target.value)}>
            <option value="all">Все действия</option>
            {actions.map((item) => <option key={item} value={item}>{actionLabels[item] ?? item}</option>)}
          </select>
        </label>
        <button className="button button-secondary" type="button" onClick={download} disabled={!visible.length}><Icon name="download" size={16} /> Скачать JSON</button>
      </section>

      <section className="panel audit-table-wrap">
        <table className="audit-table">
          <thead><tr><th>Время</th><th>Действие</th><th>Объект</th><th>Автор</th><th>Контекст</th></tr></thead>
          <tbody>
            {visible.map((event) => (
              <tr key={event.eventId}>
                <td><strong>{formatDateTime(event.occurredAt)}</strong></td>
                <td><strong>{actionLabels[event.action] ?? "Действие выполнено"}</strong></td>
                <td><Link href={entityHref(event)}>{entityLabels[event.entityType] ?? "Запись"}</Link></td>
                <td><strong>{actorLabels[event.actor.role] ?? "Система"}</strong></td>
                <td><span>{metadataLabel(event.metadata)}</span></td>
              </tr>
            ))}
          </tbody>
        </table>
        {!visible.length && <div className="empty-inline"><strong>События не найдены</strong><span>Измените поисковый запрос или фильтр.</span></div>}
      </section>
    </>
  );
}
