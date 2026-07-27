"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { requestState } from "@/lib/api/requestState";
import { OperationStatus } from "@/lib/api/statuses";
import { toErrorMessage } from "@/lib/api/errors";
import { roleLabels, userInitials } from "@/lib/auth/demoAuth";
import { Icon } from "./Icons";
import { StatusPill } from "./StatusPill";

const statusFilters = [
  { value: "all", label: "Все" },
  { value: "active", label: "Активные" },
  { value: "blocked", label: "Заблокированные" },
];

function statusTone(status) {
  return status === "blocked" ? "blocked" : "safe";
}

function statusLabel(status) {
  return status === "blocked" ? "Заблокирован" : "Активен";
}

export function UserListClient({ initialUsers }) {
  const router = useRouter();
  const [query, setQuery] = useState("");
  const [status, setStatus] = useState("all");
  const [reloadKey, setReloadKey] = useState(0);
  const [resource, setResource] = useState(() => requestState.success(initialUsers));

  function openUser(id) {
    router.push(`/admin/users/${id}`);
  }

  useEffect(() => {
    let active = true;
    const timer = setTimeout(async () => {
      setResource((current) => requestState.loading(current.data));
      try {
        const response = await developmentRepository.getUsers({
          query,
          status: status === "all" ? undefined : status,
        });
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
  }, [query, status, reloadKey]);

  const visible = resource.data ?? [];
  const isLoading = resource.status === OperationStatus.LOADING;

  return (
    <>
      <div className="list-toolbar panel" aria-busy={isLoading}>
        <label className="search-field">
          <Icon name="search" size={18} />
          <span className="sr-only">Найти учётную запись</span>
          <input
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder="Имя, email, роль или ID"
          />
        </label>
        <div className="segment-control" aria-label="Фильтр по статусу">
          {statusFilters.map((item) => (
            <button
              key={item.value}
              type="button"
              className={status === item.value ? "segment-active" : ""}
              onClick={() => setStatus(item.value)}
            >
              {item.label}
            </button>
          ))}
        </div>
        <span className="result-count">
          {isLoading ? "Обновление…" : <>Показано: <strong>{visible.length}</strong></>}
        </span>
      </div>

      <div className="employee-table-wrap panel">
        <table className="employee-table user-table">
          <thead>
            <tr>
              <th>Пользователь</th>
              <th>Роль</th>
              <th>Статус</th>
              <th>Связанный сотрудник</th>
              <th><span className="sr-only">Открыть</span></th>
            </tr>
          </thead>
          <tbody>
            {visible.map((user) => (
              <tr
                key={user.id}
                className={`employee-row-clickable${user.status === "blocked" ? " employee-row-archived" : ""}`}
                tabIndex={0}
                role="link"
                aria-label={`Открыть карточку ${user.displayName}`}
                onClick={() => openUser(user.id)}
                onKeyDown={(event) => {
                  if (event.key === "Enter" || event.key === " ") {
                    event.preventDefault();
                    openUser(user.id);
                  }
                }}
              >
                <td>
                  <div className="employee-identity">
                    <span className="employee-avatar">{userInitials(user.displayName)}</span>
                    <div>
                      <strong>{user.displayName}</strong>
                      <span>{user.email}</span>
                    </div>
                  </div>
                </td>
                <td><strong className="cell-title">{roleLabels[user.role] ?? user.role}</strong><span className="cell-subtitle">{user.id}</span></td>
                <td><StatusPill tone={statusTone(user.status)}>{statusLabel(user.status)}</StatusPill></td>
                <td><span className="next-step-cell">{user.linkedEmployeeId || "—"}</span></td>
                <td><span className="row-link" aria-hidden="true"><Icon name="chevron" size={18} /></span></td>
              </tr>
            ))}
          </tbody>
        </table>
        {resource.status === OperationStatus.EMPTY && (
          <div className="empty-inline">
            <strong>Ничего не найдено</strong>
            <span>Измените поиск или фильтр.</span>
          </div>
        )}
        {resource.status === OperationStatus.FAILED && (
          <div className="empty-inline state-error">
            <strong>Не удалось получить пользователей</strong>
            <span>{resource.error}</span>
            <button className="button button-secondary" type="button" onClick={() => setReloadKey((value) => value + 1)}>
              Повторить
            </button>
          </div>
        )}
      </div>
    </>
  );
}
