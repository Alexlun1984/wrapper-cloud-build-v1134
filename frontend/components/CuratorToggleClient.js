"use client";

import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";

export function CuratorToggleClient({ employee }) {
  const router = useRouter();
  const [isOpen, setIsOpen] = useState(false);
  const [mode, setMode] = useState("assign");
  const [reason, setReason] = useState("");
  const [isPending, setIsPending] = useState(false);
  const [error, setError] = useState("");
  const [students, setStudents] = useState([]);
  const [studentIds, setStudentIds] = useState(() => employee.curatedStudentIds ?? []);

  useEffect(() => {
    developmentRepository.getStudents({ status: "in_progress" })
      .then((response) => {
        const items = response.data.items ?? [];
        setStudents(items);
        if (!employee.curatedStudentIds?.length) {
          setStudentIds(items.filter((item) => item.curatorId === employee.id).map((item) => item.id));
        }
      })
      .catch(() => setStudents([]));
  }, [employee.curatedStudentIds, employee.id]);

  async function confirm(event) {
    event.preventDefault();
    setError("");
    setIsPending(true);
    try {
      const assigning = mode !== "remove";
      await developmentRepository.setCuratorStatus(employee.id, {
        isCurator: assigning,
        studentIds: assigning ? studentIds : [],
        reason,
        expectedVersion: employee.version,
      });
      const selected = new Set(assigning ? studentIds : []);
      await Promise.all(students
        .filter((student) => selected.has(student.id) || student.curatorId === employee.id)
        .map((student) => developmentRepository.updateStudent(student.id, {
          curatorId: selected.has(student.id) ? employee.id : "",
          curatorName: selected.has(student.id) ? employee.displayName : "",
          reason,
          expectedVersion: student.version,
        }, "hr")));
      setIsOpen(false);
      router.refresh();
    } catch (err) {
      setError(err.message ?? "Не удалось изменить статус куратора.");
    } finally {
      setIsPending(false);
    }
  }

  return (
    <div className="mentor-toggle">
      <div className="mentor-toggle-row">
        {employee.isCurator
          ? <span className="learning-ready mentor-badge">Куратор</span>
          : <span className="muted-count">Не куратор</span>}
        {!isOpen && employee.isCurator && <button className="button button-secondary" type="button" onClick={() => { setMode("edit"); setReason(""); setError(""); setIsOpen(true); }}>Закрепить студентов</button>}
        {!isOpen && <button className="button button-secondary" type="button" onClick={() => { setMode(employee.isCurator ? "remove" : "assign"); setReason(""); setError(""); setIsOpen(true); }}>{employee.isCurator ? "Снять статус куратора" : "Назначить куратором"}</button>}
      </div>
      {isOpen && (
        <form className="stage-form mentor-toggle-form" onSubmit={confirm}>
          <label className="stage-form-wide">
            {mode === "remove" ? "Почему снимаем статус куратора" : mode === "edit" ? "Почему меняем закрепление" : "Почему назначаем куратором"}
            <textarea value={reason} onChange={(event) => { setReason(event.target.value); setError(""); }} rows={2} required minLength={10} placeholder="Коротко объясните решение (не короче 10 символов)" />
          </label>
          {mode !== "remove" && (
            <fieldset className="capability-assignment-list">
              <legend>Каких студентов закрепить</legend>
              {students.map((student) => (
                <label key={student.id}>
                  <input type="checkbox" checked={studentIds.includes(student.id)} onChange={() => setStudentIds((current) => current.includes(student.id) ? current.filter((id) => id !== student.id) : [...current, student.id])} />
                  <span><strong>{student.fullName}</strong><small>{student.stageLabel ?? student.stage}</small></span>
                </label>
              ))}
            </fieldset>
          )}
          <div className="mentor-toggle-actions">
            <button className="button button-primary" type="submit" disabled={isPending}>{isPending ? "Сохраняем…" : "Подтвердить"}</button>
            <button className="button button-secondary" type="button" disabled={isPending} onClick={() => { setIsOpen(false); setError(""); }}>Отмена</button>
          </div>
          {error && <div className="error-banner">{error}</div>}
        </form>
      )}
    </div>
  );
}
