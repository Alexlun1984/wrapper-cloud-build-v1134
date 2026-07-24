"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { AttestationStatus, OperationStatus } from "@/lib/api/statuses";
import { formatCoefficient } from "@/lib/formatters";
import { Icon } from "./Icons";

const masterActor = { id: "MASTER-02", role: "master", displayName: "Мастер-02" };
const hrActor = { id: "HR-01", role: "hr", displayName: "HR-01" };

export function EmployeeProgressionClient({ employee }) {
  const router = useRouter();
  const initialAttestation = employee.coefficient.attestation ?? {};
  const [attestationStatus, setAttestationStatus] = useState(
    [AttestationStatus.PASSED, AttestationStatus.FAILED].includes(initialAttestation.status)
      ? initialAttestation.status
      : AttestationStatus.PASSED,
  );
  const [attestationScore, setAttestationScore] = useState(initialAttestation.score ?? 100);
  const [attestationComment, setAttestationComment] = useState(initialAttestation.comment ?? "");
  const [attestationVersion, setAttestationVersion] = useState(initialAttestation.version ?? 1);
  const [coefficientValue, setCoefficientValue] = useState(employee.coefficient.target ?? employee.coefficient.current);
  const [coefficientReason, setCoefficientReason] = useState("Успешная аттестация сотрудника");
  const [coefficientVersion, setCoefficientVersion] = useState(employee.coefficient.version ?? 1);
  const [currentCoefficient, setCurrentCoefficient] = useState(employee.coefficient.current);
  const [eligible, setEligible] = useState(Boolean(employee.coefficient.eligibleAfterAttestation));
  const [operation, setOperation] = useState({ status: OperationStatus.IDLE, type: "", message: "" });
  const isPending = operation.status === OperationStatus.PENDING;
  const accessBlocked = Boolean(employee.access?.blocked);

  async function saveAttestation(event) {
    event.preventDefault();
    if (isPending) return;
    setOperation({ status: OperationStatus.PENDING, type: "attestation", message: "" });
    try {
      const response = await developmentRepository.recordAttestation(employee.id, {
        status: attestationStatus,
        score: Number(attestationScore),
        comment: attestationComment.trim(),
        expectedVersion: attestationVersion,
      }, masterActor);
      setAttestationVersion(response.data.version);
      setEligible(attestationStatus === AttestationStatus.PASSED);
      setOperation({
        status: OperationStatus.COMPLETED,
        type: "attestation",
        message: attestationStatus === AttestationStatus.PASSED
          ? "Аттестация пройдена. HR может изменить коэффициент."
          : "Аттестация не пройдена. Изменение коэффициента недоступно.",
      });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, type: "attestation", message: toErrorMessage(error) });
    }
  }

  async function saveCoefficient(event) {
    event.preventDefault();
    if (isPending || !eligible) return;
    setOperation({ status: OperationStatus.PENDING, type: "coefficient", message: "" });
    try {
      const response = await developmentRepository.changeCoefficient(employee.id, {
        value: Number(coefficientValue),
        reason: coefficientReason.trim(),
        expectedVersion: coefficientVersion,
      }, hrActor);
      setCoefficientVersion(response.data.version);
      setCurrentCoefficient(response.data.coefficient);
      setEligible(false);
      setOperation({
        status: OperationStatus.COMPLETED,
        type: "coefficient",
        message: `Коэффициент изменён на ${formatCoefficient(response.data.coefficient)}.`,
      });
      router.refresh();
    } catch (error) {
      setOperation({ status: OperationStatus.FAILED, type: "coefficient", message: toErrorMessage(error) });
    }
  }

  return (
    <section className="panel progression-panel">
      <div className="section-heading">
        <div><span className="eyebrow">Последовательное решение</span><h2>Аттестация и коэффициент</h2></div>
        <span className="coefficient-summary">Сейчас {formatCoefficient(currentCoefficient)}</span>
      </div>

      <div className="progression-steps">
        <form className="progression-step" onSubmit={saveAttestation}>
          <div className="progression-step-heading">
            <span className="progression-step-number">1</span>
            <div><strong>Результат аттестации</strong><small>Фиксирует мастер</small></div>
          </div>
          <div className="progression-fields">
            <label>
              <span>Результат</span>
              <select value={attestationStatus} onChange={(event) => setAttestationStatus(event.target.value)}>
                <option value={AttestationStatus.PASSED}>Пройдена</option>
                <option value={AttestationStatus.FAILED}>Не пройдена</option>
              </select>
            </label>
            <label>
              <span>Оценка, 0–100</span>
              <input
                required
                type="number"
                min="0"
                max="100"
                step="1"
                value={attestationScore}
                onChange={(event) => setAttestationScore(event.target.value)}
              />
            </label>
          </div>
          <label className="progression-comment">
            <span>Комментарий</span>
            <textarea rows="2" value={attestationComment} onChange={(event) => setAttestationComment(event.target.value)} />
          </label>
          <button className="button button-secondary" type="submit" disabled={isPending || accessBlocked}>
            {isPending && operation.type === "attestation" ? "Сохранение…" : "Зафиксировать аттестацию"}
          </button>
          {accessBlocked && <small className="progression-lock"><Icon name="alert" size={15} /> Аттестация заблокирована кадровым статусом.</small>}
        </form>

        <form className={`progression-step ${eligible ? "progression-step-ready" : ""}`} onSubmit={saveCoefficient}>
          <div className="progression-step-heading">
            <span className="progression-step-number">2</span>
            <div><strong>Новый коэффициент</strong><small>Изменяет HR после успешной аттестации</small></div>
          </div>
          <label className="progression-comment">
            <span>Значение</span>
            <input
              required
              type="number"
              min="0.01"
              max="10"
              step="0.01"
              value={coefficientValue}
              onChange={(event) => setCoefficientValue(event.target.value)}
            />
          </label>
          <label className="progression-comment">
            <span>Основание изменения</span>
            <textarea
              required
              minLength="10"
              rows="2"
              value={coefficientReason}
              onChange={(event) => setCoefficientReason(event.target.value)}
            />
          </label>
          <button className="button button-primary" type="submit" disabled={isPending || !eligible}>
            {isPending && operation.type === "coefficient" ? "Сохранение…" : "Изменить коэффициент"}
          </button>
          {!eligible && <small className="progression-lock"><Icon name="alert" size={15} /> Сначала нужна успешная аттестация.</small>}
        </form>
      </div>

      {developmentRepository.usesDevelopmentBearerToken && operation.status === OperationStatus.IDLE && (
        <div className="form-notice notice-pending" role="status">
          <Icon name="alert" size={19} />
          <span>Dev-режим: мастер и HR определяются отдельными Bearer-токенами; обе операции записываются в DuckDB и аудит.</span>
        </div>
      )}
      {operation.status === OperationStatus.PENDING && (
        <div className="form-notice notice-pending" role="status"><span className="state-spinner" /><span>Сохраняем операцию…</span></div>
      )}
      {operation.status === OperationStatus.FAILED && (
        <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div>
      )}
      {operation.status === OperationStatus.COMPLETED && (
        <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>
      )}
    </section>
  );
}
