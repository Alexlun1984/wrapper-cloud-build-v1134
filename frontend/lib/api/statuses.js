// @ts-check

export const UserRole = Object.freeze({
  EMPLOYEE: "employee",
  HR: "hr",
  MASTER: "master",
  MENTOR: "mentor",
  MANAGER: "manager",
  ADMIN: "admin",
});

export const StageStatus = Object.freeze({
  NOT_STARTED: "not_started",
  IN_PROGRESS: "in_progress",
  BLOCKED: "blocked",
  OVERDUE: "overdue",
  READY_FOR_REVIEW: "ready_for_review",
  COMPLETED: "completed",
});

export const PracticeStatus = Object.freeze({
  NOT_REQUIRED: "not_required",
  ASSIGNED: "assigned",
  IN_PROGRESS: "in_progress",
  AWAITING_REVIEW: "awaiting_review",
  CONFIRMED: "confirmed",
  CHECK_FAILED: "check_failed",
});

export const AttestationStatus = Object.freeze({
  NOT_READY: "not_ready",
  READY: "ready",
  SCHEDULED: "scheduled",
  PASSED: "passed",
  FAILED: "failed",
});

export const RiskStatus = Object.freeze({
  NO_RISK: "no_risk",
  ATTENTION_REQUIRED: "attention_required",
  AT_RISK: "at_risk",
});

export const PracticeDecision = Object.freeze({
  CONFIRMED: "confirmed",
  CHECK_FAILED: "check_failed",
});

export const OperationStatus = Object.freeze({
  IDLE: "idle",
  LOADING: "loading",
  SUCCESS: "success",
  EMPTY: "empty",
  PENDING: "pending",
  COMPLETED: "completed",
  FAILED: "failed",
  CONFLICT: "conflict",
});

export const statusLabels = Object.freeze({
  stage: Object.freeze({
    not_started: "Не начат",
    in_progress: "В работе",
    blocked: "Заблокирован",
    overdue: "Просрочен",
    ready_for_review: "Готов к проверке",
    completed: "Завершён",
  }),
  practice: Object.freeze({
    not_required: "Не требуется",
    assigned: "Назначено",
    in_progress: "В работе",
    awaiting_review: "На проверке",
    confirmed: "Подтверждено",
    check_failed: "Проверка не пройдена",
  }),
  attestation: Object.freeze({
    not_ready: "Не готов",
    ready: "Готов к аттестации",
    scheduled: "Аттестация назначена",
    passed: "Аттестация пройдена",
    failed: "Аттестация не пройдена",
  }),
  risk: Object.freeze({
    no_risk: "Без риска",
    attention_required: "Требует внимания",
    at_risk: "В зоне риска",
  }),
});

export const businessRules = Object.freeze({
  practiceSubmission: Object.freeze({
    assignedByRole: UserRole.MASTER,
    submittedByRole: UserRole.EMPLOYEE,
    minimumFiles: 1,
    maximumFiles: 5,
    maximumFileBytes: 10 * 1024 * 1024,
    allowedMimeTypes: Object.freeze(["image/jpeg", "image/png", "image/webp"]),
    commentRequired: true,
    editableAfterSubmission: false,
  }),
  practiceReview: Object.freeze({
    allowedReviewerRoles: Object.freeze([UserRole.MASTER]),
    assignedReviewerOnly: true,
    scoreRange: Object.freeze({ minimum: 0, maximum: 100 }),
    rejectionAllowed: false,
    failedCheckRequiresComment: true,
    failedCheckCreatesNewAttempt: true,
    minimumFailureCommentLength: 10,
    confirmedReviewCanBeEdited: true,
    editReasonRequired: true,
    minimumEditReasonLength: 10,
    confirmationCanBeCancelled: true,
    minimumCancellationReasonLength: 10,
    conflictingScoresResolution: "minimum_score",
  }),
  risk: Object.freeze({ failedChecksThreshold: 2, exitOnSuccessfulAttempt: true }),
  attestation: Object.freeze({ resultRecordedByRole: UserRole.MASTER, scoreRange: Object.freeze({ minimum: 0, maximum: 100 }) }),
  coefficient: Object.freeze({ requiredAttestationStatus: AttestationStatus.PASSED, changedByRole: UserRole.HR, minimumReasonLength: 10 }),
});

/** @param {number[]} scores */
export function resolveConflictingScores(scores) {
  if (!scores.length) return 0;
  return Math.min(...scores);
}
