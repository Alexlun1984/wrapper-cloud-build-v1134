"use client";

import { useEffect, useMemo, useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

export function LearningTestAttemptPanel({ courseId }) {
  const { user } = useAuth();
  const [test, setTest] = useState(null);
  const [progress, setProgress] = useState(null);
  const [attempts, setAttempts] = useState([]);
  const [answers, setAnswers] = useState({});
  const [state, setState] = useState({ loading: true, pending: false, error: "", result: null });

  useEffect(() => {
    let active = true;
    if (user?.role !== "employee") return undefined;
    Promise.all([
      developmentRepository.getLearningTests(courseId, "employee"),
      developmentRepository.getMyLearningProgress(user.id),
    ]).then(async ([testsResponse, progressResponse]) => {
      if (!active) return;
      const nextTest = testsResponse.data.items[0] ?? null;
      setTest(nextTest);
      setProgress(progressResponse.data);
      if (nextTest) {
        const attemptResponse = await developmentRepository.getLearningTestAttempts(user.id, nextTest.id);
        if (active) setAttempts(attemptResponse.data.items);
      }
      if (active) setState({ loading: false, pending: false, error: "", result: null });
    }).catch((error) => {
      if (active) setState({ loading: false, pending: false, error: toErrorMessage(error), result: null });
    });
    return () => { active = false; };
  }, [courseId, user]);

  const courseProgress = progress?.courses.find((course) => course.courseId === courseId);
  const testProgress = courseProgress?.tests.find((item) => item.id === test?.id);
  const lessonsCompleted = courseProgress?.lessons.every((lesson) => !lesson.required || lesson.status === "completed") ?? false;
  const attemptCount = Math.max(testProgress?.attemptCount ?? 0, attempts.length);
  const attemptsRemaining = test ? Math.max(test.maximumAttempts - attemptCount, 0) : 0;
  const canSubmit = Boolean(test && lessonsCompleted && attemptsRemaining > 0 && test.questions.every((question) => answers[question.id]));
  const sortedQuestions = useMemo(() => test?.questions.slice().sort((left, right) => left.position - right.position) ?? [], [test]);

  if (user?.role !== "employee") return null;
  if (state.loading) return <section className="panel test-attempt-panel"><span className="state-spinner" /> Загружаем тест…</section>;
  if (!test) return null;

  async function submit(event) {
    event.preventDefault();
    setState((value) => ({ ...value, pending: true, error: "", result: null }));
    try {
      const response = await developmentRepository.submitLearningTestAttempt(user.id, {
        testId: test.id,
        testVersion: test.version,
        answers: sortedQuestions.map((question) => ({ questionId: question.id, optionId: answers[question.id] })),
      });
      const attempt = response.data.attempt;
      setProgress(response.data.progress);
      setAttempts((items) => [attempt, ...items]);
      setAnswers({});
      setState({ loading: false, pending: false, error: "", result: attempt });
    } catch (error) {
      setState((value) => ({ ...value, pending: false, error: toErrorMessage(error), result: null }));
    }
  }

  return (
    <section className="panel test-attempt-panel">
      <div className="section-heading">
        <div><span className="eyebrow">Проверка знаний</span><h2>{test.title}</h2></div>
        <span className="test-attempt-counter">Попыток осталось: {attemptsRemaining}</span>
      </div>
      <p>{test.description}</p>
      <div className="test-policy-note">
        <Icon name="shield" size={18} />
        <span>Проходной результат: {test.passPercent}%. Результат не является допуском, практической оценкой или аттестацией.</span>
      </div>
      {!lessonsCompleted && <div className="form-notice notice-warning"><Icon name="alert" size={18} /><span>Перед попыткой завершите все обязательные уроки курса и обновите страницу.</span></div>}
      {state.error && <div className="error-banner">{state.error}</div>}
      {state.result && (
        <div className={state.result.status === "passed" ? "success-banner" : "error-banner"}>
          {state.result.status === "passed" ? "Тест пройден" : "Тест не пройден"}: {state.result.scorePercent}% ({state.result.correctAnswers}/{state.result.totalQuestions}).
        </div>
      )}
      <form className="test-attempt-form" onSubmit={submit}>
        {sortedQuestions.map((question, index) => (
          <fieldset key={question.id} disabled={!lessonsCompleted || attemptsRemaining === 0 || state.pending}>
            <legend>{index + 1}. {question.text}</legend>
            {question.options.map((option) => (
              <label key={option.id}>
                <input type="radio" name={question.id} value={option.id} checked={answers[question.id] === option.id} onChange={() => setAnswers((items) => ({ ...items, [question.id]: option.id }))} />
                <span>{option.text}</span>
              </label>
            ))}
          </fieldset>
        ))}
        <button className="button button-primary" type="submit" disabled={!canSubmit || state.pending}>
          {state.pending ? "Проверяем…" : "Завершить попытку"}
        </button>
      </form>
      {attempts.length > 0 && (
        <div className="test-attempt-history">
          <strong>История попыток</strong>
          {attempts.map((attempt) => (
            <div key={attempt.id}>
              <span>Попытка {attempt.attemptNumber}</span>
              <b className={attempt.status === "passed" ? "attempt-passed" : "attempt-failed"}>{attempt.status === "passed" ? "Пройдено" : "Не пройдено"} · {attempt.scorePercent}%</b>
            </div>
          ))}
        </div>
      )}
    </section>
  );
}
