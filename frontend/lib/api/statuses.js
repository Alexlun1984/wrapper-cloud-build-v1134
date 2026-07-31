// @ts-check

export const UserRole = Object.freeze({
  EMPLOYEE: "employee",
  HR: "hr",
  MASTER: "master",
  MENTOR: "mentor",
  MANAGER: "manager",
  ADMIN: "admin",
  STUDENT: "student",
  CURATOR: "curator",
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
  CLOSED: "closed",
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
  ACCEPTED: "accepted",
  ACCEPTED_WITH_COMMENTS: "accepted_with_comments",
  NOT_ACCEPTED: "not_accepted",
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

export const EmployeeStatus = Object.freeze({
  NEW: "new",
  PROBATION: "probation",
  ACTIVE: "active",
  SUSPENDED: "suspended",
  DISMISSED: "dismissed",
});

export const employeeProfileReferences = Object.freeze({
  branches: Object.freeze([
    Object.freeze({ id: "MSQ-01", title: "Производство", teamId: "TEAM-PRODUCTION", masterId: "EMP-040", masterName: "Шабан Денис Александрович" }),
    Object.freeze({ id: "MSQ-02", title: "Дополнительная площадка", teamId: "TEAM-MSQ-02", masterId: "EMP-036", masterName: "Трачум Денис Васильевич" }),
  ]),
  masters: Object.freeze([
    Object.freeze({ id: "EMP-040", displayName: "Шабан Денис Александрович" }),
    Object.freeze({ id: "EMP-036", displayName: "Трачум Денис Васильевич" }),
    Object.freeze({ id: "EMP-013", displayName: "Бобрович Дмитрий Петрович" }),
  ]),
  statuses: Object.freeze([
    Object.freeze({ code: EmployeeStatus.NEW, title: "Новый" }),
    Object.freeze({ code: EmployeeStatus.PROBATION, title: "На испытательном сроке" }),
    Object.freeze({ code: EmployeeStatus.ACTIVE, title: "Активный" }),
    Object.freeze({ code: EmployeeStatus.SUSPENDED, title: "Приостановлен" }),
    Object.freeze({ code: EmployeeStatus.DISMISSED, title: "Уволен" }),
  ]),
  jobTitles: Object.freeze([
    Object.freeze({ code: "candidate", title: "Кандидат" }),
    Object.freeze({ code: "trainee", title: "Стажёр" }),
    Object.freeze({ code: "wrapper", title: "Оклейщик" }),
    Object.freeze({ code: "senior_wrapper", title: "Старший оклейщик" }),
    Object.freeze({ code: "master", title: "Наставник" }),
    Object.freeze({ code: "curator", title: "Куратор" }),
    Object.freeze({ code: "hr", title: "HR" }),
    Object.freeze({ code: "planner", title: "Планировщик" }),
  ]),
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
    closed: "Закрыто",
  }),
  practiceDecision: Object.freeze({
    accepted: "Принято",
    accepted_with_comments: "Принято с замечаниями",
    not_accepted: "Не принято",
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
    assignedReviewerOnly: true,
    scoreRange: Object.freeze({ minimum: 0, maximum: 10 }),
    decisions: Object.freeze([
      PracticeDecision.ACCEPTED,
      PracticeDecision.ACCEPTED_WITH_COMMENTS,
      PracticeDecision.NOT_ACCEPTED,
    ]),
    commentRequiredFor: Object.freeze([
      PracticeDecision.ACCEPTED_WITH_COMMENTS,
      PracticeDecision.NOT_ACCEPTED,
    ]),
    acceptedRequiresAllRequiredCriteria: true,
    finalReviewEditable: false,
    createsNewAttempt: false,
    confirmationCanBeCancelled: false,
  }),
  risk: Object.freeze({ failedChecksThreshold: 2, automaticFromPracticeReview: false }),
  attestation: Object.freeze({ resultRecordedByRole: UserRole.MASTER, scoreRange: Object.freeze({ minimum: 0, maximum: 100 }) }),
  coefficient: Object.freeze({ requiredAttestationStatus: AttestationStatus.PASSED, changedByRole: UserRole.HR, minimumReasonLength: 10 }),
  employeeProfile: Object.freeze({
    changedByRole: UserRole.HR,
    minimumReasonLength: 10,
    blockedStatuses: Object.freeze([EmployeeStatus.SUSPENDED, EmployeeStatus.DISMISSED]),
    nameAuditRetentionDays: 365,
  }),
});
