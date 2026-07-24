"use client";

import { useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { Icon } from "./Icons";

function newTest(courses) {
  const suffix = Date.now().toString().slice(-6);
  return {
    id: `TEST-${suffix}`,
    courseId: courses[0]?.id ?? "",
    title: "Новый учебный тест",
    description: "",
    passPercent: 80,
    maximumAttempts: 2,
    status: "draft",
    questions: [{
      id: `TEST-${suffix}-Q1`,
      text: "Введите вопрос",
      position: 1,
      options: [
        { id: `TEST-${suffix}-Q1-A`, text: "Правильный вариант" },
        { id: `TEST-${suffix}-Q1-B`, text: "Другой вариант" },
      ],
      correctOptionId: `TEST-${suffix}-Q1-A`,
    }],
    isNew: true,
  };
}

export function LearningTestAdminClient({ initialTests, courses }) {
  const [tests, setTests] = useState(initialTests);
  const [selectedId, setSelectedId] = useState(initialTests[0]?.id ?? "");
  const [reason, setReason] = useState("Актуализация согласованного учебного теста");
  const [state, setState] = useState({ pending: false, message: "", error: "" });
  const selected = useMemo(() => tests.find((test) => test.id === selectedId), [selectedId, tests]);

  function updateTest(patch) {
    setTests((items) => items.map((test) => test.id === selectedId ? { ...test, ...patch } : test));
  }

  function updateQuestion(questionId, patch) {
    updateTest({
      questions: selected.questions.map((question) => question.id === questionId ? { ...question, ...patch } : question),
    });
  }

  function updateOption(questionId, optionId, patch) {
    const question = selected.questions.find((item) => item.id === questionId);
    updateQuestion(questionId, {
      options: question.options.map((option) => option.id === optionId ? { ...option, ...patch } : option),
    });
  }

  function addQuestion() {
    const number = selected.questions.length + 1;
    const questionId = `${selected.id}-Q${number}`;
    updateTest({
      questions: [...selected.questions, {
        id: questionId,
        text: "Новый вопрос",
        position: number,
        options: [
          { id: `${questionId}-A`, text: "Правильный вариант" },
          { id: `${questionId}-B`, text: "Другой вариант" },
        ],
        correctOptionId: `${questionId}-A`,
      }],
    });
  }

  function addOption(questionId) {
    const question = selected.questions.find((item) => item.id === questionId);
    const letter = String.fromCharCode(65 + question.options.length);
    updateQuestion(questionId, {
      options: [...question.options, { id: `${questionId}-${letter}`, text: "Новый вариант" }],
    });
  }

  function removeQuestion(questionId) {
    if (selected.questions.length === 1) return;
    updateTest({ questions: selected.questions.filter((question) => question.id !== questionId) });
  }

  function removeOption(questionId, optionId) {
    const question = selected.questions.find((item) => item.id === questionId);
    if (question.options.length === 2) return;
    const nextOptions = question.options.filter((option) => option.id !== optionId);
    updateQuestion(questionId, {
      options: nextOptions,
      correctOptionId: question.correctOptionId === optionId ? nextOptions[0].id : question.correctOptionId,
    });
  }

  async function reload(preferredId) {
    const response = await developmentRepository.getLearningTests();
    setTests(response.data.items);
    setSelectedId(preferredId ?? response.data.items[0]?.id ?? "");
  }

  async function save() {
    setState({ pending: true, message: "", error: "" });
    const payload = {
      ...(selected.isNew ? { id: selected.id, courseId: selected.courseId } : {}),
      title: selected.title,
      description: selected.description,
      passPercent: Number(selected.passPercent),
      maximumAttempts: Number(selected.maximumAttempts),
      status: selected.status,
      questions: selected.questions.map((question, index) => ({
        ...question,
        position: index + 1,
        options: question.options.map((option) => ({ ...option })),
      })),
      reason,
      ...(!selected.isNew ? { expectedVersion: selected.version } : {}),
    };
    try {
      if (selected.isNew) await developmentRepository.createLearningTest(payload);
      else await developmentRepository.updateLearningTest(selected.id, payload);
      await reload(selected.id);
      setState({ pending: false, message: "Тест сохранён. Версия и изменение записаны в аудит.", error: "" });
    } catch (error) {
      setState({ pending: false, message: "", error: toErrorMessage(error) });
    }
  }

  function startCreate() {
    const test = newTest(courses);
    setTests((items) => [...items.filter((item) => !item.isNew), test]);
    setSelectedId(test.id);
    setState({ pending: false, message: "", error: "" });
  }

  return (
    <div className="test-admin-layout">
      <aside className="panel test-admin-sidebar">
        <div className="section-heading">
          <div><span className="eyebrow">Каталог</span><h2>Учебные тесты</h2></div>
          <button className="icon-button" type="button" aria-label="Создать тест" onClick={startCreate}><Icon name="plus" /></button>
        </div>
        <div className="test-admin-list">
          {tests.map((test) => (
            <button key={test.id} type="button" className={selectedId === test.id ? "is-selected" : ""} onClick={() => setSelectedId(test.id)}>
              <strong>{test.title}</strong>
              <span>{test.id} · {test.status === "published" ? "Опубликован" : test.status === "archived" ? "Архив" : "Черновик"}</span>
            </button>
          ))}
        </div>
        <button className="button button-secondary" type="button" onClick={startCreate}>Создать тест</button>
      </aside>

      {selected && (
        <section className="panel test-admin-editor">
          <div className="section-heading">
            <div><span className="eyebrow">{selected.isNew ? "Новый тест" : `Версия ${selected.version}`}</span><h2>{selected.id}</h2></div>
            <span className={`test-status test-status-${selected.status}`}>{selected.status}</span>
          </div>

          {state.message && <div className="success-banner">{state.message}</div>}
          {state.error && <div className="error-banner">{state.error}</div>}

          <div className="test-admin-fields">
            {selected.isNew && <label>ID теста<input value={selected.id} onChange={(event) => {
              const id = event.target.value.toUpperCase();
              updateTest({ id });
              setSelectedId(id);
            }} /></label>}
            <label>Курс<select value={selected.courseId} disabled={!selected.isNew} onChange={(event) => updateTest({ courseId: event.target.value })}>
              {courses.map((course) => <option key={course.id} value={course.id}>{course.title}</option>)}
            </select></label>
            <label>Название<input value={selected.title} onChange={(event) => updateTest({ title: event.target.value })} /></label>
            <label className="test-admin-wide">Описание<textarea rows="2" value={selected.description} onChange={(event) => updateTest({ description: event.target.value })} /></label>
            <label>Проходной балл, %<input type="number" min="1" max="100" value={selected.passPercent} onChange={(event) => updateTest({ passPercent: event.target.value })} /></label>
            <label>Максимум попыток<input type="number" min="1" max="10" value={selected.maximumAttempts} onChange={(event) => updateTest({ maximumAttempts: event.target.value })} /></label>
            <label>Статус<select value={selected.status} onChange={(event) => updateTest({ status: event.target.value })}>
              <option value="draft">Черновик</option><option value="published">Опубликован</option><option value="archived">Архив</option>
            </select></label>
          </div>

          <div className="test-question-list">
            {selected.questions.map((question, questionIndex) => (
              <article className="test-question-editor" key={question.id}>
                <div className="test-question-heading">
                  <strong>Вопрос {questionIndex + 1}</strong>
                  <button className="button button-ghost" type="button" disabled={selected.questions.length === 1} onClick={() => removeQuestion(question.id)}>Удалить</button>
                </div>
                <label>ID<input value={question.id} onChange={(event) => updateQuestion(question.id, { id: event.target.value.toUpperCase() })} /></label>
                <label>Текст<textarea rows="2" value={question.text} onChange={(event) => updateQuestion(question.id, { text: event.target.value })} /></label>
                <div className="test-option-list">
                  {question.options.map((option) => (
                    <div className="test-option-editor" key={option.id}>
                      <input type="radio" name={`correct-${question.id}`} checked={question.correctOptionId === option.id} onChange={() => updateQuestion(question.id, { correctOptionId: option.id })} aria-label="Правильный вариант" />
                      <input value={option.id} onChange={(event) => updateOption(question.id, option.id, { id: event.target.value.toUpperCase() })} aria-label="ID варианта" />
                      <input value={option.text} onChange={(event) => updateOption(question.id, option.id, { text: event.target.value })} aria-label="Текст варианта" />
                      <button className="icon-button" type="button" disabled={question.options.length === 2} onClick={() => removeOption(question.id, option.id)} aria-label="Удалить вариант"><Icon name="close" size={15} /></button>
                    </div>
                  ))}
                </div>
                <button className="button button-secondary" type="button" disabled={question.options.length >= 8} onClick={() => addOption(question.id)}>Добавить вариант</button>
              </article>
            ))}
          </div>
          <button className="button button-secondary" type="button" disabled={selected.questions.length >= 50} onClick={addQuestion}>Добавить вопрос</button>
          <label className="test-reason">Основание изменения<textarea rows="2" value={reason} onChange={(event) => setReason(event.target.value)} /></label>
          <div className="test-admin-actions">
            <small>Ключи ответов доступны только администратору и не возвращаются сотруднику.</small>
            <button className="button button-primary" type="button" disabled={state.pending} onClick={save}>{state.pending ? "Сохраняем…" : "Сохранить тест"}</button>
          </div>
        </section>
      )}
    </div>
  );
}
