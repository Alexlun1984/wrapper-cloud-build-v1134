"use client";

import { useRouter } from "next/navigation";
import { useState } from "react";
import { developmentRepository } from "@/lib/api/repository";
import { toErrorMessage } from "@/lib/api/errors";
import { AttestationStatus, OperationStatus } from "@/lib/api/statuses";
import { formatCoefficient } from "@/lib/formatters";
import { useAuth } from "./AuthProvider";
import { Icon } from "./Icons";

export function EmployeeProgressionClient({ employee }) {
  const router = useRouter();
  const { user, isReady } = useAuth();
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
  const canRecordAttestation = user?.role === "master"
    || (user?.role === "employee" && user.isMentor && user.menteeIds?.includes(employee.id));
  const canChangeCoefficient = user?.role === "hr" || user?.role === "admin";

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
      }, user);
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
      }, user);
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

  if (!isReady || (!canRecordAttestation && !canChangeCoefficient)) return null;

  return (
    <details className="panel card-collapse progression-panel">
      <summary className="card-collapse-summary">
        <div><span className="eyebrow">Решение по развитию</span><strong>Аттестация и коэффициент</strong></div>
        <span className="card-collapse-summary-meta">Сейчас {formatCoefficient(currentCoefficient)}</span>
      </summary>
      <div className="card-collapse-body">
      <div className="progression-steps">
        {canRecordAttestation && <form className="progression-step" onSubmit={saveAttestation}>
          <div className="progression-step-heading">
            <span className="progression-step-number">1</span>
            <div><strong>Результат аттестации</strong><small>Заполняет наставник</small></div>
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
            {isPending && operation.type === "attestation" ? "Сохраняем…" : "Сохранить результат аттестации"}
          </button>
          {accessBlocked && <small className="progression-lock"><Icon name="alert" size={15} /> Аттестация заблокирована кадровым статусом.</small>}
        </form>}

        {canChangeCoefficient && <form className={`progression-step ${eligible ? "progression-step-ready" : ""}`} onSubmit={saveCoefficient}>
          <div className="progression-step-heading">
            <span className="progression-step-number">2</span>
            <div><strong>Новый коэффициент</strong><small>Доступно после успешной аттестации</small></div>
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
            <span>Причина изменения</span>
            <textarea
              required
              minLength="10"
              rows="2"
              value={coefficientReason}
              onChange={(event) => setCoefficientReason(event.target.value)}
            />
          </label>
          <button className="button button-primary" type="submit" disabled={isPending || !eligible}>
            {isPending && operation.type === "coefficient" ? "Сохраняем…" : "Изменить коэффициент"}
          </button>
          {!eligible && <small className="progression-lock"><Icon name="alert" size={15} /> Сначала нужна успешная аттестация.</small>}
        </form>}
      </div>

      {operation.status === OperationStatus.PENDING && (
        <div className="form-notice notice-pending" role="status"><span className="state-spinner" /><span>Сохраняем изменения…</span></div>
      )}
      {operation.status === OperationStatus.FAILED && (
        <div className="form-notice notice-error" role="alert"><Icon name="alert" size={19} /><span>{operation.message}</span></div>
      )}
      {operation.status === OperationStatus.COMPLETED && (
        <div className="form-notice notice-success" role="status"><Icon name="check" size={19} /><span>{operation.message}</span></div>
      )}
      </div>
    </details>
  );
}
