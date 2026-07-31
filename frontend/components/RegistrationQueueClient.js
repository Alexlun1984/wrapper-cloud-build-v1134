"use client";

import { useEffect, useState } from "react";
import { canApproveRegistrations } from "@/lib/auth/demoAuth";
import { developmentRepository } from "@/lib/api/repository";
import { useAuth } from "./AuthProvider";

function RegistrationCard({ item, onDone }) {
  const [curatorId, setCuratorId] = useState("EMP-036");
  const [curatorName, setCuratorName] = useState("Козлов Денис Васильевич");
  const [reason, setReason] = useState("");
  const [studentMessage, setStudentMessage] = useState("");
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);

  async function act(action) {
    setPending(true);
    setError("");
    try {
      if (action === "approve") await developmentRepository.approveRegistration(item.id, { curatorId, curatorName });
      else await developmentRepository.rejectRegistration(item.id, { reason, studentMessage });
      onDone();
    } catch (err) {
      setError(err.message ?? "Не удалось обработать заявку.");
    } finally {
      setPending(false);
    }
  }

  return (
    <article className="panel compact-panel">
      <span className="eyebrow">{item.createdAt?.slice(0, 10)}</span>
      <h2>{item.fullName}</h2>
      <p>{item.email}{item.phone ? ` · ${item.phone}` : ""}{item.provider === "google" ? " · Google" : ""}</p>
      <div className="stage-form-grid">
        <label>Куратор ID<input value={curatorId} onChange={(event) => setCuratorId(event.target.value)} /></label>
        <label>Имя куратора<input value={curatorName} onChange={(event) => setCuratorName(event.target.value)} /></label>
        <label className="stage-form-wide">Внутренняя причина отказа<textarea rows={2} value={reason} onChange={(event) => setReason(event.target.value)} /></label>
        <label className="stage-form-wide">Сообщение студенту, необязательно<textarea rows={2} value={studentMessage} onChange={(event) => setStudentMessage(event.target.value)} /></label>
      </div>
      <div className="page-header-actions">
        <button className="button button-primary" disabled={pending || !curatorId.trim() || !curatorName.trim()} onClick={() => act("approve")} type="button">Одобрить</button>
        <button className="button" disabled={pending || !reason.trim()} onClick={() => act("reject")} type="button">Отклонить</button>
      </div>
      {error && <div className="error-banner">{error}</div>}
    </article>
  );
}

export function RegistrationQueueClient() {
  const { user } = useAuth();
  const [items, setItems] = useState([]);
  const [state, setState] = useState({ loading: true, error: "" });

  async function refresh() {
    setState({ loading: true, error: "" });
    try {
      const response = await developmentRepository.getRegistrations("pending");
      setItems(response.data.items ?? []);
      setState({ loading: false, error: "" });
    } catch (error) {
      setState({ loading: false, error: error.message ?? "Не удалось загрузить очередь." });
    }
  }

  useEffect(() => {
    if (canApproveRegistrations(user)) refresh();
    else setState({ loading: false, error: "" });
  }, [user]);

  if (!canApproveRegistrations(user)) {
    return (
      <section className="panel compact-panel">
        <h2>Нет права апрува</h2>
        <p>
          Очередь доступна только фиксированному списку email-апруверов
          (сейчас: marsianinp6@gmail.com). Роль HR на платформе и тестовое
          переключение ролей сами по себе апрув не дают.
        </p>
      </section>
    );
  }
  if (state.loading) return <div className="auth-loading"><span className="state-spinner" />Загружаем заявки…</div>;
  if (state.error) return <div className="error-banner">{state.error}</div>;
  if (!items.length) return <section className="panel compact-panel"><h2>Новых заявок нет</h2><p>Очередь ожидающих регистраций пуста.</p></section>;
  return <section className="card-grid">{items.map((item) => <RegistrationCard key={item.id} item={item} onDone={refresh} />)}</section>;
}
