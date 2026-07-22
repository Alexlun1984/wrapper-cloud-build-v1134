"use client";

import Link from "next/link";
import { useMemo, useState } from "react";
import { Icon } from "./Icons";
import { Progress } from "./Progress";
import { StatusPill } from "./StatusPill";

const filters = [
  { value: "all", label: "Все" },
  { value: "risk", label: "Зона риска" },
  { value: "ready", label: "Готовы к решению" },
];

function riskLabel(employee) {
  if (employee.risk === "high") return "Высокий риск";
  if (employee.risk === "medium") return "Средний риск";
  if (employee.risk === "watch") return "Наблюдение";
  return "Без риска";
}

export function HrListClient({ employees }) {
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState("all");

  const visible = useMemo(() => {
    const normalized = query.trim().toLowerCase();
    return employees.filter((employee) => {
      const matchesQuery = !normalized || [employee.name, employee.id, employee.stage, employee.scenario].some((value) => value.toLowerCase().includes(normalized));
      const matchesFilter = filter === "all" || (filter === "risk" && employee.risk !== "safe") || (filter === "ready" && employee.readiness);
      return matchesQuery && matchesFilter;
    });
  }, [employees, filter, query]);

  return (
    <>
      <div className="list-toolbar panel">
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Найти сотрудника</span>
          <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Имя, ID, этап или сценарий" />
        </label>
        <div className="segment-control" aria-label="Фильтр сотрудников">
          {filters.map((item) => (
            <button key={item.value} type="button" className={filter === item.value ? "segment-active" : ""} onClick={() => setFilter(item.value)}>{item.label}</button>
          ))}
        </div>
        <span className="result-count">Показано: <strong>{visible.length}</strong></span>
      </div>

      <div className="employee-table-wrap panel">
        <table className="employee-table">
          <thead>
            <tr><th>Сотрудник</th><th>Текущий этап</th><th>Прогресс</th><th>Состояние</th><th>Следующий шаг</th><th><span className="sr-only">Открыть</span></th></tr>
          </thead>
          <tbody>
            {visible.map((employee) => (
              <tr key={employee.id}>
                <td><div className="employee-identity"><span className="employee-avatar">{employee.name.slice(-2)}</span><div><strong>{employee.name}</strong><span>{employee.id} · {employee.studio}</span></div></div></td>
                <td><strong className="cell-title">{employee.stage}</strong><span className="cell-subtitle">{employee.scenario}</span></td>
                <td className="progress-cell"><Progress value={employee.progress} label="" /></td>
                <td><StatusPill tone={employee.risk}>{riskLabel(employee)}</StatusPill></td>
                <td><span className="next-step-cell">{employee.nextStep}</span></td>
                <td><Link className="row-link" href={`/hr/${employee.id}`} aria-label={`Открыть карточку ${employee.name}`}><Icon name="chevron" size={18} /></Link></td>
              </tr>
            ))}
          </tbody>
        </table>
        {visible.length === 0 && <div className="empty-inline"><strong>Ничего не найдено</strong><span>Измените поиск или фильтр.</span></div>}
      </div>
    </>
  );
}
