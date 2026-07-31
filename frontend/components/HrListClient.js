"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { requestState } from "@/lib/api/requestState";
import { OperationStatus } from "@/lib/api/statuses";
import { toErrorMessage } from "@/lib/api/errors";
import { userInitials } from "@/lib/auth/demoAuth";
import { formatSalary } from "@/lib/formatters";
import { Icon } from "./Icons";
import { Progress } from "./Progress";
import { StatusPill } from "./StatusPill";

const ratingItems = [
  { key: "loyalty", short: "Л", label: "Лояльность" },
  { key: "speed", short: "С", label: "Скорость" },
  { key: "trainability", short: "О", label: "Обучаемость" },
  { key: "quality", short: "К", label: "Качество" },
];

function metricValue(value) {
  return value === null || value === undefined || value === "" ? "—" : value;
}

const filters = [
  { value: "all", label: "Все" },
  { value: "risk", label: "Зона риска" },
  { value: "ready", label: "Готовы к решению" },
];

function riskLabel(employee) {
  if (employee.risk.severity === "high") return "Высокий риск";
  if (employee.risk.severity === "medium") return "Средний риск";
  if (employee.risk.severity === "watch") return "Наблюдение";
  return employee.risk.statusLabel;
}

export function HrListClient({ initialEmployees, initialFilter = "all", lockScope = false }) {
  const router = useRouter();
  const [query, setQuery] = useState("");
  const [filter, setFilter] = useState(initialFilter);
  const [includeArchived, setIncludeArchived] = useState(false);
  const [reloadKey, setReloadKey] = useState(0);
  const [resource, setResource] = useState(() => requestState.success(initialEmployees));

  function openEmployee(id) {
    router.push(`/hr/${id}`);
  }

  useEffect(() => {
    let active = true;
    const timer = setTimeout(async () => {
      setResource((current) => requestState.loading(current.data));
      try {
        const response = await developmentRepository.getEmployees({ query, scope: filter, includeArchived });
        if (!active) return;
        setResource(response.data.items.length ? requestState.success(response.data.items) : requestState.empty());
      } catch (error) {
        if (active) setResource(requestState.failed(toErrorMessage(error)));
      }
    }, 180);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [filter, query, includeArchived, reloadKey]);

  const visible = resource.data ?? [];
  const isLoading = resource.status === OperationStatus.LOADING;

  return (
    <>
      <div className="list-toolbar panel" aria-busy={isLoading}>
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Найти сотрудника</span>
          <input value={query} onChange={(event) => setQuery(event.target.value)} placeholder="Имя, этап или сценарий" />
        </label>
        {!lockScope && <div className="segment-control" aria-label="Фильтр сотрудников">
          {filters.map((item) => (
            <button key={item.value} type="button" className={filter === item.value ? "segment-active" : ""} onClick={() => setFilter(item.value)}>{item.label}</button>
          ))}
        </div>}
        <label className="stage-archive-toggle">
          <input type="checkbox" checked={includeArchived} onChange={(event) => setIncludeArchived(event.target.checked)} />
          Показывать удалённых
        </label>
        <span className="result-count">{isLoading ? "Обновление…" : <>Показано: <strong>{visible.length}</strong></>}</span>
      </div>

      <div className="employee-table-wrap panel">
        <table className="employee-table">
          <thead>
            <tr><th className="employee-table-index-head">№</th><th>Сотрудник</th><th>Квалификация</th><th>Коэффициенты</th><th>Оценки</th><th>Развитие</th><th>Состояние</th><th>Заработная плата</th><th><span className="sr-only">Открыть</span></th></tr>
          </thead>
          <tbody>
            {visible.map((employee, index) => (
              <tr
                key={employee.id}
                className={`employee-row-clickable${employee.archived ? " employee-row-archived" : ""}`}
                tabIndex={0}
                role="link"
                aria-label={`Открыть карточку ${employee.displayName}`}
                onClick={() => openEmployee(employee.id)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    openEmployee(employee.id);
                  }
                }}
              >
                <td className="employee-table-index">{index + 1}</td>
                <td><div className="employee-identity">{employee.photo ? <img className="employee-avatar employee-photo" src={employee.photo} alt={`Фото: ${employee.displayName}`} /> : <span className="employee-avatar employee-photo-placeholder">{userInitials(employee.displayName)}</span>}<div><strong>{employee.displayName}{employee.isMentor && <span className="mentor-badge-inline" title="Наставник">Наставник</span>}</strong><span>{employee.branchTitle ?? "Филиал не указан"}{employee.archived ? " · в архиве" : ""}</span></div></div></td>
                <td><span className="employee-qualification">{employee.qualification || "Не указана"}</span></td>
                <td>
                  <div className="employee-coefficients" aria-label="Коэффициенты">
                    <span title="Полиуретан"><small>ПУ</small><strong>{metricValue(employee.sourceCoefficients?.polyurethane)}</strong></span>
                    <span title="ПВХ"><small>ПВХ</small><strong>{metricValue(employee.sourceCoefficients?.pvc)}</strong></span>
                  </div>
                </td>
                <td>
                  <div className="employee-ratings" aria-label="Оценки">
                    {ratingItems.map((item) => (
                      <span key={item.key} title={`${item.label}: ${metricValue(employee.ratings?.[item.key])}`}>
                        <small>{item.short}</small><strong>{metricValue(employee.ratings?.[item.key])}</strong>
                      </span>
                    ))}
                  </div>
                </td>
                <td className="employee-development-cell">
                  <strong className="cell-title">{employee.stage.title}</strong>
                  <span className="cell-subtitle">{employee.nextStep.description}</span>
                  <div className="progress-cell"><Progress value={employee.stage.progressPercent} label="" tone={employee.risk.isInRiskZone ? "risk" : "onTrack"} /></div>
                </td>
                <td>{employee.archived ? <StatusPill tone="watch">Удалён</StatusPill> : <StatusPill tone={employee.risk.severity}>{riskLabel(employee)}</StatusPill>}</td>
                <td className="employee-salary">{formatSalary(employee.salaryByn)}</td>
                <td><span className="row-link" aria-hidden="true"><Icon name="chevron" size={18} /></span></td>
              </tr>
            ))}
          </tbody>
        </table>
        {resource.status === OperationStatus.EMPTY && <div className="empty-inline"><strong>Ничего не найдено</strong><span>Измените поиск или фильтр.</span></div>}
        {resource.status === OperationStatus.FAILED && <div className="empty-inline state-error"><strong>Не удалось получить сотрудников</strong><span>{resource.error}</span><button className="button button-secondary" type="button" onClick={() => setReloadKey((value) => value + 1)}>Повторить</button></div>}
      </div>
    </>
  );
}
