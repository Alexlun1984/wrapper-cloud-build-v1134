"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ErrorCode, RepositoryError } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { Icon } from "./Icons";

function AnswerPanel({ answer }) {
  if (!answer.confident) {
    return (
      <div className="ai-answer ai-answer-unconfident">
        <Icon name="alert" size={17} />
        <span>{answer.answer}</span>
      </div>
    );
  }
  return (
    <div className="ai-answer">
      <p>{answer.answer}</p>
      {answer.sources?.length > 0 && (
        <div className="ai-answer-sources">
          <span className="ai-answer-sources-label">Источники</span>
          {answer.sources.map((source) => (
            <Link key={source.materialId} className="ai-source-chip" href={`/learning/materials/${encodeURIComponent(source.materialId)}`}>
              <Icon name="book" size={14} />
              <span>{source.title}</span>
            </Link>
          ))}
        </div>
      )}
    </div>
  );
}

export function AIMentorClient() {
  const [question, setQuestion] = useState("");
  const [exchanges, setExchanges] = useState([]);
  const [isPending, setIsPending] = useState(false);

  useEffect(() => {
    let active = true;
    developmentRepository.getAIMentorHistory()
      .then((response) => {
        if (!active) return;
        setExchanges((response.items ?? []).map((item) => ({
          id: item.id, question: item.question, answer: item.answer, error: null,
        })));
      })
      .catch(() => {});
    return () => { active = false; };
  }, []);

  async function clearHistory() {
    if (isPending) return;
    setIsPending(true);
    try {
      await developmentRepository.clearAIMentorHistory();
      setExchanges([]);
    } finally {
      setIsPending(false);
    }
  }

  async function submit(event) {
    event.preventDefault();
    const asked = question.trim();
    if (!asked || isPending) return;
    const id = `Q-${Date.now()}`;
    setExchanges((current) => [...current, { id, question: asked, answer: null, error: null }]);
    setQuestion("");
    setIsPending(true);
    try {
      const response = await developmentRepository.askAIMentor(asked);
      setExchanges((current) => current.map((item) => (item.id === id ? { ...item, answer: response.data } : item)));
    } catch (error) {
      const notConfigured = error instanceof RepositoryError && (error.status === 404 || error.code === ErrorCode.NETWORK);
      const message = notConfigured
        ? "AI-наставник ещё не настроен администратором (нет ключа доступа к модели). Обратитесь к наставнику или HR напрямую."
        : (error?.message ?? "AI-наставник временно недоступен. Попробуйте позже.");
      setExchanges((current) => current.map((item) => (item.id === id ? { ...item, error: message } : item)));
    } finally {
      setIsPending(false);
    }
  }

  return (
    <div className="ai-mentor">
      {exchanges.length === 0 ? (
        <section className="empty-inline panel learning-empty">
          <Icon name="spark" size={24} />
          <strong>Задайте первый вопрос</strong>
          <span>Например: «Как оценивается качество оклейки?» или «Что делать при обнаружении дефекта плёнки?»</span>
        </section>
      ) : (
        <div className="ai-mentor-log">
          {exchanges.map((exchange) => (
            <section className="panel ai-exchange" key={exchange.id}>
              <div className="ai-question"><Icon name="profile" size={16} /><strong>{exchange.question}</strong></div>
              {exchange.answer && <AnswerPanel answer={exchange.answer} />}
              {exchange.error && <div className="error-banner">{exchange.error}</div>}
              {!exchange.answer && !exchange.error && (
                <div className="ai-answer ai-answer-pending"><span className="state-spinner" /> Ищу ответ в материалах…</div>
              )}
            </section>
          ))}
        </div>
      )}

      <form className="stage-form ai-mentor-form" onSubmit={submit}>
        <label className="stage-form-wide">
          Вопрос
          <textarea
            value={question}
            onChange={(event) => setQuestion(event.target.value)}
            rows={2}
            required
            placeholder="Спросите что-нибудь по учебным материалам"
          />
        </label>
        <button className="button button-primary" type="submit" disabled={isPending || !question.trim()}>
          {isPending ? "Отправка…" : "Спросить"}
        </button>
        {exchanges.length > 0 && (
          <button className="button button-secondary" type="button" disabled={isPending} onClick={clearHistory}>
            Очистить историю
          </button>
        )}
      </form>
    </div>
  );
}
