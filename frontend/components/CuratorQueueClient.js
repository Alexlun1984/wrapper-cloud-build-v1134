"use client";

import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { Icon } from "./Icons";

const stageLabels = { theory: "Теория", practicum: "Практикум", decision: "Решение" };
const nextStage = { theory: "practicum", practicum: "decision" };
const statusLabels = {
  in_progress: "Обучается", hired: "Принят в штат", rejected: "Отказано", withdrawn: "Отчислен",
};
const taskStatusLabels = { assigned: "Назначено", submitted: "На проверке", reviewed: "Проверено" };
const reviewResultLabels = { passed: "Пройдено", needs_rework: "Нужна доработка", failed: "Не пройдено" };

function ReviewForm({ task, onDone }) {
  const [result, setResult] = useState("passed");
  const [comment, setComment] = useState("");
  const [error, setError] = useState("");
  const [isPending, setIsPending] = useState(false);

  async function submit(event) {
    event.preventDefault();
    setError("");
    setIsPending(true);
    try {
      await developmentRepository.reviewStudentTask(task.id, { result, comment, expectedVersion: task.version });
      onDone();
    } catch (err) {
      setError(err.message ?? "Не удалось сохранить проверку.");
    } finally {
      setIsPending(false);
    }
  }

  return (
    <form className="stage-form" onSubmit={submit}>
      <p className="material-aside-copy">Отправлено студентом: {task.evidenceComment}</p>
      <div className="stage-form-grid">
        <label>
          Результат
          <select value={result} onChange={(event) => setResult(event.target.value)}>
            <option value="passed">Пройдено</option>
            <option value="needs_rework">Нужна доработка</option>
            <option value="failed">Не пройдено</option>
          </select>
        </label>
        <label className="stage-form-wide">
          Комментарий
          <textarea value={comment} onChange={(event) => setComment(event.target.value)} rows={2} placeholder="Необязательно" />
        </label>
      </div>
      <button className="button button-primary" type="submit" disabled={isPending}>Сохранить проверку</button>
      {error && <div className="error-banner">{error}</div>}
    </form>
  );
}

function AssignTaskForm({ studentId, onDone }) {
  const [title, setTitle] = useState("");
  const [skillTag, setSkillTag] = useState("");
  const [error, setError] = useState("");
  const [isPending, setIsPending] = useState(false);

  async function submit(event) {
    event.preventDefault();
    setError("");
    setIsPending(true);
    try {
      await developmentRepository.createStudentTask(studentId, { title, skillTag });
      setTitle("");
      setSkillTag("");
      onDone();
    } catch (err) {
      setError(err.message ?? "Не удалось назначить задание.");
    } finally {
      setIsPending(false);
    }
  }

  return (
    <form className="stage-form" onSubmit={submit}>
      <div className="stage-form-grid">
        <label className="stage-form-wide">
          Новое задание
          <input value={title} onChange={(event) => setTitle(event.target.value)} required placeholder="Например: повторить технику безопасности" />
        </label>
        <label>
          Навык
          <input value={skillTag} onChange={(event) => setSkillTag(event.target.value)} placeholder="Необязательно" />
        </label>
      </div>
      <button className="button button-secondary" type="submit" disabled={isPending}>Назначить</button>
      {error && <div className="error-banner">{error}</div>}
    </form>
  );
}

function StudentCard({ student, onRefresh }) {
  const [error, setError] = useState("");
  const [recommendationComment, setRecommendationComment] = useState(student.recommendationComment ?? "");
  const pendingReview = student.tasks.filter((task) => task.status === "submitted").length;

  async function advanceStage() {
    const target = nextStage[student.stage];
    if (!target) return;
    setError("");
    try {
      await developmentRepository.updateStudent(student.id, { stage: target, expectedVersion: student.version }, "curator");
      onRefresh();
    } catch (err) {
      setError(err.message ?? "Не удалось перевести на следующий этап.");
    }
  }

  async function recommend(curatorRecommendation) {
    setError("");
    try {
      await developmentRepository.updateStudent(student.id, {
        curatorRecommendation, recommendationComment, expectedVersion: student.version,
      }, "curator");
      onRefresh();
    } catch (err) {
      setError(err.message ?? "Не удалось сохранить рекомендацию.");
    }
  }

  return (
    <details className="video-course panel curator-student-card">
      <summary className="video-course-summary">
        <span className="video-course-summary-title">
          <Icon name="chevron" size={14} className="video-course-chevron" />
          <span className="curator-student-summary-copy">
            <strong>{student.fullName}</strong>
            <small>{student.email}</small>
          </span>
        </span>
        <span className="material-detail-badges">
          <span>{stageLabels[student.stage] ?? student.stage}</span>
          <span>{statusLabels[student.status] ?? student.status}</span>
          {pendingReview > 0 && <span className="video-course-count">{pendingReview} на проверку</span>}
        </span>
      </summary>
      <div className="curator-queue-actions">
        {student.status === "in_progress" && nextStage[student.stage] && (
          <button className="button button-secondary" type="button" onClick={advanceStage}>
            Перевести на этап «{stageLabels[nextStage[student.stage]]}»
          </button>
        )}
        {student.status === "in_progress" && student.stage === "decision" && (
          <div className="stage-form">
            <label className="stage-form-wide">Комментарий к рекомендации<textarea rows={2} value={recommendationComment} onChange={(event) => setRecommendationComment(event.target.value)} /></label>
            <div className="page-header-actions">
              <button className="button button-primary" type="button" onClick={() => recommend("recommend_hire")}>Рекомендовать найм</button>
              <button className="button" type="button" onClick={() => recommend("recommend_reject")}>Рекомендовать отказ</button>
            </div>
            {student.curatorRecommendation && <p className="material-aside-copy">Текущая рекомендация: {student.curatorRecommendation === "recommend_hire" ? "нанять" : "отказать"}. Окончательное решение принимает HR.</p>}
          </div>
        )}
        {error && <div className="error-banner">{error}</div>}

        <ul className="material-list">
          {student.tasks.map((task) => (
            <li key={task.id} className="material-list-item panel curator-task-card">
              <div className="material-list-main">
                <div className="material-list-meta">
                  <span>Попытка {task.attempt} из 3</span>
                  {task.skillTag && <span>{task.skillTag}</span>}
                </div>
                <h2>{task.title}</h2>
                <div className="material-detail-badges">
                  <span>{taskStatusLabels[task.status] ?? task.status}</span>
                  {task.reviewResult && <span>{reviewResultLabels[task.reviewResult] ?? task.reviewResult}</span>}
                </div>
                {student.status === "in_progress" && task.status === "submitted" && <ReviewForm task={task} onDone={onRefresh} />}
                {task.status === "reviewed" && task.reviewComment && (
                  <p className="material-aside-copy">Ваш комментарий: {task.reviewComment}</p>
                )}
              </div>
            </li>
          ))}
        </ul>

        {student.status === "in_progress" && <AssignTaskForm studentId={student.id} onDone={onRefresh} />}
      </div>
    </details>
  );
}

export function CuratorQueueClient({ initialStudents, curatorId }) {
  const [students, setStudents] = useState(initialStudents);

  async function refresh() {
    const studentsResponse = await developmentRepository.getStudents({ curatorId });
    const items = studentsResponse.data.items;
    const taskResponses = await Promise.all(items.map((student) => developmentRepository.getStudentTasks(student.id, "hr")));
    setStudents(items.map((student, index) => ({ ...student, tasks: taskResponses[index].data.items })));
  }

  if (!students.length) {
    return (
      <section className="empty-inline panel learning-empty">
        <Icon name="users" size={24} />
        <strong>В вашем потоке пока нет студентов</strong>
        <span>HR зачислит студента и назначит вас куратором.</span>
      </section>
    );
  }

  const theoryCount = students.filter((student) => student.stage === "theory").length;
  const practicumCount = students.filter((student) => student.stage === "practicum").length;
  const reviewCount = students.reduce((total, student) => total + student.tasks.filter((task) => task.status === "submitted").length, 0);

  return (
    <div className="curator-queue">
      <section className="curator-summary-strip" aria-label="Сводка предварительной программы">
        <div><span>Теория</span><strong>{theoryCount}</strong></div>
        <div><span>Практикум</span><strong>{practicumCount}</strong></div>
        <div><span>Ждут проверки</span><strong>{reviewCount}</strong></div>
      </section>
      <div className="video-library">
        {students.map((student) => <StudentCard key={student.id} student={student} onRefresh={refresh} />)}
      </div>
    </div>
  );
}
