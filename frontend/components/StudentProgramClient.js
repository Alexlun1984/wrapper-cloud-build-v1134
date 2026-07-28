"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { Icon } from "./Icons";

const stages = [
  { id: "theory", label: "Теория" },
  { id: "practicum", label: "Практикум" },
  { id: "decision", label: "Решение" },
];

const statusLabels = {
  in_progress: "Обучается",
  hired: "Принят в штат",
  rejected: "Отказано",
  withdrawn: "Отчислен",
};

const taskStatusLabels = {
  assigned: "Назначено",
  submitted: "На проверке у куратора",
  reviewed: "Проверено",
};

const reviewResultLabels = {
  passed: "Пройдено",
  needs_rework: "Нужна доработка",
  failed: "Не пройдено",
};

function TaskRow({ task, onSubmitted }) {
  const [comment, setComment] = useState("");
  const [message, setMessage] = useState("");
  const [isPending, setIsPending] = useState(false);

  async function submit(event) {
    event.preventDefault();
    setMessage("");
    setIsPending(true);
    try {
      await developmentRepository.submitStudentTask(task.id, { comment, expectedVersion: task.version });
      setComment("");
      onSubmitted();
    } catch (error) {
      setMessage(error.message ?? "Не удалось отправить задание на проверку.");
    } finally {
      setIsPending(false);
    }
  }

  return (
    <li className="material-list-item panel" style={{ gridTemplateColumns: "1fr" }}>
      <div className="material-list-main">
        <div className="material-list-meta">
          <span>Попытка {task.attempt} из 3</span>
          {task.skillTag && <span>{task.skillTag}</span>}
          {task.dueAt && <span>Срок: {task.dueAt}</span>}
        </div>
        <h2>{task.title}</h2>
        <div className="material-detail-badges">
          <span>{taskStatusLabels[task.status] ?? task.status}</span>
          {task.reviewResult && <span>{reviewResultLabels[task.reviewResult] ?? task.reviewResult}</span>}
        </div>
        {task.status === "reviewed" && task.reviewComment && (
          <p className="material-aside-copy">Комментарий куратора: {task.reviewComment}</p>
        )}
        {task.status === "submitted" && (
          <p className="material-aside-copy">Отправлено: {task.evidenceComment}</p>
        )}
        {task.status === "assigned" && (
          <form className="stage-form" onSubmit={submit}>
            <label className="stage-form-wide">
              Что сделано
              <textarea
                value={comment}
                onChange={(event) => { setComment(event.target.value); setMessage(""); }}
                rows={2}
                required
                placeholder="Опишите выполнение перед отправкой куратору"
              />
            </label>
            <button className="button button-primary" type="submit" disabled={isPending}>
              Отправить на проверку
            </button>
            {message && <div className="error-banner">{message}</div>}
          </form>
        )}
      </div>
    </li>
  );
}

export function StudentProgramClient({ initialStudent, initialTasks }) {
  const [student, setStudent] = useState(initialStudent);
  const [tasks, setTasks] = useState(initialTasks);

  async function refresh() {
    const [studentResponse, tasksResponse] = await Promise.all([
      developmentRepository.getStudent(student.id, "student"),
      developmentRepository.getStudentTasks(student.id, "student"),
    ]);
    setStudent(studentResponse.data);
    setTasks(tasksResponse.data.items);
  }

  const currentStageIndex = stages.findIndex((item) => item.id === student.stage);

  return (
    <div className="learning-detail-layout">
      <article className="learning-content">
        <section className="learning-section panel">
          <div className="learning-section-heading">
            <Icon name="stage" size={20} />
            <h2>Этап программы</h2>
          </div>
          <div className="progression-steps">
            {stages.map((stage, index) => (
              <div key={stage.id} className={`progression-step ${index === currentStageIndex ? "progression-step-ready" : ""}`}>
                <div className="progression-step-heading">
                  <span className="progression-step-number">{index + 1}</span>
                  <strong>{stage.label}</strong>
                </div>
                {index === currentStageIndex && <span className="learning-ready">Текущий этап</span>}
              </div>
            ))}
          </div>
          <div className="material-detail-badges">
            <span>{statusLabels[student.status] ?? student.status}</span>
          </div>
        </section>

        <section className="learning-section panel">
          <div className="learning-section-heading">
            <Icon name="check" size={20} />
            <h2>Задания практикума</h2>
          </div>
          {tasks.length ? (
            <ul className="material-list">
              {tasks.map((task) => <TaskRow key={task.id} task={task} onSubmitted={refresh} />)}
            </ul>
          ) : (
            <p className="material-aside-copy">Куратор ещё не назначил заданий.</p>
          )}
        </section>
      </article>

      <aside className="learning-aside">
        <section className="panel compact-panel">
          <span className="eyebrow">Куратор</span>
          <h2>{student.curatorName || "Не назначен"}</h2>
          <p className="material-aside-copy">Куратор сопровождает практикум и назначает задания. Вопросы по программе — к нему.</p>
        </section>
      </aside>
    </div>
  );
}
