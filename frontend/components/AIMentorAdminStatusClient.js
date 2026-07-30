"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState, useTransition } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { Icon } from "./Icons";

function formatNumber(value) {
  return new Intl.NumberFormat("ru-RU").format(Number(value ?? 0));
}

function formatDate(value) {
  if (!value) return "Нет данных";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value;
  return new Intl.DateTimeFormat("ru-RU", {
    day: "2-digit",
    month: "short",
    hour: "2-digit",
    minute: "2-digit",
  }).format(date);
}

function formatDuration(seconds) {
  const totalMinutes = Math.max(1, Math.round(Number(seconds ?? 0) / 60));
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  return hours ? `${hours} ч ${minutes} мин` : `${minutes} мин`;
}

function percentage(value) {
  if (value === null || value === undefined) return "—";
  return `${Math.round(Number(value) * 100)}%`;
}

function readiness(status) {
  if (status.releaseReady) {
    return {
      tone: "ready",
      label: "Готов к выпуску",
      title: "Все контуры AI-наставника проверены",
      description: "Транскрибация завершена, индекс доступен, регрессионный набор пройден.",
    };
  }
  if (status.runtime?.ready) {
    return {
      tone: "progress",
      label: "Работает",
      title: "AI-наставник доступен, база знаний пополняется",
      description: "Текущий индекс и чат работают. Финальная готовность появится после транскрибации и полной проверки.",
    };
  }
  return {
    tone: "attention",
    label: "Нужна настройка",
    title: "AI-наставник пока не готов к работе",
    description: "Проверьте ключи доступа и наличие совместимого индекса материалов.",
  };
}

function CheckRow({ passed, title, description }) {
  return (
    <li className={`ai-admin-check ${passed ? "ai-admin-check-passed" : ""}`}>
      <span className="ai-admin-check-icon"><Icon name={passed ? "check" : "clock"} size={16} /></span>
      <div>
        <strong>{title}</strong>
        <small>{description}</small>
      </div>
    </li>
  );
}

export function AIMentorAdminStatusClient({ initialStatus, initialError = "" }) {
  const router = useRouter();
  const [status, setStatus] = useState(initialStatus);
  const [error, setError] = useState(initialError);
  const [isPending, startTransition] = useTransition();

  async function refresh() {
    setError("");
    try {
      const response = await developmentRepository.getAIMentorAdminStatus();
      setStatus(response.data);
      startTransition(() => router.refresh());
    } catch (refreshError) {
      setError(refreshError?.message ?? "Не удалось обновить состояние.");
    }
  }

  if (!status) {
    return (
      <main className="page ai-admin-page">
        <header className="page-header">
          <div>
            <span className="eyebrow">Администрирование</span>
            <h1>AI-наставник</h1>
            <p>Состояние модели, индекса материалов, транскрибации и проверок качества.</p>
          </div>
        </header>
        <section className="panel empty-state ai-admin-unavailable">
          <span className="risk-card-icon"><Icon name="alert" /></span>
          <h2>Диагностика временно недоступна</h2>
          <p>{error || "Backend ещё не вернул сведения о состоянии AI-наставника."}</p>
          <button className="button button-primary" type="button" onClick={refresh}>Повторить</button>
        </section>
      </main>
    );
  }

  const state = readiness(status);
  const transcription = status.transcription ?? {};
  const evaluation = status.evaluation ?? {};
  const progress = Math.min(100, Math.max(0, Number(transcription.progressPercent ?? 0)));
  const isMock = status.index?.provider?.startsWith("mock:");

  return (
    <main className="page ai-admin-page">
      <header className="page-header ai-admin-header">
        <div>
          <span className="eyebrow">Администрирование</span>
          <h1>AI-наставник</h1>
          <p>Модели, индекс материалов, транскрибация и регрессионная проверка в одном месте.</p>
        </div>
        <div className="ai-admin-actions">
          <Link className="button button-secondary" href="/assistant">Открыть наставника</Link>
          <button className="button button-primary" type="button" onClick={refresh} disabled={isPending}>
            <Icon name="history" size={16} />
            {isPending ? "Обновляем…" : "Обновить"}
          </button>
        </div>
      </header>

      {error && <div className="form-notice">{error}</div>}

      <section className={`ai-admin-hero ai-admin-hero-${state.tone}`}>
        <div>
          <span className="ai-admin-state-label"><span />{state.label}</span>
          <h2>{state.title}</h2>
          <p>{state.description}</p>
        </div>
        <div className="ai-admin-hero-summary">
          <span>Расшифровано</span>
          <strong>{formatNumber(transcription.completed)}<small> / {formatNumber(transcription.total || 214)}</small></strong>
          <small>Обновлено {formatDate(transcription.updatedAt)}</small>
        </div>
      </section>

      <div className="ai-admin-grid">
        <section className="panel ai-admin-card ai-admin-transcription">
          <div className="ai-admin-card-heading">
            <div>
              <span className="eyebrow">Корпус знаний</span>
              <h2>Транскрибация видео</h2>
            </div>
            <span className={`status-pill ai-admin-pill-${transcription.state ?? "pending"}`}>
              {transcription.state === "complete" ? "Готово" : transcription.state === "running" ? "В процессе" : "Нет данных"}
            </span>
          </div>
          <div className="ai-admin-progress-meta">
            <strong>{formatNumber(transcription.completed)} из {formatNumber(transcription.total || 214)}</strong>
            <span>{progress.toFixed(1)}%</span>
          </div>
          <div className="ai-admin-progress" aria-label={`Готовность транскрибации ${progress.toFixed(1)}%`}>
            <span style={{ width: `${progress}%` }} />
          </div>
          {transcription.current ? (
            <div className="ai-admin-current">
              <span className="state-spinner" />
              <div>
                <small>Сейчас обрабатывается · ролик №{transcription.current.index}</small>
                <strong>{transcription.current.title}</strong>
                <span>{formatDuration(transcription.current.durationSeconds)} · попытка {transcription.current.attempt}</span>
              </div>
            </div>
          ) : (
            <p className="ai-admin-muted">
              {transcription.available ? "Активный ролик не указан." : "Файл состояния транскрибации пока недоступен."}
            </p>
          )}
        </section>

        <section className="panel ai-admin-card">
          <div className="ai-admin-card-heading">
            <div>
              <span className="eyebrow">Runtime</span>
              <h2>Модели и маршруты</h2>
            </div>
            <Icon name="spark" />
          </div>
          <dl className="ai-admin-facts">
            <div><dt>Поиск материалов</dt><dd>{status.runtime.searchAvailable ? "Доступен" : "Отключён"}</dd></div>
            <div><dt>Ответы Gemini</dt><dd>{status.runtime.chatAvailable ? "Доступны" : "Отключены"}</dd></div>
            <div><dt>Модель</dt><dd>{status.runtime.geminiModel || "Не выбрана"}</dd></div>
            <div><dt>Voyage API</dt><dd>{isMock ? "Демо-режим" : status.credentials.voyageConfigured ? "Ключ задан" : "Ключ не задан"}</dd></div>
            <div><dt>Gemini API</dt><dd>{isMock ? "Демо-режим" : status.credentials.geminiConfigured ? "Ключ задан" : "Ключ не задан"}</dd></div>
          </dl>
        </section>

        <section className="panel ai-admin-card">
          <div className="ai-admin-card-heading">
            <div>
              <span className="eyebrow">RAG</span>
              <h2>Индекс материалов</h2>
            </div>
            <Icon name="book" />
          </div>
          <div className="ai-admin-stat-pair">
            <div><strong>{formatNumber(status.index.chunks)}</strong><span>чанков</span></div>
            <div><strong>{formatNumber(status.index.materials)}</strong><span>материалов</span></div>
          </div>
          <dl className="ai-admin-facts">
            <div><dt>Провайдер</dt><dd>{status.index.provider || "Нет индекса"}</dd></div>
            <div><dt>Размерность</dt><dd>{status.index.dimensions ? formatNumber(status.index.dimensions) : "—"}</dd></div>
            <div><dt>Собран</dt><dd>{formatDate(status.index.generatedAt)}</dd></div>
          </dl>
        </section>

        <section className="panel ai-admin-card">
          <div className="ai-admin-card-heading">
            <div>
              <span className="eyebrow">Контроль качества</span>
              <h2>Регрессионный тест</h2>
            </div>
            <span className={`status-pill ${evaluation.available && evaluation.passed ? "status-pill-success" : ""}`}>
              {!evaluation.available ? "Не запускался" : evaluation.passed ? "Пройден" : "Есть отклонения"}
            </span>
          </div>
          {evaluation.available ? (
            <>
              <div className="ai-admin-eval-metrics">
                <div><span>Поиск</span><strong>{evaluation.search.passed}/{evaluation.search.total}</strong><small>{percentage(evaluation.search.hitRate)}</small></div>
                <div><span>Ответы</span><strong>{evaluation.groundedChat.passed}/{evaluation.groundedChat.total}</strong><small>{percentage(evaluation.groundedChat.passRate)}</small></div>
                <div><span>Отказы</span><strong>{evaluation.refusalChat.passed}/{evaluation.refusalChat.total}</strong><small>{percentage(evaluation.refusalChat.passRate)}</small></div>
              </div>
              <p className="ai-admin-muted">Набор {evaluation.datasetVersion || evaluation.dataset} · {formatDate(evaluation.generatedAt)}</p>
            </>
          ) : (
            <div className="ai-admin-eval-empty">
              <Icon name="clock" />
              <p>Полный тест запустится после пересборки индекса по всем расшифровкам.</p>
            </div>
          )}
        </section>
      </div>

      <div className="ai-admin-bottom-grid">
        <section className="panel ai-admin-checklist">
          <div className="panel-heading">
            <div><span className="eyebrow">Чек-лист</span><h2>Готовность к выпуску</h2></div>
          </div>
          <ul>
            <CheckRow passed={status.credentials.voyageConfigured || isMock} title="Voyage подключён" description="Поисковые запросы кодируются совместимой моделью." />
            <CheckRow passed={status.credentials.geminiConfigured || isMock} title="Gemini подключён" description="AI-наставник может формировать структурированные ответы." />
            <CheckRow passed={status.index.available} title="Индекс загружен" description={`${formatNumber(status.index.chunks)} чанков доступны для поиска.`} />
            <CheckRow passed={transcription.state === "complete"} title="Все видео расшифрованы" description={`${formatNumber(transcription.completed)} из ${formatNumber(transcription.total || 214)} роликов.`} />
            <CheckRow passed={evaluation.available && evaluation.passed} title="Регрессия пройдена" description={evaluation.available ? "Пороговые метрики выполнены." : "Ожидает финального индекса."} />
          </ul>
        </section>

        <section className="panel ai-admin-attention">
          <div className="panel-heading">
            <div><span className="eyebrow">Требует внимания</span><h2>Сбои транскрибации</h2></div>
            <strong>{formatNumber(transcription.failed)}</strong>
          </div>
          {transcription.failures?.length ? (
            <ul className="simple-list">
              {transcription.failures.slice(0, 5).map((failure) => (
                <li key={failure.materialId}>
                  <strong>{failure.materialId}</strong>
                  <small>{failure.error}</small>
                </li>
              ))}
            </ul>
          ) : (
            <div className="ai-admin-no-issues">
              <Icon name="check" />
              <p>Неповторённых сбоев нет.</p>
            </div>
          )}
        </section>
      </div>
    </main>
  );
}
