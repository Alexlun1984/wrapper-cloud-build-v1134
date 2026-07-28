"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";

export function MentorToggleClient({ employee }) {
  const router = useRouter();
  const [isOpen, setIsOpen] = useState(false);
  const [reason, setReason] = useState("");
  const [isPending, setIsPending] = useState(false);
  const [error, setError] = useState("");

  function openForm() {
    setError("");
    setReason("");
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
      await developmentRepository.setMentorStatus(employee.id, {
        isMentor: !employee.isMentor, reason, expectedVersion: employee.version,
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
          <span className="learning-ready mentor-badge">Наставник</span>
        ) : (
          <span className="muted-count">Не наставник</span>
        )}
        {!isOpen && (
          <button className="button button-secondary" type="button" onClick={openForm}>
            {employee.isMentor ? "Снять статус наставника" : "Назначить наставником"}
          </button>
        )}
      </div>
      {isOpen && (
        <form className="stage-form mentor-toggle-form" onSubmit={confirm}>
          <label className="stage-form-wide">
            {employee.isMentor ? "Почему снимаем статус наставника" : "Почему назначаем наставником"}
            <textarea
              value={reason}
              onChange={(event) => { setReason(event.target.value); setError(""); }}
              rows={2}
              required
              minLength={10}
              placeholder="Коротко объясните решение (не короче 10 символов)"
            />
          </label>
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
