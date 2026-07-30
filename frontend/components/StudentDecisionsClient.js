"use client";

import { useEffect, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";

function DecisionCard({ student, onDone }) {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  async function decide(status) {
    setPending(true);
    setError("");
    try {
      await developmentRepository.updateStudent(student.id, { status, expectedVersion: student.version }, "hr");
      onDone();
    } catch (err) {
      setError(err.message ?? "Не удалось сохранить решение.");
    } finally {
      setPending(false);
    }
  }
  return (
    <article className="panel compact-panel">
      <span className="eyebrow">Этап решения</span><h2>{student.fullName}</h2>
      <p>{student.email} · куратор: {student.curatorName}</p>
      <p><strong>Рекомендация:</strong> {student.curatorRecommendation === "recommend_hire" ? "нанять" : student.curatorRecommendation === "recommend_reject" ? "отказать" : "ещё не дана"}</p>
      {student.recommendationComment && <p>{student.recommendationComment}</p>}
      <div className="page-header-actions">
        <button className="button button-primary" disabled={pending} onClick={() => decide("hired")} type="button">Подтвердить найм</button>
        <button className="button" disabled={pending} onClick={() => decide("rejected")} type="button">Отказать</button>
        <button className="button" disabled={pending} onClick={() => decide("withdrawn")} type="button">Отчислить</button>
      </div>
      {error && <div className="error-banner">{error}</div>}
    </article>
  );
}

export function StudentDecisionsClient() {
  const [students, setStudents] = useState([]);
  const [error, setError] = useState("");
  async function refresh() {
    try {
      const response = await developmentRepository.getStudents({ stage: "decision", status: "in_progress" });
      setStudents(response.data.items ?? []);
    } catch (err) {
      setError(err.message ?? "Не удалось загрузить студентов.");
    }
  }
  useEffect(() => { refresh(); }, []);
  if (error) return <div className="error-banner">{error}</div>;
  if (!students.length) return <section className="panel compact-panel"><h2>Решений пока нет</h2><p>На этапе decision нет активных студентов.</p></section>;
  return <section className="card-grid">{students.map((student) => <DecisionCard key={student.id} student={student} onDone={refresh} />)}</section>;
}
