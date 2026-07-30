"use client";

import Link from "next/link";
import { useEffect, useState } from "react";
import { ErrorCode, RepositoryError } from "@/lib/api/errors";
import { developmentRepository } from "@/lib/api/repository";
import { Icon } from "./Icons";

const SUGGESTED_QUESTIONS = [
  "Что делать, если на плёнке обнаружен дефект?",
  "Как подготовить автомобиль к оклейке?",
  "К кому обратиться, если не запускается видеоурок?",
];

function AnswerPanel({ answer }) {
  if (!answer.confident) {
    return (
      <div className="ai-message ai-message-assistant">
        <div className="ai-message-avatar"><Icon name="spark" size={17} /></div>
        <div className="ai-message-content">
          <span className="ai-message-author">AI-наставник</span>
          <div className="ai-answer ai-answer-unconfident">
            <Icon name="alert" size={17} />
            <span>{answer.answer}</span>
          </div>
        </div>
      </div>
    );
  }
  return (
    <div className="ai-message ai-message-assistant">
      <div className="ai-message-avatar"><Icon name="spark" size={17} /></div>
      <div className="ai-message-content">
        <span className="ai-message-author">AI-наставник</span>
        <div className="ai-answer">
          <p>{answer.answer}</p>
          {answer.sources?.length > 0 && (
            <details className="ai-answer-sources">
              <summary className="ai-answer-sources-label">
                <Icon name="book" size={13} />
                Источники · {answer.sources.length}
                <Icon name="chevron" size={13} />
              </summary>
              <div className="ai-answer-source-list">
                {answer.sources.map((source) => (
                  <Link key={source.materialId} className="ai-source-chip" href={`/learning/materials/${encodeURIComponent(source.materialId)}`}>
                    <span>{source.title}</span>
                    <Icon name="chevron" size={13} />
                  </Link>
                ))}
              </div>
            </details>
          )}
        </div>
      </div>
    </div>
  );
}

export function AIMentorClient() {
  const [question, setQuestion] = useState("");
  const [exchanges, setExchanges] = useState([]);
  const [isPending, setIsPending] = useState(false);

  useEffect(() => {
    if (typeof developmentRepository.getAIMentorHistory !== "function") return undefined;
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
      if (typeof developmentRepository.clearAIMentorHistory === "function") {
        await developmentRepository.clearAIMentorHistory();
      }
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
      const notConfigured = error instanceof RepositoryError && error.status === 404;
      const backendUnavailable = error instanceof RepositoryError && error.code === ErrorCode.NETWORK;
      const message = notConfigured
        ? "AI-наставник ещё не настроен администратором (нет ключа доступа к модели). Обратитесь к наставнику или HR напрямую."
        : backendUnavailable
          ? "Не удалось подключиться к AI-наставнику. Проверьте, что локальный backend запущен, и повторите вопрос."
        : (error?.message ?? "AI-наставник временно недоступен. Попробуйте позже.");
      setExchanges((current) => current.map((item) => (item.id === id ? { ...item, error: message } : item)));
    } finally {
      setIsPending(false);
    }
  }

  const composer = (
    <form className="ai-mentor-form" onSubmit={submit}>
      <label className="ai-composer">
        <span className="sr-only">Ваш вопрос</span>
        <textarea
          value={question}
          onChange={(event) => setQuestion(event.target.value)}
          onKeyDown={(event) => {
            if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
              event.preventDefault();
              event.currentTarget.form?.requestSubmit();
            }
          }}
          rows={2}
          required
          placeholder="Напишите вопрос по учебным материалам…"
        />
        <span className="ai-composer-hint">Ctrl + Enter</span>
      </label>
      <div className="ai-composer-actions">
        {exchanges.length > 0 && (
          <button className="ai-clear-button" type="button" disabled={isPending} onClick={clearHistory}>
            <Icon name="history" size={15} />
            Очистить историю
          </button>
        )}
        <button className="button button-primary ai-send-button" type="submit" disabled={isPending || !question.trim()}>
          {isPending ? <><span className="state-spinner" /> Ищу ответ</> : <>Отправить <Icon name="arrow" size={16} /></>}
        </button>
      </div>
    </form>
  );

  return (
    <div className={`ai-mentor ${exchanges.length === 0 ? "is-empty" : "has-history"}`}>
      {exchanges.length === 0 ? (
        <section className="ai-welcome">
          <div className="ai-welcome-mark"><Icon name="spark" size={28} /></div>
          <strong>С чего начнём?</strong>
          <span>Задайте вопрос своими словами или выберите один из примеров.</span>
          {composer}
          <div className="ai-suggestions">
            {SUGGESTED_QUESTIONS.map((suggestion) => (
              <button key={suggestion} type="button" onClick={() => setQuestion(suggestion)}>
                <Icon name="spark" size={14} />
                <span>{suggestion}</span>
                <Icon name="arrow" size={14} />
              </button>
            ))}
          </div>
        </section>
      ) : (
        <div className="ai-mentor-log">
          {exchanges.map((exchange) => (
            <section className="ai-exchange" key={exchange.id}>
              <div className="ai-message ai-message-user">
                <div className="ai-message-avatar"><Icon name="profile" size={16} /></div>
                <div className="ai-message-content">
                  <span className="ai-message-author">Вы</span>
                  <div className="ai-question">{exchange.question}</div>
                </div>
              </div>
              {exchange.answer && <AnswerPanel answer={exchange.answer} />}
              {exchange.error && <div className="error-banner">{exchange.error}</div>}
              {!exchange.answer && !exchange.error && (
                <div className="ai-message ai-message-assistant">
                  <div className="ai-message-avatar"><Icon name="spark" size={17} /></div>
                  <div className="ai-message-content">
                    <span className="ai-message-author">AI-наставник</span>
                    <div className="ai-answer ai-answer-pending"><span className="state-spinner" /> Ищу ответ в материалах…</div>
                  </div>
                </div>
              )}
            </section>
          ))}
        </div>
      )}

      {exchanges.length > 0 && composer}
    </div>
  );
}
