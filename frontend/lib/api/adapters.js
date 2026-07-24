// @ts-check

import { employees, practicalTasks } from "../fixtures.js";
import {
  AttestationStatus,
  PracticeDecision,
  PracticeStatus,
  RiskStatus,
  StageStatus,
  UserRole,
  businessRules,
  statusLabels,
} from "./statuses.js";

const stageStatusByLabel = Object.freeze({
  "Не начат": StageStatus.NOT_STARTED,
  "В работе": StageStatus.IN_PROGRESS,
  "Заблокирован": StageStatus.BLOCKED,
  "Просрочен": StageStatus.OVERDUE,
  "Готов к проверке": StageStatus.READY_FOR_REVIEW,
  "Завершён": StageStatus.COMPLETED,
});

const practiceStatusByLabel = Object.freeze({
  "Не требуется": PracticeStatus.NOT_REQUIRED,
  "Назначено": PracticeStatus.ASSIGNED,
  "В работе": PracticeStatus.IN_PROGRESS,
  "Отправлено": PracticeStatus.AWAITING_REVIEW,
  "На проверке": PracticeStatus.AWAITING_REVIEW,
  "Закрыто": PracticeStatus.CLOSED,
  "Подтверждено": PracticeStatus.CLOSED,
  "Переделка": PracticeStatus.CLOSED,
  "Не пройдено": PracticeStatus.CLOSED,
});

/** @param {string} value */
function toIsoDate(value) {
  const match = /^(\d{2})\.(\d{2})\.(\d{4})$/.exec(value);
  return match ? `${match[3]}-${match[2]}-${match[1]}` : value;
}

/** @param {string} value */
function toIsoDateTime(value) {
  const match = /^(\d{2})\.(\d{2})\.(\d{4}),\s*(\d{2}):(\d{2})$/.exec(value);
  return match ? `${match[3]}-${match[2]}-${match[1]}T${match[4]}:${match[5]}:00+03:00` : value;
}

/** @param {string} value */
function toCoefficient(value) {
  const parsed = Number(value.replace(",", "."));
  return Number.isFinite(parsed) ? parsed : 0;
}

/** @param {string} result */
function reviewDecision(result) {
  if (result === "Подтверждено") return PracticeDecision.ACCEPTED;
  if (result === "Переделка") return PracticeDecision.ACCEPTED_WITH_COMMENTS;
  return PracticeDecision.NOT_ACCEPTED;
}

/** @param {string} result */
function reviewScore(result) {
  if (result === "Подтверждено") return 10;
  if (result === "Переделка") return 7;
  return 0;
}

/** @param {string} result */
function reviewDecisionLabel(result) {
  return statusLabels.practiceDecision[reviewDecision(result)];
}

/** @param {(typeof employees)[number]} employee */
export function toEmployeeDto(employee) {
  const stageStatus = stageStatusByLabel[employee.stageStatus] ?? StageStatus.IN_PROGRESS;
  const practiceStatus = practiceStatusByLabel[employee.taskStatus] ?? PracticeStatus.ASSIGNED;
  const attestationStatus = employee.readiness ? AttestationStatus.PASSED : AttestationStatus.NOT_READY;
  const thresholdRisk = employee.failedChecks >= businessRules.risk.failedChecksThreshold;
  const riskStatus = thresholdRisk || employee.risk === "high"
    ? RiskStatus.AT_RISK
    : employee.risk === "safe"
      ? RiskStatus.NO_RISK
      : RiskStatus.ATTENTION_REQUIRED;

  return {
    id: employee.id,
    displayName: employee.name,
    branchId: employee.studio,
    employmentStatus: employee.personStatus,
    jobTitle: employee.role,
    stage: {
      title: employee.stage,
      status: stageStatus,
      statusLabel: statusLabels.stage[stageStatus],
      progressPercent: employee.progress,
      plannedEndDate: toIsoDate(employee.plannedEnd),
      position: employee.id === "EMP-TEST-001" ? 1 : 2,
      total: 5,
    },
    coefficient: {
      current: toCoefficient(employee.coefficient),
      target: toCoefficient(employee.targetCoefficient),
      version: 1,
      history: [],
      attestation: {
        status: attestationStatus,
        statusLabel: statusLabels.attestation[attestationStatus],
        score: employee.readiness ? 100 : null,
        comment: employee.readiness ? "Синтетическая аттестация пройдена" : "",
        recordedBy: employee.readiness ? "MASTER-03" : null,
        version: 1,
      },
      eligibleAfterAttestation: attestationStatus === businessRules.coefficient.requiredAttestationStatus,
    },
    practice: {
      summary: employee.practice,
      status: practiceStatus,
      statusLabel: statusLabels.practice[practiceStatus],
      decision: practiceStatus === PracticeStatus.CLOSED ? reviewDecision(employee.taskStatus) : null,
      decisionLabel: practiceStatus === PracticeStatus.CLOSED ? reviewDecisionLabel(employee.taskStatus) : null,
      failedChecks: employee.failedChecks,
    },
    shift: { statusLabel: employee.shiftStatus },
    risk: {
      status: riskStatus,
      statusLabel: statusLabels.risk[riskStatus],
      severity: employee.risk,
      reason: thresholdRisk ? `Не пройдены ${employee.failedChecks} проверки` : employee.riskReason,
      owner: employee.owner,
      isInRiskZone: riskStatus !== RiskStatus.NO_RISK,
      source: thresholdRisk ? "failed_checks" : employee.risk === "safe" ? "none" : "development_signal",
    },
    nextStep: {
      description: employee.nextStep,
      owner: employee.owner,
      scenario: employee.scenario,
    },
    skills: employee.skills.map((skill, index) => ({
      id: `${employee.id}-SKILL-${index + 1}`,
      name: skill.name,
      statusLabel: skill.state,
    })),
    reviewHistory: employee.attempts.map((attempt, index) => ({
      id: `${employee.id}-REVIEW-${index + 1}`,
      reviewedAt: toIsoDate(attempt.date),
      taskTitle: attempt.task,
      decision: reviewDecision(attempt.result),
      decisionLabel: reviewDecisionLabel(attempt.result),
      score: reviewScore(attempt.result),
      reviewerId: attempt.reviewer,
    })),
    updatedAt: "2026-07-21T14:30:00+03:00",
  };
}

/** @param {(typeof practicalTasks)[keyof typeof practicalTasks]} task */
export function toPracticalTaskDto(task) {
  const status = practiceStatusByLabel[task.status] ?? PracticeStatus.ASSIGNED;
  const reviewerId = task.reviewerId ?? "MASTER-02";
  const reviewerName = task.reviewerName ?? "Мастер-02";
  const assessment = task.review ? {
    id: task.review.id,
    reviewerId,
    reviewerRole: UserRole.MASTER,
    reviewerName,
    decision: task.review.decision,
    score: task.review.score,
    comment: task.review.comment,
    criteria: task.criteria.map((criterion) => ({ id: criterion.id, passed: criterion.checked })),
    updatedAt: task.review.reviewedAt,
    version: task.review.version,
  } : null;
  return {
    id: task.id,
    rootTaskId: task.id,
    employee: { id: task.employeeId, displayName: task.employeeName },
    kitCode: task.kit,
    title: task.title,
    attemptNumber: task.attempt,
    status,
    statusLabel: statusLabels.practice[status],
    assignedAt: toIsoDate(task.assignedAt),
    dueAt: toIsoDateTime(task.dueAt),
    criteriaVersion: task.criteriaVersion,
    evidence: task.evidence.map((item, index) => ({
      id: `${task.id}-EVIDENCE-${index + 1}`,
      type: item.type,
      label: item.label,
      mimeType: item.type === "video" ? "video/mp4" : "image/jpeg",
    })),
    criteria: task.criteria.map((criterion) => ({
      id: criterion.id,
      label: criterion.label,
      required: true,
      passed: criterion.checked,
    })),
    draftComment: task.initialComment,
    assignedReviewer: {
      id: reviewerId,
      role: UserRole.MASTER,
      displayName: reviewerName,
    },
    assessments: assessment ? [assessment] : [],
    reviewHistory: [],
    auditTrail: assessment ? [{
      type: "review_created", actorId: reviewerId, actorRole: UserRole.MASTER,
      decision: assessment.decision, score: assessment.score, version: assessment.version, at: assessment.updatedAt,
    }] : [],
    currentReview: assessment,
    version: assessment?.version ?? 1,
  };
}

export function createMockDataSet() {
  return {
    employees: employees.map(toEmployeeDto),
    practicalTasks: Object.values(practicalTasks).map(toPracticalTaskDto),
  };
}

export function getFixtureEmployeeIds() {
  return employees.map((employee) => employee.id);
}

export function getFixturePracticalTaskIds() {
  return Object.keys(practicalTasks);
}
