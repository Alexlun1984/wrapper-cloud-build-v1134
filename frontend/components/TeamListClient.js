"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { PracticeStatus } from "@/lib/api/statuses";
import { userInitials } from "@/lib/auth/demoAuth";
import { Icon } from "./Icons";
import { Progress } from "./Progress";
import { StatusPill } from "./StatusPill";

const scopeFilters = [
  { value: "all", label: "Все" },
  { value: "risk", label: "Зона риска" },
  { value: "ready", label: "Готовы к решению" },
];

const practiceFilters = [
  { value: "all", label: "Любая практика" },
  { value: "open", label: "Практика открыта" },
  { value: "awaiting", label: "Ждут проверки" },
  { value: "none", label: "Без практики" },
];

function matchesScope(employee, scope) {
  if (scope === "risk") return Boolean(employee.risk?.isInRiskZone);
  if (scope === "ready") return Boolean(employee.coefficient?.eligibleAfterAttestation);
  return true;
}

function matchesPractice(task, practiceFilter) {
  if (practiceFilter === "all") return true;
  if (practiceFilter === "none") return !task;
  if (!task) return false;
  if (practiceFilter === "awaiting") return task.status === PracticeStatus.AWAITING_REVIEW;
  if (practiceFilter === "open") return task.status !== PracticeStatus.CLOSED;
  return true;
}

function matchesQuery(employee, task, query) {
  if (!query) return true;
  const haystack = [
    employee.id,
    employee.displayName,
    employee.teamId,
    employee.teamTitle,
    employee.branchId,
    employee.branchTitle,
    employee.stage?.title,
    employee.nextStep?.description,
    employee.nextStep?.scenario,
    task?.id,
    task?.title,
    task?.kitCode,
  ].filter(Boolean).join(" ").toLowerCase();
  return haystack.includes(query);
}

export function TeamListClient({ initialEmployees, tasksByEmployeeId }) {
  const [query, setQuery] = useState("");
  const [scope, setScope] = useState("all");
  const [practiceFilter, setPracticeFilter] = useState("all");

  const visible = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return initialEmployees.filter((employee) => {
      const task = tasksByEmployeeId[employee.id];
      return matchesScope(employee, scope)
        && matchesPractice(task, practiceFilter)
        && matchesQuery(employee, task, normalized);
    });
  }, [initialEmployees, practiceFilter, query, scope, tasksByEmployeeId]);

  return (
    <>
      <section className="list-toolbar panel team-toolbar">
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Найти в команде</span>
          <input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Имя, этап, команда или практика"
          />
        </label>
        <div className="segment-control" aria-label="Фильтр по риску">
          {scopeFilters.map((item) => (
            <button
              key={item.value}
              type="button"
              className={scope === item.value ? "segment-active" : ""}
              onClick={() => setScope(item.value)}
            >
              {item.label}
            </button>
          ))}
        </div>
        <div className="segment-control" aria-label="Фильтр по практике">
          {practiceFilters.map((item) => (
            <button
              key={item.value}
              type="button"
              className={practiceFilter === item.value ? "segment-active" : ""}
              onClick={() => setPracticeFilter(item.value)}
            >
              {item.label}
            </button>
          ))}
        </div>
        <span className="result-count">В команде: <strong>{visible.length}</strong> из {initialEmployees.length}</span>
      </section>

      {visible.length > 0 ? (
        <section className="team-grid">
          {visible.map((employee) => {
            const task = tasksByEmployeeId[employee.id];
            return (
              <article className="panel team-card" key={employee.id}>
                <div className="team-card-header">
                  <span className="profile-avatar">{userInitials(employee.displayName)}</span>
                  <span>
                    <h2>{employee.displayName}</h2>
                    <small>{employee.teamTitle ?? employee.branchTitle ?? "Команда не назначена"}</small>
                  </span>
                  <StatusPill tone={employee.risk.isInRiskZone ? employee.risk.severity : "safe"}>
                    {employee.risk.statusLabel}
                  </StatusPill>
                </div>
                <div><span className="eyebrow">Текущий этап</span><strong>{employee.stage.title}</strong></div>
                <Progress value={employee.stage.progressPercent} label="Прогресс" tone={employee.risk.isInRiskZone ? "risk" : "onTrack"} />
                <p>{employee.nextStep.description}</p>
                <Link className="button button-primary" href={`/team/${employee.id}`}>Открыть сотрудника <Icon name="arrow" size={16} /></Link>
                {task && (
                  <Link className="button button-secondary" href={`/practice/${task.id}`}>Открыть практику <Icon name="arrow" size={16} /></Link>
                )}
              </article>
            );
          })}
        </section>
      ) : (
        <div className="empty-inline panel">
          <Icon name="search" size={24} />
          <strong>{initialEmployees.length ? "Никого не найдено" : "В команде пока никого нет"}</strong>
          <span>
            {initialEmployees.length
              ? "Измените поиск или фильтры."
              : "HR назначает сотрудников в команду наставника на карточке сотрудника."}
          </span>
        </div>
      )}
    </>
  );
}
