"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";

export function MentorToggleClient({ employee }) {
  const router = useRouter();
  const [isOpen, setIsOpen] = useState(false);
  const [mode, setMode] = useState("assign");
  const [reason, setReason] = useState("");
  const [isPending, setIsPending] = useState(false);
  const [error, setError] = useState("");
  const [employees, setEmployees] = useState([]);
  const [menteeIds, setMenteeIds] = useState(() => employee.menteeIds ?? []);

  useEffect(() => {
    developmentRepository.getEmployees({ status: "active" })
      .then((response) => setEmployees((response.data.items ?? []).filter((item) => item.id !== employee.id && !item.archived)))
      .catch(() => setEmployees([]));
  }, [employee.id]);

  function openForm(nextMode) {
    setError("");
    setReason("");
    setMode(nextMode);
    setIsOpen(true);
  }

  function cancel() {
    setIsOpen(false);
    setError("");
  }

  async function confirm(event) {
    event.preventDefault();
    setError("");
    setIsPending(true);
    try {
      const isMentor = mode !== "remove";
      await developmentRepository.setMentorStatus(employee.id, {
        isMentor,
        menteeIds: isMentor ? menteeIds : [],
        reason,
        expectedVersion: employee.version,
      });
      setIsOpen(false);
      router.refresh();
    } catch (err) {
      setError(err.message ?? "Не удалось изменить статус наставника.");
    } finally {
      setIsPending(false);
    }
  }

  return (
    <div className="mentor-toggle">
      <div className="mentor-toggle-row">
        {employee.isMentor ? (
          <span className="learning-ready mentor-badge">Наставник · {employee.menteeIds?.length ?? 0} сотрудников · доплата {employee.mentorSupplementByn ?? 720} BYN</span>
        ) : (
          <span className="muted-count">Не наставник</span>
        )}
        {!isOpen && employee.isMentor && <button className="button button-secondary" type="button" onClick={() => openForm("edit")}>Закрепить сотрудников</button>}
        {!isOpen && <button className="button button-secondary" type="button" onClick={() => openForm(employee.isMentor ? "remove" : "assign")}>{employee.isMentor ? "Снять статус наставника" : "Назначить наставником"}</button>}
      </div>
      {isOpen && (
        <form className="stage-form mentor-toggle-form" onSubmit={confirm}>
          <label className="stage-form-wide">
            {mode === "remove" ? "Почему снимаем статус наставника" : mode === "edit" ? "Почему меняем закрепление" : "Почему назначаем наставником"}
            <textarea
              value={reason}
              onChange={(event) => { setReason(event.target.value); setError(""); }}
              rows={2}
              required
              minLength={10}
              placeholder="Коротко объясните решение (не короче 10 символов)"
            />
          </label>
          {mode !== "remove" && (
            <fieldset className="capability-assignment-list">
              <legend>Кого закрепить за наставником</legend>
              {employees.map((item) => (
                <label key={item.id}>
                  <input type="checkbox" checked={menteeIds.includes(item.id)} onChange={() => setMenteeIds((current) => current.includes(item.id) ? current.filter((id) => id !== item.id) : [...current, item.id])} />
                  <span><strong>{item.displayName}</strong><small>{item.jobTitleLabel ?? item.jobTitle}</small></span>
                </label>
              ))}
            </fieldset>
          )}
          <div className="mentor-toggle-actions">
            <button className="button button-primary" type="submit" disabled={isPending}>
              {isPending ? "Сохраняем…" : "Подтвердить"}
            </button>
            <button className="button button-secondary" type="button" onClick={cancel} disabled={isPending}>Отмена</button>
          </div>
          {error && <div className="error-banner">{error}</div>}
        </form>
      )}
    </div>
  );
}
